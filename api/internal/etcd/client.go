package etcdclient

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

const (
	// Key prefixes
	prefixIncidentLead   = "/signalroom/incident/%s/lead"
	prefixRoomMember     = "/signalroom/incident/%s/members/%s"
	prefixActiveIncident = "/signalroom/active_incidents/%s"

	// Default TTL for ephemeral keys (room presence, lead locks)
	presenceTTL = 30 * time.Second
)

// Client wraps etcd v3 with SignalRoom-specific state helpers.
type Client struct {
	etcd *clientv3.Client
}

// RoomMember describes a user currently viewing an incident room.
type RoomMember struct {
	UserID   string    `json:"user_id"`
	Name     string    `json:"name"`
	ConnID   string    `json:"conn_id"`
	JoinedAt time.Time `json:"joined_at"`
}

// NewClient creates a connected etcd v3 client.
func NewClient(endpoints []string) (*Client, error) {
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   endpoints,
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		return nil, fmt.Errorf("etcd connect: %w", err)
	}
	return &Client{etcd: cli}, nil
}

func (c *Client) Close() error {
	return c.etcd.Close()
}

// ─── Incident Lead Lock ───────────────────────────────────────────────────────

// SetIncidentLead claims the lead role for userID on incidentID.
// The key expires after presenceTTL — callers must refresh it (heartbeat).
func (c *Client) SetIncidentLead(ctx context.Context, incidentID, userID, name string) error {
	lease, err := c.etcd.Grant(ctx, int64(presenceTTL.Seconds()))
	if err != nil {
		return fmt.Errorf("grant lease: %w", err)
	}
	key := fmt.Sprintf(prefixIncidentLead, incidentID)
	_, err = c.etcd.Put(ctx, key, name, clientv3.WithLease(lease.ID))
	return err
}

// GetIncidentLead returns the name of the current incident lead, or "" if unset.
func (c *Client) GetIncidentLead(ctx context.Context, incidentID string) (string, error) {
	key := fmt.Sprintf(prefixIncidentLead, incidentID)
	resp, err := c.etcd.Get(ctx, key)
	if err != nil {
		return "", err
	}
	if len(resp.Kvs) == 0 {
		return "", nil
	}
	return string(resp.Kvs[0].Value), nil
}

// ─── Room Presence ────────────────────────────────────────────────────────────

// SetRoomMember registers a user as present in an incident room.
// Key expires automatically — call this on connect, refresh via heartbeat.
func (c *Client) SetRoomMember(ctx context.Context, incidentID string, m RoomMember) error {
	lease, err := c.etcd.Grant(ctx, int64(presenceTTL.Seconds()))
	if err != nil {
		return fmt.Errorf("grant lease: %w", err)
	}
	key := fmt.Sprintf(prefixRoomMember, incidentID, m.UserID)
	val, err := json.Marshal(m)
	if err != nil {
		return err
	}
	_, err = c.etcd.Put(ctx, key, string(val), clientv3.WithLease(lease.ID))
	return err
}

// GetRoomMembers lists all users currently in an incident room.
func (c *Client) GetRoomMembers(ctx context.Context, incidentID string) ([]RoomMember, error) {
	prefix := fmt.Sprintf("/signalroom/incident/%s/members/", incidentID)
	resp, err := c.etcd.Get(ctx, prefix, clientv3.WithPrefix())
	if err != nil {
		return nil, err
	}
	members := make([]RoomMember, 0, len(resp.Kvs))
	for _, kv := range resp.Kvs {
		var m RoomMember
		if err := json.Unmarshal(kv.Value, &m); err == nil {
			members = append(members, m)
		}
	}
	return members, nil
}

// RemoveRoomMember deletes a user's presence key immediately (on disconnect).
func (c *Client) RemoveRoomMember(ctx context.Context, incidentID, userID string) error {
	key := fmt.Sprintf(prefixRoomMember, incidentID, userID)
	_, err := c.etcd.Delete(ctx, key)
	return err
}

// WatchRoomMembers returns a channel that emits member lists on any change.
func (c *Client) WatchRoomMembers(ctx context.Context, incidentID string) <-chan []RoomMember {
	prefix := fmt.Sprintf("/signalroom/incident/%s/members/", incidentID)
	ch := make(chan []RoomMember, 8)
	go func() {
		defer close(ch)
		watchCh := c.etcd.Watch(ctx, prefix, clientv3.WithPrefix())
		for range watchCh {
			members, err := c.GetRoomMembers(ctx, incidentID)
			if err == nil {
				ch <- members
			}
		}
	}()
	return ch
}

// ─── Active Incidents ─────────────────────────────────────────────────────────

// MarkIncidentActive writes a lightweight record to etcd so any API node can
// quickly enumerate open incidents without hitting PostgreSQL.
func (c *Client) MarkIncidentActive(ctx context.Context, incidentID, title, severity string) error {
	key := fmt.Sprintf(prefixActiveIncident, incidentID)
	val, _ := json.Marshal(map[string]string{
		"id":       incidentID,
		"title":    title,
		"severity": severity,
	})
	_, err := c.etcd.Put(ctx, key, string(val))
	return err
}

// ClearActiveIncident removes the incident from the live active set.
func (c *Client) ClearActiveIncident(ctx context.Context, incidentID string) error {
	key := fmt.Sprintf(prefixActiveIncident, incidentID)
	_, err := c.etcd.Delete(ctx, key)
	return err
}
