package main

import (
	"errors"
	"fmt"
	"log"
	"os/exec"
	"strings"
)

type ContainerRuntime interface {
	List() ([]string, error)
	Create(name, image string) (string, error)
	Delete(name string) error
}

// DockerCLI реализует ContainerRuntime через вызов бинарника docker
type DockerCLI struct {
	nodeID string
}

func NewDockerCLI(nodeID string) *DockerCLI {
	return &DockerCLI{
		nodeID,
	}
}

// func List() ([]string, error) {
func (d *DockerCLI) List() ([]string, error) {

	// cmd := exec.Command("docker", "ps", "--format", "{{.Names}}")
	cmd := exec.Command(
		"docker", "ps",
		"--filter", fmt.Sprintf("label=minik8s.node=%s", d.nodeID),
		"--format", "{{.Names}}",
	)
	log.Printf("exec: %s", cmd.String())

	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	// Убираем лишние пробелы и переносы строк по краям
	rawOutput := strings.TrimSpace(string(output))

	// Если запущенных контейнеров нет, возвращаем пустой срез
	if rawOutput == "" {
		return []string{}, nil
	}

	// Разбиваем вывод построчно в срез
	containers := strings.Split(rawOutput, "\n")
	return containers, nil
}

func (d *DockerCLI) Create(name, image string) (string, error) {
	// Используем -d (detach), чтобы команда сразу вернула ID контейнера и завершилась
	cmd := exec.Command(
		"docker", "run",
		"--label", fmt.Sprintf("minik8s.node=%s", d.nodeID),
		"-d", "--name", name, image)
	log.Printf("exec: %s", cmd.String())

	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	// Убираем лишние пробелы и переносы строк по краям
	rawOutput := strings.TrimSpace(string(output))

	// Если запущенных контейнеров нет, возвращаем пустой срез
	if rawOutput == "" {
		return "", errors.New("empty id")

	}

	// Разбиваем вывод построчно в срез
	return rawOutput, nil
}

// func (d *DockerCLI) Create(name, image string) (string, error) {

func (d *DockerCLI) Delete(name string) error {
	// cmd := exec.Command("docker", "rm", "-f", name)

	format := fmt.Sprintf("{{ index .Config.Labels %q }}", "minik8s.node")
	out, err := exec.Command("docker", "inspect", "--format", format, name).Output()

	if err != nil {
		return err
	}

	labelValue := strings.TrimSpace(string(out))

	if labelValue != d.nodeID {
		return errors.New("метка контейнера не совпадает с текущим nodeID")
	}

	if _, err := exec.Command("docker", "rm", "-f", name).Output(); err != nil {
		return fmt.Errorf("ошибка при удалении контейнера %s: %w", name, err)
	}

	return nil
}
