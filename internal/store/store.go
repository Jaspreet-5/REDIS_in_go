package store

import (
	"errors"
	"sync"
)

var KeyDoesNotExists error = errors.New("Key does not exists")
var ErrEmptyKey error = errors.New("Key is Required!")
var ErrEmptyValue error = errors.New("Value is Required!")
var ErrStoreFull error = errors.New("Store is full!")

type Store struct {
	mu      sync.RWMutex
	maxSize int
	data    map[string]string
}

func New(maxSize int) *Store {
	return &Store{
		maxSize: maxSize,
		data:    make(map[string]string),
	}
}

func (s *Store) Get(key string) (string, error) {

	if ok := s.emptyKeyValidate(key); !ok {
		return "", ErrEmptyKey
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	value, exists := s.data[key]

	if !exists {
		return "", KeyDoesNotExists
	}
	return value, nil
}

func (s *Store) Set(key, value string) error {

	if ok := s.emptyKeyValidate(key); !ok {
		return ErrEmptyKey
	}

	if ok := s.emptyValueValidate(value); !ok {
		return ErrEmptyValue
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	_, exists := s.data[key]

	if s.maxSize > 0 && len(s.data) >= s.maxSize && !exists {
		return ErrStoreFull
	}
	s.data[key] = value

	return nil
}

func (s *Store) Delete(key string) error {

	if ok := s.emptyKeyValidate(key); !ok {
		return ErrEmptyKey
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.data, key)

	return nil
}

func (s *Store) Exists(key string) bool {

	s.mu.RLock()
	defer s.mu.RUnlock()

	_, exists := s.data[key]

	return exists
}

func (s *Store) Len() int {
	total := 0

	s.mu.RLock()
	defer s.mu.RUnlock()

	for range s.data {
		total++
	}
	return total
}
