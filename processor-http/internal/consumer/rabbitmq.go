package consumer

import (
	"context"
	"encoding/json"

	"github.com/streadway/amqp"

	"parser/processor-http/internal/processor"
	"parser/shared/logger"
	"parser/shared/models"
)

type HTTPConsumer struct {
	mqURL string
	svc   *processor.Service
}

func NewHTTPConsumer(mqURL string, svc *processor.Service) *HTTPConsumer {
	return &HTTPConsumer{
		mqURL: mqURL,
		svc:   svc,
	}
}

func (c *HTTPConsumer) Run(ctx context.Context) error {
	log := logger.Log

	conn, err := amqp.Dial(c.mqURL)
	if err != nil {
		log.Error().Err(err).Msg("processor-http: failed to connect to RabbitMQ")
		return err
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Error().Err(err).Msg("processor-http: failed to open channel")
		_ = conn.Close()
		return err
	}

	// Очередь входящих HTTP задач
	reqQueue, err := ch.QueueDeclare(
		models.QueueHTTPRequests,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Error().Err(err).Msg("processor-http: failed to declare http_requests queue")
		_ = ch.Close()
		_ = conn.Close()
		return err
	}

	// Очередь результатов
	resQueue, err := ch.QueueDeclare(
		models.QueueResults,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Error().Err(err).Msg("processor-http: failed to declare results_queue")
		_ = ch.Close()
		_ = conn.Close()
		return err
	}

	msgs, err := ch.Consume(
		reqQueue.Name,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Error().Err(err).Msg("processor-http: failed to start consuming")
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
		var task models.ProcessorTask
		if err := json.Unmarshal(d.Body, &task); err != nil {
			logger.ErrorMsg("processor-http: failed to unmarshal ProcessorTask", err)
			_ = d.Nack(false, false)
			continue
		}

		res, err := c.svc.Process(ctx, task)
		if err != nil {
			fail := models.ProcessorResult{
				JobInfo: task.JobInfo,
				WorkResult: models.WorkResult{
					DataCode: map[string]interface{}{"error": err.Error()},
				},
			}

			body, mErr := json.Marshal(fail)
			if mErr != nil {
				logger.ErrorMsg("processor-http: failed to marshal fail ProcessorResult", mErr)
				_ = d.Nack(false, false)
				continue
			}

			pubErr := ch.Publish("", resQueue.Name, false, false, amqp.Publishing{
				ContentType: "application/json",
				Body:        body,
			})
			if pubErr != nil {
				logger.ErrorMsg("processor-http: failed to publish fail result", pubErr)
				_ = d.Nack(false, true)
				continue
			}

			_ = d.Ack(false)
			continue
		}

		// success publish
		body, mErr := json.Marshal(res)
		if mErr != nil {
			logger.ErrorMsg("processor-http: failed to marshal ProcessorResult", mErr)
			_ = d.Nack(false, false)
			continue
		}

		pubErr := ch.Publish("", resQueue.Name, false, false, amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		})
		if pubErr != nil {
			logger.ErrorMsg("processor-http: failed to publish result", pubErr)
			_ = d.Nack(false, true)
			continue
		}

		_ = d.Ack(false)
	}

	return nil
}
