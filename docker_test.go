package main

import "testing"

func TestListContainers(t *testing.T) {
	d := NewDockerCLI("node-2")

	containers, err := d.ListContainers()
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("Total containers: %d", len(containers))

	for _, c := range containers {
		t.Logf(
			"Name: %s | Labels: %v | Running: %t",
			c.Name,
			c.Labels,
			c.Running,
		)
	}
}
