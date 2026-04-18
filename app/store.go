package main

import (
	"sync"
	"time"
)

type Value struct {
	data string
	expiryAt time.Time
}

type Store struct {
	mu  sync.RWMutex
	kv map[string]Value
}

func (s *Store) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.kv[key] = Value{data: value}
}

func (s *Store) SetWithExpiration(key, value string, expiryTimeMillis int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.kv[key] = Value{data: value, expiryAt: time.Now().Add(time.Duration(expiryTimeMillis) * time.Millisecond)}
}


func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, exists := s.kv[key]
	if !exists {
		return "", false
	}
	if !value.expiryAt.IsZero() && time.Now().After(value.expiryAt) {
		// Key has expired, delete it
		s.mu.RUnlock()
		s.mu.Lock()
		delete(s.kv, key)
		s.mu.Unlock()
		s.mu.RLock()
		return "", false
	}
	return value.data, true
}

func NewStore() *Store {
	return &Store{
		kv: make(map[string]Value),
	}
}