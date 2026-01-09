package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/zhinea/ssh-port-forwardr/models"
)

type AppData struct {
	Servers []models.Server `json:"servers"`
	// Mapping ServerID -> List of ForwardConfigs
	Forwards map[string][]models.ForwardConfig `json:"forwards"`
}

type Storage struct {
	mu       sync.RWMutex
	filePath string
	Data     AppData
}

func NewStorage(filePath string) (*Storage, error) {
	s := &Storage{
		filePath: filePath,
		Data: AppData{
			Servers:  []models.Server{},
			Forwards: make(map[string][]models.ForwardConfig),
		},
	}

	if err := s.Load(); err != nil {
		// If file doesn't exist, we just start fresh
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	return s, nil
}

func (s *Storage) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.filePath)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, &s.Data)
}

func (s *Storage) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := json.MarshalIndent(s.Data, "", "  ")
	if err != nil {
		return err
	}

	dir := filepath.Dir(s.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	return os.WriteFile(s.filePath, data, 0644)
}

func (s *Storage) AddServer(server models.Server) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Data.Servers = append(s.Data.Servers, server)
	// Init forwards list for this server
	if s.Data.Forwards == nil {
		s.Data.Forwards = make(map[string][]models.ForwardConfig)
	}
	s.Data.Forwards[server.ID] = []models.ForwardConfig{}
	return nil // Save should be called explicitly or deferred? Let's keep it manual for now or call save here.
}

func (s *Storage) UpdateServer(server models.Server) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, srv := range s.Data.Servers {
		if srv.ID == server.ID {
			s.Data.Servers[i] = server
			return nil
		}
	}
	return fmt.Errorf("server not found")
}

func (s *Storage) DeleteServer(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, srv := range s.Data.Servers {
		if srv.ID == id {
			s.Data.Servers = append(s.Data.Servers[:i], s.Data.Servers[i+1:]...)
			delete(s.Data.Forwards, id) // Cascade delete forwards
			return nil
		}
	}
	return fmt.Errorf("server not found")
}

func (s *Storage) UpdateForward(forward models.ForwardConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	forwards, ok := s.Data.Forwards[forward.ServerID]
	if !ok {
		return fmt.Errorf("server not found")
	}

	for i, fwd := range forwards {
		if fwd.ID == forward.ID {
			s.Data.Forwards[forward.ServerID][i] = forward
			return nil
		}
	}
	return fmt.Errorf("forward not found")
}

func (s *Storage) DeleteForward(serverID, forwardID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	forwards, ok := s.Data.Forwards[serverID]
	if !ok {
		return fmt.Errorf("server not found")
	}

	for i, fwd := range forwards {
		if fwd.ID == forwardID {
			s.Data.Forwards[serverID] = append(forwards[:i], forwards[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("forward not found")
}

func (s *Storage) AddForward(config models.ForwardConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.Data.Forwards == nil {
		s.Data.Forwards = make(map[string][]models.ForwardConfig)
	}

	forwards := s.Data.Forwards[config.ServerID]
	s.Data.Forwards[config.ServerID] = append(forwards, config)
	return nil
}

// Simple getters
func (s *Storage) GetServers() []models.Server {
	s.mu.RLock()
	defer s.mu.RUnlock()
	// Return copy to avoid race conditions if caller modifies slice
	result := make([]models.Server, len(s.Data.Servers))
	copy(result, s.Data.Servers)
	return result
}

func (s *Storage) GetForwards(serverID string) []models.ForwardConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if list, ok := s.Data.Forwards[serverID]; ok {
		result := make([]models.ForwardConfig, len(list))
		copy(result, list)
		return result
	}
	return []models.ForwardConfig{}
}

func (s *Storage) SaveData() error {
	return s.Save()
}
