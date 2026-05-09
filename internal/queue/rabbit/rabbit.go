package rabbit

import (
	"context"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Config struct {
	URL      string
	Exchange string
	Queue    string
	QueueDLQ string
	Prefetch int
}

type Client struct {
	conn *amqp.Connection
	ch   *amqp.Channel
	cfg  Config
}

func Connect(ctx context.Context, cfg Config) (*Client, error) {
	conn, err := amqp.DialConfig(cfg.URL, amqp.Config{Dial: amqp.DefaultDial(5 * time.Second)})
	if err != nil {
		return nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	if cfg.Prefetch <= 0 {
		cfg.Prefetch = 10
	}
	if err := ch.Qos(cfg.Prefetch, 0, false); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, err
	}

	dlxName := cfg.Exchange + ".dlx"

	if err := ch.ExchangeDeclare(dlxName, "direct", true, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, err
	}
	if err := ch.ExchangeDeclare(cfg.Exchange, "direct", true, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, err
	}

	if _, err := ch.QueueDeclare(cfg.QueueDLQ, true, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, err
	}
	if err := ch.QueueBind(cfg.QueueDLQ, cfg.QueueDLQ, dlxName, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, err
	}

	args := amqp.Table{
		"x-dead-letter-exchange":    dlxName,
		"x-dead-letter-routing-key": cfg.QueueDLQ,
	}
	if _, err := ch.QueueDeclare(cfg.Queue, true, false, false, false, args); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, err
	}
	if err := ch.QueueBind(cfg.Queue, cfg.Queue, cfg.Exchange, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, err
	}

	_ = ctx // reserved
	return &Client{conn: conn, ch: ch, cfg: cfg}, nil
}

func (c *Client) Close() {
	if c.ch != nil {
		_ = c.ch.Close()
	}
	if c.conn != nil {
		_ = c.conn.Close()
	}
}

func (c *Client) Channel() (*amqp.Channel, error) {
	return c.conn.Channel()
}

func (c *Client) QueueName() string    { return c.cfg.Queue }
func (c *Client) ExchangeName() string { return c.cfg.Exchange }

// Publish sends a message with stable message_id for dedup on consumer side.
func (c *Client) Publish(ctx context.Context, routingKey string, body []byte, messageID string) error {
	return c.ch.PublishWithContext(ctx, c.cfg.Exchange, routingKey, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Timestamp:    time.Now().UTC(),
		MessageId:    messageID,
		Body:         body,
	})
}

func (c *Client) Consume(ctx context.Context, handler func(context.Context, amqp.Delivery) error) error {
	deliveries, err := c.ch.Consume(c.cfg.Queue, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case d, ok := <-deliveries:
			if !ok {
				return fmt.Errorf("deliveries channel closed")
			}
			hctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
			err := handler(hctx, d)
			cancel()
			if err != nil {
				// nack without requeue -> DLX after max retries could be added; simple: requeue once based on redelivered flag
				if d.Redelivered {
					_ = d.Nack(false, false)
				} else {
					_ = d.Nack(false, true)
				}
				continue
			}
			_ = d.Ack(false)
		}
	}
}
