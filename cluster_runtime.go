package main // Укажите имя вашего пакета, в котором объявлен ContainerRuntime

import (
	"errors"
	"fmt"
	"strings"
)

type ClusterRuntime struct {
	nodes []ContainerRuntime
}

func NewClusterRuntime(nodes ...ContainerRuntime) *ClusterRuntime {
	return &ClusterRuntime{
		nodes,
	}
}

// List отправляет GET /containers и ожидает статус 200 OK.
// Примечание: замените []Container на точный возвращаемый тип вашего интерфейса ContainerRuntime.
func (r *ClusterRuntime) ListContainers() ([]Container, error) {

	var allContainers []Container

	for i, agent := range r.nodes {
		containers, err := agent.ListContainers()
		if err != nil {
			// Оборачиваем ошибку с указанием индекса агента для упрощения отладки
			return nil, fmt.Errorf("agent %d failed to list containers: %w", i, err)
		}
		allContainers = append(allContainers, containers...)
	}

	return allContainers, nil
}

func (r *ClusterRuntime) List() ([]string, error) {

	var allContainers []string

	for i, agent := range r.nodes {
		containers, err := agent.List()
		if err != nil {
			// Оборачиваем ошибку с указанием индекса агента для упрощения отладки
			return nil, fmt.Errorf("agent %d failed to list containers: %w", i, err)
		}
		allContainers = append(allContainers, containers...)
	}

	return allContainers, nil
}

// Create отправляет POST /containers с JSON-телом и ожидает статус 201 Created.
func (r *ClusterRuntime) Create(name, image string) (string, error) {
	if len(r.nodes) == 0 {
		return "", errors.New("нет доступных агентов")
	}

	minAgentRuntime := r.nodes[0]

	minAgentCount := 0

	containers, err := minAgentRuntime.List()

	if err != nil {
		// Оборачиваем ошибку с указанием индекса агента для упрощения отладки
		return "", fmt.Errorf("agent %d failed to list containers: %w", 0, err)
	}

	for _, cont := range containers {
		if strings.HasPrefix(cont, "minik8s-deploy-nginx-") {
			minAgentCount++
		}
	}

	for i := 1; i < len(r.nodes); i++ {
		agent := r.nodes[i]
		curCount := 0
		containers, err := agent.List()

		if err != nil {
			// Оборачиваем ошибку с указанием индекса агента для упрощения отладки
			return "", fmt.Errorf("agent %d failed to list containers: %w", i, err)
		}

		for _, cont := range containers {
			if strings.HasPrefix(cont, "minik8s-deploy-nginx-") {
				curCount++
			}
		}
		if curCount < minAgentCount {
			minAgentRuntime = agent
			minAgentCount = curCount
		}
	}

	if minAgentRuntime == nil {
		return "", fmt.Errorf("cant find agent")
	}

	return minAgentRuntime.Create(name, image)
}

// Delete отправляет DELETE /containers/{name} и ожидает статус 204 No Content.
func (r *ClusterRuntime) Delete(name string) error {
	for _, agent := range r.nodes {
		containers, err := agent.List()
		if err != nil {
			// Оборачиваем ошибку с указанием индекса агента для упрощения отладки
			return err
		}
		for _, cont := range containers {
			if cont == name {
				err := agent.Delete(name)
				if err != nil {
					return err
				}
				return nil
			}
		}
		// allContainers = append(allContainers, containers...)
	}

	return fmt.Errorf("cant find agent")
}
