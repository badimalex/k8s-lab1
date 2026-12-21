package main

import "sync"

type Deployment struct {
	Name     string
	Image    string
	Replicas int
}

// Store — потокобезопасное хранилище в памяти.
type Store struct {
	mu    sync.RWMutex
	items map[string]Deployment
}

// NewStore инициализирует и возвращает новый экземпляр Store.
func NewStore() *Store {
	return &Store{
		items: make(map[string]Deployment),
	}
}

func (s *Store) Save(d Deployment) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Защита на случай, если структуру создали через &Store{} без NewStore()
	if s.items == nil {
		s.items = make(map[string]Deployment)
	}

	s.items[d.Name] = d
}

func (s *Store) Get(name string) (Deployment, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	d, ok := s.items[name]
	return d, ok
}

func (s *Store) List() []Deployment {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Deployment, 0, len(s.items))
	for _, d := range s.items {
		result = append(result, d)
	}

	return result
}
