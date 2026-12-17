package main

import (
	"sync"

	"hoopsim/engine"
)

// store is where the server keeps the one saved game.
type store interface {
	read() (*engine.League, error)
	write(lg *engine.League) error
	exists() bool
}

// saves returns the server's store: the file at savePath unless one is set.
func (s *server) saves() store {
	if s.store != nil {
		return s.store
	}
	return fileStore{s.savePath}
}

// fileStore keeps the save in a file (the normal edition).
type fileStore struct{ path string }

func (f fileStore) read() (*engine.League, error) { return engine.Load(f.path) }
func (f fileStore) write(lg *engine.League) error { return lg.Save(f.path) }
func (f fileStore) exists() bool                  { return fileExists(f.path) }

// memStore keeps the save as JSON in memory (the browser edition, where the
// page code persists the bytes itself).
type memStore struct {
	mu   sync.Mutex
	data []byte
}

func (m *memStore) read() (*engine.League, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return engine.Decode(m.data)
}

func (m *memStore) write(lg *engine.League) error {
	data, err := lg.Encode()
	if err != nil {
		return err
	}
	m.mu.Lock()
	m.data = data
	m.mu.Unlock()
	return nil
}

func (m *memStore) exists() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.data) > 0
}

// set replaces the saved bytes (a save the page read from its own storage).
func (m *memStore) set(b []byte) {
	m.mu.Lock()
	m.data = append([]byte(nil), b...)
	m.mu.Unlock()
}

// bytes returns a copy of the saved bytes, nil when there is no save.
func (m *memStore) bytes() []byte {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.data) == 0 {
		return nil
	}
	return append([]byte(nil), m.data...)
}
