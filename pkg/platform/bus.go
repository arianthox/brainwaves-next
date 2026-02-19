package platform

import (
	"context"
	"log"

	"github.com/nats-io/nats.go"
)

type Bus struct {
	conn *nats.Conn
}

func NewBus(url string) (*Bus, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, err
	}
	return &Bus{conn: nc}, nil
}

func (b *Bus) Publish(topic string, payload []byte) error {
	return b.conn.Publish(topic, payload)
}

func (b *Bus) Subscribe(topic, queue string, handler func([]byte) error) (*nats.Subscription, error) {
	return b.conn.QueueSubscribe(topic, queue, func(msg *nats.Msg) {
		if err := handler(msg.Data); err != nil {
			log.Printf("handler error topic=%s err=%v", topic, err)
		}
	})
}

func (b *Bus) Flush(ctx context.Context) error {
	done := make(chan error, 1)
	go func() { done <- b.conn.Flush() }()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-done:
		return err
	}
}

func (b *Bus) Close() {
	if b.conn != nil {
		b.conn.Close()
	}
}
