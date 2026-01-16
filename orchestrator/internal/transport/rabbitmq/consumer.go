package rabbitmq

import (
	"context"
	"encoding/json"

	"github.com/streadway/amqp"

	"parser/shared/logger"
	sharedModels "parser/shared/models"
)

type ResultsConsumer struct {
	url string
}

func NewResultsConsumer(url string) *ResultsConsumer {
	return &ResultsConsumer{url: url}
}

// Run — слушает очередь результатов и передаёт каждый ProcessorResult в callback
func (c *ResultsConsumer) Run(ctx context.Context, callback func(context.Context, sharedModels.ProcessorResult)) error {
	log := logger.Log

	conn, err := amqp.Dial(c.url)
	if err != nil {
		log.Error().Err(err).Msg("orchestrator: failed to connect to RabbitMQ for results")
		return err
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Error().Err(err).Msg("orchestrator: failed to open channel for results")
		_ = conn.Close()
		return err
	}

	// Объявляем очередь результатов
	resQueue, err := ch.QueueDeclare(
		sharedModels.QueueResults,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Error().Err(err).Msg("orchestrator: failed to declare results_queue")
		_ = ch.Close()
		_ = conn.Close()
		return err
	}

	msgs, err := ch.Consume(
		resQueue.Name,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Error().Err(err).Msg("orchestrator: failed to start consuming results")
		_ = ch.Close()
		_ = conn.Close()
		return err
	}

	// Закрытие по контексту
	go func() {
		<-ctx.Done()
		_ = ch.Close()
		_ = conn.Close()
	}()

	for d := range msgs {
		var res sharedModels.ProcessorResult
		if err := json.Unmarshal(d.Body, &res); err != nil {
			logger.ErrorMsg("orchestrator: failed to unmarshal ProcessorResult", err)
			_ = d.Nack(false, false)
			continue
		}

		callback(ctx, res)

		_ = d.Ack(false)
	}

	return nil
}
