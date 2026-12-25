package main // Укажите имя вашего пакета, в котором объявлен ContainerRuntime

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// RemoteRuntime реализует интерфейс ContainerRuntime через HTTP-запросы к агенту.
type RemoteRuntime struct {
	baseURL string
	client  *http.Client
}

// NewRemoteRuntime создает новый экземпляр RemoteRuntime.
// Если baseURL не передан, используется адрес по умолчанию: http://127.0.0.1:8081.
func NewRemoteRuntime(baseURL string) *RemoteRuntime {
	if baseURL == "" {
		baseURL = "http://127.0.0.1:8081"
	}
	return &RemoteRuntime{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// createRequest описывает JSON-тело запроса для создания контейнера.
type createRequest struct {
	Name  string `json:"name"`
	Image string `json:"image"`
}

// List отправляет GET /containers и ожидает статус 200 OK.
// Примечание: замените []Container на точный возвращаемый тип вашего интерфейса ContainerRuntime.
func (r *RemoteRuntime) ListContainers() ([]Container, error) {
	resp, err := r.client.Get(r.baseURL + "/containers/details")
	if err != nil {
		return nil, fmt.Errorf("ошибка при выполнении GET /containers: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("неожиданный статус %d (ожидался 200): %s", resp.StatusCode, string(body))
	}

	var container containerDetailsResponse
	if err := json.NewDecoder(resp.Body).Decode(&container); err != nil {
		return nil, fmt.Errorf("ошибка декодирования ответа списка контейнеров: %w", err)
	}

	return container.Containers, nil
}

// List отправляет GET /containers и ожидает статус 200 OK.
// Примечание: замените []Container на точный возвращаемый тип вашего интерфейса ContainerRuntime.
func (r *RemoteRuntime) List() ([]string, error) {
	resp, err := r.client.Get(r.baseURL + "/containers")
	if err != nil {
		return nil, fmt.Errorf("ошибка при выполнении GET /containers: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("неожиданный статус %d (ожидался 200): %s", resp.StatusCode, string(body))
	}

	var container containersResponse
	if err := json.NewDecoder(resp.Body).Decode(&container); err != nil {
		return nil, fmt.Errorf("ошибка декодирования ответа списка контейнеров: %w", err)
	}

	return container.Containers, nil
}

// Create отправляет POST /containers с JSON-телом и ожидает статус 201 Created.
func (r *RemoteRuntime) Create(name, image string) (string, error) {
	payload := createRequest{
		Name:  name,
		Image: image,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("ошибка сериализации данных контейнера: %w", err)
	}

	resp, err := r.client.Post(r.baseURL+"/containers", "application/json", bytes.NewBuffer(data))
	if err != nil {
		return "", fmt.Errorf("ошибка при выполнении POST /containers: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("неожиданный статус %d (ожидался 201): %s", resp.StatusCode, string(body))
	}

	// Декодируем JSON при успешном ответе
	var result CreateContainerResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}

	return result.ID, nil
}

// Delete отправляет DELETE /containers/{name} и ожидает статус 204 No Content.
func (r *RemoteRuntime) Delete(name string) error {
	reqURL := fmt.Sprintf("%s/containers/%s", r.baseURL, url.PathEscape(name))

	req, err := http.NewRequest(http.MethodDelete, reqURL, nil)
	if err != nil {
		return fmt.Errorf("ошибка создания DELETE-запроса: %w", err)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return fmt.Errorf("ошибка при выполнении DELETE /containers/%s: %w", name, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("неожиданный статус %d (ожидался 204): %s", resp.StatusCode, string(body))
	}

	return nil
}
