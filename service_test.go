package main

import (
	"slices"
	"testing"
)

func TestSelectContainers(t *testing.T) {
	containers := []Container{
		{
			Name: "nginx-1",
			Labels: map[string]string{
				"app": "nginx",
				"env": "prod",
			},
			Running: true,
		},
		{
			Name: "nginx-2",
			Labels: map[string]string{
				"app": "nginx",
				"env": "dev",
			},
			Running: true,
		},
		{
			Name: "nginx-3",
			Labels: map[string]string{
				"app": "nginx",
				"env": "prod",
			},
			Running: false,
		},
		{
			Name:    "postgres-1",
			Labels:  map[string]string{"app": "postgres"},
			Running: true,
		},
		{
			Name:    "unknown-1",
			Running: true,
		},
	}

	tests := []struct {
		name     string
		selector map[string]string
		expected []string
	}{
		{
			name:     "Single label",
			selector: map[string]string{"app": "nginx"},
			expected: []string{"nginx-1", "nginx-2"},
		},
		{
			name: "Multiple labels",
			selector: map[string]string{
				"app": "nginx",
				"env": "prod",
			},
			expected: []string{"nginx-1"},
		},
		{
			name:     "No matching containers",
			selector: map[string]string{"app": "redis"},
			expected: []string{},
		},
		{
			name:     "Missing label",
			selector: map[string]string{"region": "eu"},
			expected: []string{},
		},
		{
			name:     "Empty selector",
			selector: map[string]string{},
			expected: []string{
				"nginx-1", "nginx-2",
				"postgres-1", "unknown-1",
			},
		},
		{
			name:     "Nil selector",
			selector: nil,
			expected: []string{
				"nginx-1", "nginx-2",
				"postgres-1", "unknown-1",
			},
		},
		{
			name:     "Missing label with empty value",
			selector: map[string]string{"region": ""},
			expected: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SelectContainers(containers, tt.selector)

			actual := []string{}
			for _, c := range result {
				actual = append(actual, c.Name)
			}

			t.Logf("Selector: %v", tt.selector)
			t.Logf("Expected: %v", tt.expected)
			t.Logf("Actual:   %v", actual)

			if !slices.Equal(actual, tt.expected) {
				t.Fatal("FAIL")
			}

			t.Log("PASS")
		})
	}
}

func TestSelectContainersEmptyInput(t *testing.T) {
	result := SelectContainers(nil, map[string]string{
		"app": "nginx",
	})

	if len(result) != 0 {
		t.Fatalf("Expected 0 containers, got %d", len(result))
	}
}
