package rabbitmq

import (
	"context"
	"encoding/json"

	"github.com/streadway/amqp"

	sharedLogger "parser/shared/logger"
	sharedModels "parser/shared/models"
)

type Producer interface {
	PublishTask(ctx context.Context, queueName string, task sharedModels.ProcessorTask) error
	Close() error
}

type AMQPProducer struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

func NewProducer(url string) (*AMQPProducer, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, err
	}

	return &AMQPProducer{
		conn: conn,
		ch:   ch,
	}, nil
}

func (p *AMQPProducer) PublishTask(ctx context.Context, queueName string, task sharedModels.ProcessorTask) error {
	body, err := json.Marshal(task)
	if err != nil {
		return err
	}

	q, err := p.ch.QueueDeclare(
		queueName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	err = p.ch.Publish(
		"",
		q.Name,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)

	if err != nil {
		sharedLogger.ErrorMsg("failed to publish to RabbitMQ", err)
	}

	return err
}

func (p *AMQPProducer) Close() error {
	if p.ch != nil {
		_ = p.ch.Close()
	}
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}
