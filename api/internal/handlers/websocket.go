package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"

	etcdclient "github.com/signalroom/api/internal/etcd"
)

var wsUpgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // TODO: restrict to allowed origins in production
	},
}

// WSHandler manages WebSocket connections for the live incident room.
// It handles real-time presence (who is in the room) via etcd.
type WSHandler struct {
	etcd *etcdclient.Client
	log  *zap.Logger
}

type wsMessage struct {
	Type    string `json:"type"`
	Payload any    `json:"payload"`
}

// GET /ws/room/:id
func (h *WSHandler) Handle(c *gin.Context) {
	incidentID := c.Param("id")

	conn, err := wsUpgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.log.Warn("ws upgrade failed", zap.Error(err))
		return
	}
	defer conn.Close()

	// TODO: extract real user from JWT; using placeholder for now
	userID := c.Query("user_id")
	userName := c.Query("name")
	connID := c.GetHeader("X-Request-ID")
	if userID == "" {
		userID = "anon"
		userName = "Anonymous"
	}

	ctx := c.Request.Context()

	// Register presence
	member := etcdclient.RoomMember{
		UserID:   userID,
		Name:     userName,
		ConnID:   connID,
		JoinedAt: time.Now().UTC(),
	}
	if err := h.etcd.SetRoomMember(ctx, incidentID, member); err != nil {
		h.log.Warn("set room member failed", zap.Error(err))
	}
	defer h.etcd.RemoveRoomMember(ctx, incidentID, userID) //nolint:errcheck

	// Send current members
	members, _ := h.etcd.GetRoomMembers(ctx, incidentID)
	conn.WriteJSON(wsMessage{Type: "presence", Payload: members}) //nolint:errcheck

	// Watch for presence changes
	memberCh := h.etcd.WatchRoomMembers(ctx, incidentID)

	// Ping ticker to keep connection alive
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	// Read loop (client messages like typing indicators)
	readDone := make(chan struct{})
	go func() {
		defer close(readDone)
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				return
			}
		}
	}()

	for {
		select {
		case <-readDone:
			return
		case <-ctx.Done():
			return
		case members, ok := <-memberCh:
			if !ok {
				return
			}
			if err := conn.WriteJSON(wsMessage{Type: "presence", Payload: members}); err != nil {
				return
			}
		case <-ticker.C:
			if err := conn.WriteJSON(wsMessage{Type: "ping", Payload: time.Now().Unix()}); err != nil {
				return
			}
		}
	}
}
