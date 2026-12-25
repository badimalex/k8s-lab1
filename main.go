package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"
)

func main() {
	// 1. Объявляем флаг -mode со значением по умолчанию "control"
	mode := flag.String("mode", "control", "Режим запуска приложения: control или agent")
	node := flag.String("node", "node-1", "Имя или ID узла (ноды)")
	port := flag.Int("port", 0, "Порт сервера (по умолчанию: 8080 для control, 8081 для agent)")
	flag.Parse()

	defaultPort := 8080
	switch *mode {
	case "control":
		defaultPort = 8080
	case "agent":
		defaultPort = 8081
	default:
		log.Fatalf("Неизвестный режим: %s. Доступные варианты: control, agent", *mode)
	}

	actualPort := defaultPort
	if *port != 0 {
		actualPort = *port
	}
	addrPort := fmt.Sprintf(":%d", actualPort)

	store := NewStore()
	mux := http.NewServeMux()

	httpserv := &http.Server{
		Addr:              "127.0.0.1" + addrPort,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	var srv *server
	if *mode == "control" {

		s := &Service{
			Name: "nginx",
			Selector: map[string]string{
				"app": "nginx",
			},
			TargetPort: 80,
		}

		// Пока оставляем адрес первого агента по умолчанию
		nodeAgent1 := NewRemoteRuntime("http://127.0.0.1:8081")
		nodeAgent2 := NewRemoteRuntime("http://127.0.0.1:8082")
		cluster := NewClusterRuntime(nodeAgent1, nodeAgent2)
		srv = &server{dockerCli: cluster, store: store, service: s}
		runController(context.Background(), store, cluster)
	} else {
		dockerCli := NewDockerCLI(*node)
		srv = &server{dockerCli: dockerCli, store: store, nodeID: *node}
	}

	mux.HandleFunc("POST /containers", srv.createContainerHandler)
	mux.HandleFunc("DELETE /containers/{name}", srv.handleDeleteContainer)

	mux.HandleFunc("GET /containers", srv.listContainersHandler)
	mux.HandleFunc("GET /containers/details", srv.listContainerDetailsHandler)

	mux.HandleFunc("GET /services/nginx", srv.serviceHandler)

	if *mode == "control" {
		mux.HandleFunc("GET /deployments", srv.handleGetDeployments)
		mux.HandleFunc("POST /deployments", srv.handleCreateDeployment)
	}

	log.Printf("[%s | %s] Listening on http://127.0.0.1%s", *mode, *node, addrPort)
	if err := httpserv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server error: %v", err)
	}

}
