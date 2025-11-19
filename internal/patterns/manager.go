package patterns

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
	
	"github.com/logparser/parserd/internal/engine"
	"github.com/logparser/parserd/internal/models"
)

type Manager struct {
	defaultPath   string
	customersPath string
	reloadCh      chan *models.ReloadMessage
	mu            sync.RWMutex
}

func NewManager(defaultPath, customersPath string, reloadCh chan *models.ReloadMessage) *Manager {
	return &Manager{
		defaultPath:   defaultPath,
		customersPath: customersPath,
		reloadCh:      reloadCh,
	}
}

func (m *Manager) Initialize() error {
	if err := os.MkdirAll(filepath.Dir(m.defaultPath), 0755); err != nil {
		return fmt.Errorf("failed to create default pattern dir: %w", err)
	}
	
	if err := engine.InitializeEngine(m.defaultPath, ""); err != nil {
		return fmt.Errorf("failed to initialize engine: %w", err)
	}
	
	return nil
}

func (m *Manager) LoadPatterns(workerID int) error {
	customerPath := filepath.Join(m.customersPath, fmt.Sprintf("customer%d", workerID), "patterns.xml")
	
	if _, err := os.Stat(customerPath); err == nil {
		return engine.ReloadPatternDB(customerPath, workerID)
	}
	
	return engine.ReloadPatternDB(m.defaultPath, workerID)
}

func (m *Manager) TriggerReload(workerID int) error {
	msg := &models.ReloadMessage{
		WorkerId: workerID,
		Wait:     make(chan bool, 1),
	}
	
	m.reloadCh <- msg
	
	select {
	case success := <-msg.Wait:
		if !success {
			return fmt.Errorf("reload failed for worker %d", workerID)
		}
	case <-time.After(30 * time.Second):
		return fmt.Errorf("reload timeout for worker %d", workerID)
	}
	
	return nil
}
