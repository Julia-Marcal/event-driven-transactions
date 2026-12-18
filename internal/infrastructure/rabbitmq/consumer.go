package rabbitmq

import (
	"context"
	"errors"
	"log"
	"runtime"
	"sync"

	"github.com/Julia-Marcal/event-driven-transactions/internal/core/service"
	"github.com/Julia-Marcal/event-driven-transactions/internal/events"
	"github.com/Julia-Marcal/event-driven-transactions/internal/infrastructure/mongodb"
	amqp "github.com/rabbitmq/amqp091-go"
)

type ConsumerConfig struct {
	AmqpURL    string
	Exchange   string
	QueueName  string
	Kind       string
	RoutingKey string
	Logger     *log.Logger
}

type Consumer struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	stopCh  chan struct{}
	doneCh  chan struct{}
	logger  *log.Logger
}

func StartConsumer(cfg ConsumerConfig) (*Consumer, error) {
	conn, err := connectRabbitMQ(cfg.AmqpURL)
	if err != nil {
		return nil, err
	}
	ch, err := createChannel(conn)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}

	if err := ch.Qos(
		workersLimit(), // prefetchCount: igual ao número de workers
		0,              // prefetchSize: sem limite por bytes
		false,          // global: false = por consumer, não por channel
	); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, err
	}

	if err := declareExchange(ch, cfg.Exchange, cfg.Kind); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, err
	}

	q, err := declareQueue(ch, cfg.QueueName)
	if err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, err
	}

	if err := bindQueueWithKey(ch, q.Name, cfg.Exchange, cfg.RoutingKey); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, err
	}

	msgs, err := ch.Consume(
		q.Name,
		"",
		false, // manual ack
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, err
	}

	consumer := &Consumer{
		conn:    conn,
		channel: ch,
		stopCh:  make(chan struct{}),
		doneCh:  make(chan struct{}),
		logger:  cfg.Logger,
	}

	go consumer.consumeLoop(msgs)

	return consumer, nil
}

func (c *Consumer) consumeLoop(msgs <-chan amqp.Delivery) {
	jobs := make(chan amqp.Delivery, 100)

	defer close(c.doneCh)
	ps := service.ProjectionService{Logger: c.logger}

	for i := 0; i < workersLimit(); i++ {
		go c.worker(i, jobs, ps)
	}

	for {
		select {
		case d, ok := <-msgs:
			if !ok {
				close(jobs)
				return
			}

			jobs <- d

		case <-c.stopCh:
			close(jobs)
			return
		}
	}
}

func (c *Consumer) worker(id int, jobs <-chan amqp.Delivery, ps service.ProjectionService) {
	ctx := context.Background()

	for m := range jobs {
		err := c.Process(m.Body, &m, ps, ctx)
		if err != nil {
			c.logger.Printf("[CONSUMER][WORKER %d] handler error: %v", id, err)
			_ = m.Nack(false, true)
			continue
		}
	}
}

func (c *Consumer) Process(body []byte, d *amqp.Delivery, ps service.ProjectionService, ctx context.Context) error {
	var processed sync.Map
	c.logger.Printf("[CONSUMER] received message id=%s type=%s", d.MessageId, d.Type)

	evt, err := events.DecodeTransactionCreated(body)
	if err != nil {
		_ = d.Nack(false, false)
		c.logger.Printf("[CONSUMER] invalid event (non-retriable): %v", err)
		return err
	}

	if _, ok := processed.Load(evt.EventID); ok {
		d.Ack(false)
		return nil
	}

	if err := ps.Apply(ctx, evt); err != nil {
		if errors.Is(err, mongodb.ErrAlreadyProcessed) {
			_ = d.Nack(false, false)
			c.logger.Printf("[CONSUMER] duplicate event %s: %v", evt.EventID, err)
			return err
		}
		_ = d.Nack(false, true)
		c.logger.Printf("[CONSUMER] failed to project event %s: %v", evt.EventID, err)
		return err
	}

	processed.Store(evt.EventID, true)
	c.logger.Printf("[CONSUMER] projected event %s for account %s", evt.EventID, evt.Data.AccountID)
	_ = d.Ack(true)
	return nil
}

func (c *Consumer) Close() error {
	close(c.stopCh)
	<-c.doneCh
	if c.channel != nil {
		_ = c.channel.Close()
	}
	if c.conn != nil {
		_ = c.conn.Close()
	}
	return nil
}

func connectRabbitMQ(amqpURL string) (*amqp.Connection, error) {
	return amqp.Dial(amqpURL)
}

func createChannel(conn *amqp.Connection) (*amqp.Channel, error) {
	return conn.Channel()
}

func declareExchange(ch *amqp.Channel, exchange string, kind string) error {
	return ch.ExchangeDeclare(
		exchange,
		kind,
		true,
		false,
		false,
		false,
		nil,
	)
}

func declareQueue(ch *amqp.Channel, queueName string) (amqp.Queue, error) {
	return ch.QueueDeclare(
		queueName,
		true,
		false,
		false,
		false,
		nil,
	)
}

func bindQueueWithKey(ch *amqp.Channel, queueName, exchange, routingKey string) error {
	return ch.QueueBind(
		queueName,
		routingKey,
		exchange,
		false,
		nil,
	)
}

func workersLimit() int {
	return runtime.NumCPU() * 2
}
