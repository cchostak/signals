package kafka

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/google/uuid"

	"github.com/signalroom/api/internal/models"
)

// Topic constants — all SignalRoom event topics.
const (
	TopicIncidentCreated  = "incident.created"
	TopicIncidentUpdated  = "incident.updated"
	TopicIncidentResolved = "incident.resolved"
	TopicAlertReceived    = "alert.received"
	TopicAlertCorrelated  = "alert.correlated"
	TopicResponderJoined  = "responder.joined"
	TopicResponderLeft    = "responder.left"
	TopicStatusPublished  = "statuspage.published"
	TopicDeployDetected   = "deploy.detected"
)

// Producer wraps confluent-kafka-go with a typed publish API.
type Producer struct {
	p *kafka.Producer
}

func NewProducer(brokers []string) (*Producer, error) {
	p, err := kafka.NewProducer(&kafka.ConfigMap{
		"bootstrap.servers":  joinBrokers(brokers),
		"acks":               "all",
		"retries":            5,
		"linger.ms":          5,
		"enable.idempotence": true,
	})
	if err != nil {
		return nil, fmt.Errorf("kafka producer: %w", err)
	}
	go func() {
		for e := range p.Events() {
			if m, ok := e.(*kafka.Message); ok && m.TopicPartition.Error != nil {
				fmt.Printf("kafka delivery failed: %v\n", m.TopicPartition.Error)
			}
		}
	}()
	return &Producer{p: p}, nil
}

// Publish wraps payload in an Event envelope and sends it to topic.
func (pr *Producer) Publish(topic, key, source string, payload any) error {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}
	env := models.Event{
		EventID:    uuid.New(),
		EventType:  topic,
		OccurredAt: time.Now().UTC(),
		Source:     source,
		Payload:    payloadBytes,
	}
	value, err := json.Marshal(env)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}
	return pr.p.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{Topic: &topic, Partition: kafka.PartitionAny},
		Key:            []byte(key),
		Value:          value,
	}, nil)
}

func (pr *Producer) Close() {
	pr.p.Flush(5000)
	pr.p.Close()
}

// Consumer wraps confluent-kafka-go consumer.
type Consumer struct {
	c *kafka.Consumer
}

type MessageHandler func(topic string, key, value []byte) error

func NewConsumer(brokers []string, groupID string) (*Consumer, error) {
	c, err := kafka.NewConsumer(&kafka.ConfigMap{
		"bootstrap.servers":  joinBrokers(brokers),
		"group.id":           groupID,
		"auto.offset.reset":  "earliest",
		"enable.auto.commit": false,
	})
	if err != nil {
		return nil, fmt.Errorf("kafka consumer: %w", err)
	}
	return &Consumer{c: c}, nil
}

// Subscribe reads messages until stopCh is closed, calling handler for each.
func (c *Consumer) Subscribe(topics []string, handler MessageHandler, stopCh <-chan struct{}) error {
	if err := c.c.SubscribeTopics(topics, nil); err != nil {
		return fmt.Errorf("subscribe: %w", err)
	}
	for {
		select {
		case <-stopCh:
			return c.c.Close()
		default:
			msg, err := c.c.ReadMessage(500 * time.Millisecond)
			if err != nil {
				if ke, ok := err.(kafka.Error); ok && ke.Code() == kafka.ErrTimedOut {
					continue
				}
				return fmt.Errorf("read: %w", err)
			}
			if err := handler(*msg.TopicPartition.Topic, msg.Key, msg.Value); err != nil {
				fmt.Printf("handler error (topic=%s): %v\n", *msg.TopicPartition.Topic, err)
				continue
			}
			c.c.CommitMessage(msg) //nolint:errcheck
		}
	}
}

func joinBrokers(brokers []string) string {
	out := ""
	for i, b := range brokers {
		if i > 0 {
			out += ","
		}
		out += b
	}
	return out
}
