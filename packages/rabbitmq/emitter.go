package rabbitmq

import (
	logcontract "github.com/efrainpb/go-eventcore/packages/logger/contracts"
	"context"
	"errors"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const resendDelay = 5 * time.Second

var errShutdown = errors.New("client is shutting down")

// Emitter wraps Client to provide confirmed-publish (Push) functionality.
// All reconnection logic is handled by the embedded Client.
type Emitter struct {
	client *Client
}

// NewEmitter creates an Emitter with its own dedicated connection.
func NewEmitter(url, exchangeName string, log logcontract.Logger) *Emitter {
	return &Emitter{client: New(url, exchangeName, log)}
}

// Push publishes data and blocks until the broker sends a confirmation ACK.
func (e *Emitter) Push(data []byte, routingKey string) error {
	if !e.client.isReady {
		return errors.New("failed to push: not connected")
	}
	for {
		if err := e.UnsafePush(data, routingKey); err != nil {
			e.client.logger.Error("Push failed. Retrying...", err)
			select {
			case <-e.client.done:
				return errShutdown
			case <-time.After(resendDelay):
			}
			continue
		}
		confirm := <-e.client.getNotifyConfirm()
		if confirm.Ack {
			e.client.logger.Info("Push confirmed!", confirm.DeliveryTag)
			return nil
		}
	}
}

// UnsafePush publishes without waiting for a broker confirmation.
func (e *Emitter) UnsafePush(data []byte, routingKey string) error {
	if !e.client.isReady {
		return errNotConnected
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ch := e.client.getChannel()
	if ch == nil {
		return errNotConnected
	}
	return ch.PublishWithContext(
		ctx,
		e.client.exchangeName,
		routingKey,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        data,
		},
	)
}

// Close shuts down the underlying client connection.
func (e *Emitter) Close() error {
	return e.client.Close()
}
