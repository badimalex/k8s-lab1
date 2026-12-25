package main

import "testing"

func TestRemoteListContainers(t *testing.T) {
	runtime := NewRemoteRuntime("http://127.0.0.1:8082")

	containers, err := runtime.ListContainers()
	if err != nil {
		t.Fatal(err)
	}

	for _, c := range containers {
		t.Logf("Name: %s | Running: %v | Address: %s | Labels: %v",
			c.Name, c.Running, c.Address, c.Labels)

		if c.Labels["app"] == "nginx" &&
			c.Running &&
			c.Address != "" {
			return
		}
	}

	t.Fatal("no running nginx container with address")
}
