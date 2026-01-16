package processor

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"parser/shared/logger"
	"time"
)

type HTTPClient interface {
	Fetch(ctx context.Context, url string) (string, error)
}

type DefaultHTTPClient struct {
	client  *http.Client
	timeout time.Duration
}

// FetchData выполняет запрос для получения данных
func (p *Processor) FetchData(ctx context.Context, requestData string) (string, error) {
	logger.Info("FetchData: Отправка запроса: " + requestData)

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestData, nil)
	if err != nil {
		logger.ErrorMsg("FetchData: Ошибка создания запроса", err)
		return "", fmt.Errorf("ошибка создания запроса: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		logger.ErrorMsg("FetchData: Ошибка выполнения запроса", err)
		return "", fmt.Errorf("ошибка выполнения запроса: %w", err)
	}
	defer resp.Body.Close()

	logger.Debug(fmt.Sprintf("FetchData: Получен ответ с кодом: %d", resp.StatusCode))

	if resp.StatusCode != http.StatusOK {
		logger.Warn(fmt.Sprint("FetchData: Статус код", "код: ", resp.StatusCode))
		return "", fmt.Errorf("Статус код: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.ErrorMsg("FetchData: Ошибка чтения тела ответа", err)
		return "", fmt.Errorf("ошибка чтения тела ответа: %w", err)
	}

	logger.Info("FetchData: Запрос успешно выполнен")
	return string(body), nil

}
