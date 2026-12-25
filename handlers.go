package main

import (
	"encoding/json"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

type server struct {
	store   *Store
	nodeID  string
	service *Service

	dockerCli ContainerRuntime
}

func (s *server) listContainersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	items, err := s.dockerCli.List()

	if err != nil {
		log.Printf("failed to list containers: %v", err) // Логируем реальную ошибку в консоль
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "failed to list containers",
		})
		return
	}
	containers := containersResponse{Containers: items}
	if err := json.NewEncoder(w).Encode(containers); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

type containerDetailsResponse struct {
	Containers []Container `json:"containers"`
}

func (s *server) listContainerDetailsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	items, err := s.dockerCli.ListContainers()

	if err != nil {
		log.Printf("failed to list containers: %v", err) // Логируем реальную ошибку в консоль
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "failed to list containers",
		})
		return
	}
	containers := containerDetailsResponse{Containers: items}
	if err := json.NewEncoder(w).Encode(containers); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

func (s *server) handleGetDeployments(w http.ResponseWriter, r *http.Request) {
	list := s.store.List()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(list)
}

func (s *server) handleCreateDeployment(w http.ResponseWriter, r *http.Request) {
	var req Deployment

	// Декодируем JSON из тела запроса
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Некорректный формат JSON", http.StatusBadRequest)
		return
	}

	// Базовая проверка имени
	if req.Name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}

	// 1. Разрешаем 0 реплик для остановки экземпляров, запрещаем только отрицательные значения
	if req.Replicas < 0 {
		http.Error(w, "replicas cannot be negative", http.StatusBadRequest)
		return
	}

	// 2. Разрешаем исключительно образ nginx:alpine
	if req.Image != "nginx:alpine" {
		http.Error(w, "only nginx:alpine image is allowed", http.StatusBadRequest)
		return
	}

	// Сохраняем в Store
	s.store.Save(req)

	// Отправляем ответ клиенту
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(req); err != nil {
		log.Printf("Ошибка кодирования ответа: %v", err)
	}
}

func (s *server) createContainerHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Декодируем JSON из тела запроса
	var req CreateContainerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Некорректный формат JSON", http.StatusBadRequest)
		return
	}

	// 2. Простая валидация обязательных полей
	// minik8s-api-demo
	if req.Name == "" || req.Image == "" || req.Image != "nginx:alpine" || !strings.HasPrefix(req.Name, "minik8s-") {
		http.Error(w, "Поля 'name' и 'image' обязательны", http.StatusBadRequest)
		return
	}

	containerID, err := s.dockerCli.Create(req.Name, req.Image)

	if err != nil {
		log.Printf("failed to create: %v", err) // Логируем реальную ошибку в консоль
		w.Header().Set("Content-Type", "application/json")

		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "failed",
		})
		return
	}

	log.Printf("Создан контейнер: name=%s, image=%s, id=%s", req.Name, req.Image, containerID)

	// 4. Формируем и отправляем ответ со статусом 201 Created
	resp := CreateContainerResponse{ID: containerID}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

// handleDeleteContainer обрабатывает запрос DELETE /containers/{name}
func (s *server) handleDeleteContainer(w http.ResponseWriter, r *http.Request) {
	// Получаем параметр пути {name} (доступно начиная с Go 1.22)
	name := r.PathValue("name")

	// Проверка префикса имени
	if !strings.HasPrefix(name, "minik8s-") {
		http.Error(w, "container name must start with 'minik8s-'", http.StatusBadRequest)
		return
	}

	// Вызов функции удаления
	if err := s.dockerCli.Delete(name); err != nil {
		// Любая ошибка (контейнер не найден или сбой демона Docker) вернёт 500 согласно ТЗ
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Успешное удаление без тела ответа
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) serviceHandler(
	w http.ResponseWriter,
	r *http.Request,
) {

	items, err := s.dockerCli.ListContainers()
	if err != nil {
		log.Printf("failed to list containers: %v", err) // Логируем реальную ошибку в консоль
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "failed to list containers",
		})
		return
	}
	items = SelectContainers(items, s.service.Selector)

	for _, cont := range items {
		if len(cont.Address) > 0 {
			targetURL, err := url.Parse("http://" + cont.Address)
			if err != nil {
				http.Error(w, "Invalid target URL", http.StatusInternalServerError)
				return
			}

			r.URL.Path = "/"
			r.URL.RawPath = ""
			log.Printf("Service selected: %s -> %s", cont.Name, cont.Address)
			proxy := httputil.NewSingleHostReverseProxy(targetURL)
			proxy.ServeHTTP(w, r)
			return
		}
	}

	w.WriteHeader(http.StatusServiceUnavailable)
	json.NewEncoder(w).Encode(map[string]string{
		"error": "failed to list containers",
	})
}
