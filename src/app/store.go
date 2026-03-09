package app

import (
	"fmt"
	"sort"
	"sync"
)

type MemoryRepository struct {
	mu      sync.RWMutex
	records map[string]Domain
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{records: make(map[string]Domain)}
}

func (repo *MemoryRepository) Create(domain Domain) (Domain, error) {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	if _, exists := repo.records[domain.ID]; exists {
		return Domain{}, fmt.Errorf("create domain %s: already exists", domain.ID)
	}
	repo.records[domain.ID] = domain
	return domain, nil
}

func (repo *MemoryRepository) Update(domain Domain) (Domain, error) {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	if _, exists := repo.records[domain.ID]; !exists {
		return Domain{}, fmt.Errorf("update domain %s: not found", domain.ID)
	}
	repo.records[domain.ID] = domain
	return domain, nil
}

func (repo *MemoryRepository) GetByID(domainID string) (Domain, bool, error) {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	domain, exists := repo.records[domainID]
	return domain, exists, nil
}

func (repo *MemoryRepository) List() ([]Domain, error) {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	domains := make([]Domain, 0, len(repo.records))
	for _, record := range repo.records {
		domains = append(domains, record)
	}

	sort.Slice(domains, func(left int, right int) bool {
		return domains[left].CreatedAt.Before(domains[right].CreatedAt)
	})

	return domains, nil
}
