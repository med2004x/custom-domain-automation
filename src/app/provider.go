package app

import (
	"fmt"
	"sync"
)

type MemoryDNSProvider struct {
	mu      sync.RWMutex
	txt     map[string]string
	targets map[string]string
}

func NewMemoryDNSProvider() *MemoryDNSProvider {
	return &MemoryDNSProvider{
		txt:     make(map[string]string),
		targets: make(map[string]string),
	}
}

func (provider *MemoryDNSProvider) LookupTXT(hostname string) (string, bool, error) {
	provider.mu.RLock()
	defer provider.mu.RUnlock()

	value, exists := provider.txt[hostname]
	return value, exists, nil
}

func (provider *MemoryDNSProvider) UpsertTXT(hostname string, value string) error {
	provider.mu.Lock()
	defer provider.mu.Unlock()

	provider.txt[hostname] = value
	return nil
}

func (provider *MemoryDNSProvider) ProvisionTarget(hostname string, target string) error {
	provider.mu.Lock()
	defer provider.mu.Unlock()

	if target == "" {
		return fmt.Errorf("provision target for %s: empty target", hostname)
	}
	provider.targets[hostname] = target
	return nil
}

func (provider *MemoryDNSProvider) LookupTarget(hostname string) (string, bool, error) {
	provider.mu.RLock()
	defer provider.mu.RUnlock()

	value, exists := provider.targets[hostname]
	return value, exists, nil
}
