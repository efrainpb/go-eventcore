package rabbitmq

import (
	logcontract "github.com/efrainpb/go-eventcore/packages/logger/contracts"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Client struct {
	queueName       string
	exchangeName    string
	addr            string
	routingKeys     []string
	logger          logcontract.Logger
	connection      *amqp.Connection
	channel         *amqp.Channel
	channelMu       sync.RWMutex // guards channel field
	done            chan bool
	notifyConnClose chan *amqp.Error
	notifyChanClose chan *amqp.Error
	notifyConfirm   chan amqp.Confirmation
	quitTransfer    chan bool
	maxWorkers      int
	isReady         bool
	deliveries      chan amqp.Delivery
	prefetchCount   int
	eventBus        *RabbitMQEventBus
}

const (
	reconnectDelay = 5 * time.Second
	reInitDelay    = 2 * time.Second
)

var (
	errNotConnected  = errors.New("not connected to a server")
	errAlreadyClosed = errors.New("already closed: not connected to the server")
)

func New(url string, exchangeName string, log logcontract.Logger) *Client {
	client := Client{
		logger:       log,
		exchangeName: exchangeName,
		done:         make(chan bool),
		addr:         url,
		deliveries:   make(chan amqp.Delivery, 100), // initialized once, never recreated
		quitTransfer: make(chan bool, 1),             // buffered so Close() never blocks
	}
	go client.handleReconnect(url)
	return &client
}

func (client *Client) SetMaxWorkers(maxWorkers int) {
	client.maxWorkers = maxWorkers
}

func (client *Client) SetPrefetchCount(prefetchCount int) {
	client.prefetchCount = prefetchCount
}

// handleReconnect will wait for a connection error on
// notifyConnClose, and then continuously attempt to reconnect.
func (client *Client) handleReconnect(addr string) {
	for {
		client.isReady = false
		client.logger.Info("Attempting to connect")

		conn, err := client.connect(addr)

		if err != nil {
			client.logger.Error("Failed to connect. Retrying", err)

			select {
			case <-client.done:
				return
			case <-time.After(reconnectDelay):
			}
			continue
		}

		if done := client.handleReInit(conn); done {
			break
		}
	}
}

// connect will create a new AMQP connection
func (client *Client) connect(addr string) (*amqp.Connection, error) {
	conn, err := amqp.Dial(addr)

	if err != nil {
		return nil, err
	}

	client.changeConnection(conn)
	client.logger.Info("Connected!")
	return conn, nil
}

// handleReInit will wait for a channel error
// and then continuously attempt to re-initialize both channels
func (client *Client) handleReInit(conn *amqp.Connection) bool {
	for {
		client.isReady = false

		err := client.init(conn)

		if err != nil {
			client.logger.Error("Failed to initialize channel. Retrying", err)

			select {
			case <-client.done:
				return true
			case <-client.notifyConnClose:
				client.logger.Info("Connection closed. Reconnecting...")
				return false
			case <-time.After(reInitDelay):
			}
			continue
		}

		select {
		case <-client.done:
			return true
		case <-client.notifyConnClose:
			client.logger.Info("Connection closed. Reconnecting...")
			return false
		case <-client.notifyChanClose:
			client.logger.Info("Channel closed. Re-running init...")
		}
	}
}

// init will initialize channel & declare queue
func (client *Client) init(conn *amqp.Connection) error {
	ch, err := conn.Channel()

	if err != nil {
		return err
	}

	err = ch.Confirm(false)

	if err != nil {
		return err
	}
	err = ch.ExchangeDeclare(
		client.exchangeName, // name
		"topic",             // type
		true,                // durable
		false,               // auto-deleted
		false,               // internal
		false,               // no-wait
		nil,                 // arguments
	)

	if err != nil {
		return err
	}

	client.changeChannel(ch)
	client.isReady = true
	client.logger.Info("Setup")
	return nil
}

// changeConnection takes a new connection to the queue,
// and updates the close listener to reflect this.
func (client *Client) changeConnection(connection *amqp.Connection) {
	client.connection = connection
	client.notifyConnClose = make(chan *amqp.Error, 1)
	client.connection.NotifyClose(client.notifyConnClose)
}

// changeChannel takes a new channel to the queue,
// and updates the channel listeners to reflect this.
func (client *Client) changeChannel(channel *amqp.Channel) {
	client.channelMu.Lock()
	defer client.channelMu.Unlock()
	client.channel = channel
	client.notifyChanClose = make(chan *amqp.Error, 1)
	client.notifyConfirm = make(chan amqp.Confirmation, 1)
	client.channel.NotifyClose(client.notifyChanClose)
	client.channel.NotifyPublish(client.notifyConfirm)
}

// getChannel returns the current AMQP channel in a thread-safe way.
func (client *Client) getChannel() *amqp.Channel {
	client.channelMu.RLock()
	defer client.channelMu.RUnlock()
	return client.channel
}

func (client *Client) reconnectConsumer() {
	var err error
	for {
		<-time.After(reconnectDelay)
		err = client.initQueueConnection()

		if err != nil {
			client.logger.Error("Consumer Failed to connect. Retrying", err)
			continue
		}
		break
	}
}

func (client *Client) initQueueConnection() (err error) {
	if !client.isReady {
		return errNotConnected
	}

	ch := client.getChannel()

	q, err := ch.QueueDeclare(
		client.queueName, // name
		false,            // durable
		false,            // delete when unused
		false,            // exclusive
		false,            // no-wait
		nil,              // arguments
	)

	if err != nil {
		return err
	}

	// Bug 1 fix: return an error instead of killing the process
	if len(client.routingKeys) < 1 {
		return errors.New("no routing keys provided")
	}
	for _, s := range client.routingKeys {
		client.logger.Info("Binding queue to exchange", q.Name, client.exchangeName, s)
		err = ch.QueueBind(
			q.Name,              // queue name
			s,                   // routing key
			client.exchangeName, // exchange
			false,
			nil)
		if err != nil {
			return err
		}
	}

	err = ch.Qos(
		client.prefetchCount, // prefetch count
		0,                    // prefetch size
		false,                // global
	)

	if err != nil {
		return err
	}

	deliveries, err := ch.Consume(
		q.Name,                  // queue
		client.getConsumerTag(), // consumer
		false,                   // auto ack — manual ack for reliability
		false,                   // exclusive
		false,                   // no local
		false,                   // no wait
		nil,                     // args
	)
	if err != nil {
		return err
	}

	// Bug 3 fix: only start the forwarder; workers are started once in StartConsuming
	client.transferMessages(deliveries)

	return nil
}

// StartConsuming starts N workers once, then initiates the initial queue connection.
// Call this once after SetQueueName, SetRoutingKeys, and SetEventBus.
func (client *Client) StartConsuming() error {
	if client.maxWorkers < 1 {
		client.maxWorkers = 1
	}

	// Workers are started exactly once here, never inside initQueueConnection.
	// Manual ack: Ack on success, Nack+requeue on error so no message is lost.
	for i := 0; i < client.maxWorkers; i++ {
		go func() {
			for d := range client.deliveries {
				client.logger.Info("Received message", d.RoutingKey, string(d.Body))
				if client.eventBus != nil {
					if err := client.eventBus.OnMessage(d); err != nil {
						client.logger.Error("Consumer: Error processing message", err)
						_ = d.Nack(false, true) // requeue on error
					} else {
						_ = d.Ack(false)
					}
				} else {
					client.logger.Error("EventBus not set on Client")
					_ = d.Nack(false, true) // requeue — cannot process without event bus
				}
			}
		}()
	}

	return client.initQueueConnection()
}

// transferMessages forwards AMQP deliveries into the persistent client.deliveries channel.
// The forwarder goroutine returns after calling reconnectConsumer so there is never more
// than one active forwarder at a time.
func (client *Client) transferMessages(deliveries <-chan amqp.Delivery) {
	go func() {
		for {
			select {
			case <-client.quitTransfer:
				// Bug 3 fix: honour quit signal (sent by Close)
				return
			case <-client.notifyConnClose:
				client.logger.Info("Connection closed. Reconnecting...")
				// Reconnect starts a new forwarder inside initQueueConnection;
				// return here so only one forwarder is ever active.
				client.reconnectConsumer()
				return
			case delivery, ok := <-deliveries:
				if !ok {
					return
				}
				if delivery.Body == nil {
					continue
				}
				client.deliveries <- delivery
			}
		}
	}()
}

func (client *Client) SetQueueName(queueName string) {
	client.queueName = queueName
}

func (client *Client) SetRoutingKeys(routingKeys []string) {
	client.routingKeys = routingKeys
}

func (client *Client) SetEventBus(eventBus *RabbitMQEventBus) {
	client.eventBus = eventBus
}

// Close will cleanly shut down the channel and connection.
func (client *Client) Close() error {
	if !client.isReady {
		return errAlreadyClosed
	}
	close(client.done)

	// Stop any active forwarder goroutine
	select {
	case client.quitTransfer <- true:
	default:
	}

	ch := client.getChannel()
	if ch != nil {
		if err := ch.Close(); err != nil {
			return err
		}
	}
	err := client.connection.Close()
	if err != nil {
		return err
	}

	client.isReady = false
	return nil
}

// getConsumerTag returns a stable, human-readable consumer tag using the queue
// name and the machine hostname.
func (client *Client) getConsumerTag() string {
	hostname, _ := os.Hostname()
	return fmt.Sprintf("%s-%s", client.queueName, hostname)
}

// getNotifyConfirm returns the current publish-confirmation channel in a
// thread-safe way. Used by Emitter.Push to wait for broker ACKs.
func (client *Client) getNotifyConfirm() chan amqp.Confirmation {
	client.channelMu.RLock()
	defer client.channelMu.RUnlock()
	return client.notifyConfirm
}
