package store

import (
	"errors"
	"sync"
)

var KeyDoesNotExists error = errors.New("Key does not exists")

type Store struct {
	mu   sync.RWMutex
	data map[string]string
}

func (s *Store) Get(key string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	value, exists := s.data[key]

	if !exists {
		return "", KeyDoesNotExists
	}
	return value, nil
}

func (s *Store) Set(key, value string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = value

	return "Record SET!", true
}

func (s *Store) Delete(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, exists := s.data[key]

	if !exists {
		return false
	}

	delete(s.data, key)

	return true
}

func (s *Store) Exists(key string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	_, exists := s.data[key]

	return exists
}

func New() *Store {
	return &Store{
		data: make(map[string]string),
	}
}
