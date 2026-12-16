package store

import "strings"

func (s *Store) emptyKeyValidate(key string) bool {
	if strings.TrimSpace(key) == "" {
		return false
	}
	return true
}

func (s *Store) emptyValueValidate(value string) bool {
	if strings.TrimSpace(value) == "" {
		return false
	}
	return true
}
