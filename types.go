package main

type containersResponse struct {
	Containers []string `json:"containers"`
}

// CreateContainerRequest описывает входящее тело запроса
type CreateContainerRequest struct {
	Name  string `json:"name"`
	Image string `json:"image"`
}

// CreateContainerResponse описывает тело ответа
type CreateContainerResponse struct {
	ID string `json:"id"`
}
