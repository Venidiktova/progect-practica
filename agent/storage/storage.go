package storage

import (
	"os/exec"
	"sync"
)

type ReplicaStorage struct {
	mu       sync.Mutex
	replicas map[string]*exec.Cmd
}

func NewReplicaStorage() *ReplicaStorage {
	return &ReplicaStorage{
		replicas: make(map[string]*exec.Cmd),
	}
}

func (s *ReplicaStorage) Add(id string, cmd *exec.Cmd) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.replicas[id] = cmd
}

func (s *ReplicaStorage) Get(id string) (*exec.Cmd, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cmd, exists := s.replicas[id]
	return cmd, exists
}

func (s *ReplicaStorage) Delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.replicas, id)
}

func (s *ReplicaStorage) GetAll() map[string]*exec.Cmd {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make(map[string]*exec.Cmd, len(s.replicas))
	for k, v := range s.replicas {
		result[k] = v
	}
	return result
}
