package queue

import (
	"backup-agent/internal/config"
	"backup-agent/internal/interfaces"
	"context"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/sirupsen/logrus"
)

type RabbitMQ struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	cfg     *config.RabbitMQConfig
}

func NewRabbitMQ(cfg *config.RabbitMQConfig) interfaces.MessageQueue {
	return &RabbitMQ{cfg: cfg}
}

func (r *RabbitMQ) Initialize() error {
	uri := r.buildURI()

	conn, err := amqp.Dial(uri)
	if err != nil {
		return fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	channel, err := conn.Channel()
	if err != nil {
		conn.Close()
		return fmt.Errorf("failed to open channel: %w", err)
	}

	r.conn = conn
	r.channel = channel

	logrus.Info("successfully connected to RabbitMQ")
	return nil
}

func (r *RabbitMQ) Close() error {
	var errs []error

	if r.channel != nil {
		if err := r.channel.Close(); err != nil {
			errs = append(errs, fmt.Errorf("channel close: %w", err))
		}
	}

	if r.conn != nil {
		if err := r.conn.Close(); err != nil {
			errs = append(errs, fmt.Errorf("connection close: %w", err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("errors during close: %v", errs)
	}

	return nil
}

func (r *RabbitMQ) Consume(ctx context.Context, queueName string, handler func([]byte) error) error {
	if r.channel == nil {
		return fmt.Errorf("channel not initialized")
	}

	msgs, err := r.channel.Consume(
		queueName,
		"",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to consume from queue %q: %w", queueName, err)
	}

	logrus.WithField("queue", queueName).Debug("started consuming messages")

	go func() {
		for {
			select {
			case msg, ok := <-msgs:
				if !ok {
					logrus.Warn("message channel closed")
					return
				}

				if err := handler(msg.Body); err != nil {
					logrus.WithError(err).Error("failed to process message")
				}

			case <-ctx.Done():
				logrus.Info("consumer context cancelled, stopping message processing")
				return
			}
		}
	}()

	return nil
}

func (r *RabbitMQ) Publish(queueName string, message []byte) error {
	if r.channel == nil {
		return fmt.Errorf("channel not initialized")
	}

	err := r.channel.Publish(
		"",
		queueName,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        message,
		},
	)

	if err != nil {
		return fmt.Errorf("failed to publish message: %w", err)
	}
	return nil
}

func (r *RabbitMQ) buildURI() string {
	return fmt.Sprintf("amqp://%s:%s@%s:%s/",
		r.cfg.Username,
		r.cfg.Password,
		r.cfg.Host,
		r.cfg.Port,
	)
}
