package consumer

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/streadway/amqp"

	"parser/shared/logger"
	"parser/shared/models"

	"parser/processor-headless/internal/browser"
)

type HeadlessConsumer struct {
	mqURL  string
	client *browser.HeadlessClient
}

func NewHeadlessConsumer(mqURL string, client *browser.HeadlessClient) *HeadlessConsumer {
	return &HeadlessConsumer{mqURL: mqURL, client: client}
}

func (c *HeadlessConsumer) Run(ctx context.Context) error {
	log := logger.Log

	conn, err := amqp.Dial(c.mqURL)
	if err != nil {
		log.Error().Err(err).Msg("processor-headless: failed to connect to RabbitMQ")
		return err
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Error().Err(err).Msg("processor-headless: failed to open channel")
		return err
	}
	defer ch.Close()

	_ = ch.Qos(1, 0, false)

	reqQueue, err := ch.QueueDeclare(
		models.QueueHeadlessRequests,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	resQueue, err := ch.QueueDeclare(
		models.QueueResults,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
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
		return err
	}

	go func() {
		<-ctx.Done()
		_ = ch.Close()
		_ = conn.Close()
	}()

	for d := range msgs {
		var task models.ProcessorTask
		if err := json.Unmarshal(d.Body, &task); err != nil {
			logger.ErrorMsg("processor-headless: failed to unmarshal ProcessorTask", err)
			_ = d.Nack(false, false)
			continue
		}

		if task.URL == "" {
			_ = d.Nack(false, false)
			continue
		}

		tables, err := c.client.LoadHTML(ctx, task.URL, task.Brands)
		if err != nil {
			logger.ErrorMsg("processor-headless: task processing failed", err)
			_ = d.Nack(false, true)
			continue
		}

		generalData := make([]map[string]interface{}, 0, len(tables))
		for _, item := range tables {
			generalData = append(generalData, map[string]interface{}{
				item.DetailName: item.Tables,
			})
		}

		res := models.ProcessorResult{
			JobInfo: task.JobInfo,
			WorkResult: models.WorkResult{
				GeneralData: generalData,
			},
		}

		body, err := json.Marshal(res)
		if err != nil {
			logger.ErrorMsg("processor-headless: failed to marshal ProcessorResult", err)
			_ = d.Nack(false, true)
			continue
		}

		if err := ch.Publish(
			"",
			resQueue.Name,
			false,
			false,
			amqp.Publishing{
				ContentType: "application/json",
				Body:        body,
			},
		); err != nil {
			logger.ErrorMsg("processor-headless: failed to publish result", err)
			_ = d.Nack(false, true)
			continue
		}

		logger.Info(fmt.Sprintf("processor-headless: done job_id=%s site_id=%d task_id=%s",
			task.JobID, task.SiteID, task.TaskID,
		))

		_ = d.Ack(false)
	}

	return nil
}
