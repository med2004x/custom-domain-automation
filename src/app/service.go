package app

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	"github.com/rs/zerolog"
)

var hostnamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*[a-z0-9]$`)

type Service struct {
	repository      DomainRepository
	dnsProvider     DNSProvider
	logger          zerolog.Logger
	provisionTarget string
	sequence        atomic.Uint64
	lastPollUnix    atomic.Int64
}

func NewService(repository DomainRepository, dnsProvider DNSProvider, logger zerolog.Logger, provisionTarget string) *Service {
	return &Service{
		repository:      repository,
		dnsProvider:     dnsProvider,
		logger:          logger,
		provisionTarget: provisionTarget,
	}
}

func (service *Service) RegisterDomain(input CreateDomainInput) (Domain, error) {
	tenantID := strings.TrimSpace(input.TenantID)
	hostname := normalizeHostname(input.Hostname)

	if tenantID == "" {
		return Domain{}, fmt.Errorf("register domain: tenant id is required")
	}
	if !hostnamePattern.MatchString(hostname) || strings.Count(hostname, ".") < 1 {
		return Domain{}, fmt.Errorf("register domain: invalid hostname %q", hostname)
	}

	now := time.Now().UTC()
	identifier := fmt.Sprintf("domain_%04d", service.sequence.Add(1))
	verificationValue := fmt.Sprintf("verify-%s-%s", identifier, strings.ReplaceAll(hostname, ".", "-"))

	domain := Domain{
		ID:                identifier,
		TenantID:          tenantID,
		Hostname:          hostname,
		Status:            StatusPendingVerification,
		VerificationName:  hostname,
		VerificationValue: verificationValue,
		ProvisionTarget:   service.provisionTarget,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	createdDomain, err := service.repository.Create(domain)
	if err != nil {
		return Domain{}, fmt.Errorf("register domain %s: %w", hostname, err)
	}

	service.logger.Info().
		Str("domain_id", createdDomain.ID).
		Str("hostname", createdDomain.Hostname).
		Msg("registered domain")

	return createdDomain, nil
}

func (service *Service) InjectProof(domainID string, value string) (Domain, error) {
	domain, exists, err := service.repository.GetByID(domainID)
	if err != nil {
		return Domain{}, fmt.Errorf("inject proof for %s: %w", domainID, err)
	}
	if !exists {
		return Domain{}, fmt.Errorf("inject proof for %s: domain not found", domainID)
	}
	if err := service.dnsProvider.UpsertTXT(domain.Hostname, strings.TrimSpace(value)); err != nil {
		return Domain{}, fmt.Errorf("inject proof for %s: %w", domainID, err)
	}
	return domain, nil
}

func (service *Service) GetDomain(domainID string) (Domain, bool, error) {
	domain, exists, err := service.repository.GetByID(domainID)
	if err != nil {
		return Domain{}, false, fmt.Errorf("get domain %s: %w", domainID, err)
	}
	return domain, exists, nil
}

func (service *Service) ListDomains() ([]Domain, error) {
	domains, err := service.repository.List()
	if err != nil {
		return nil, fmt.Errorf("list domains: %w", err)
	}
	return domains, nil
}

func (service *Service) Poll(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	service.lastPollUnix.Store(time.Now().UTC().Unix())
	for {
		select {
		case <-ctx.Done():
			service.logger.Info().Msg("stopping domain poller")
			return
		case <-ticker.C:
			if err := service.reconcileDomains(); err != nil {
				service.logger.Error().Err(err).Msg("reconcile domains")
			}
			service.lastPollUnix.Store(time.Now().UTC().Unix())
		}
	}
}

func (service *Service) IsReady(maxAge time.Duration) bool {
	lastPoll := time.Unix(service.lastPollUnix.Load(), 0)
	return !lastPoll.IsZero() && time.Since(lastPoll) <= maxAge
}

func (service *Service) reconcileDomains() error {
	domains, err := service.repository.List()
	if err != nil {
		return fmt.Errorf("reconcile domains: %w", err)
	}

	for _, domain := range domains {
		switch domain.Status {
		case StatusPendingVerification:
			recordValue, exists, lookupErr := service.dnsProvider.LookupTXT(domain.Hostname)
			if lookupErr != nil {
				return fmt.Errorf("lookup txt for %s: %w", domain.Hostname, lookupErr)
			}
			if exists && recordValue == domain.VerificationValue {
				now := time.Now().UTC()
				domain.Status = StatusVerified
				domain.VerifiedAt = &now
				domain.UpdatedAt = now
				if _, updateErr := service.repository.Update(domain); updateErr != nil {
					return fmt.Errorf("mark verified for %s: %w", domain.ID, updateErr)
				}
				service.logger.Info().Str("domain_id", domain.ID).Msg("verified domain ownership")
			}
		case StatusVerified:
			if err := service.dnsProvider.ProvisionTarget(domain.Hostname, domain.ProvisionTarget); err != nil {
				return fmt.Errorf("provision target for %s: %w", domain.ID, err)
			}
			now := time.Now().UTC()
			domain.Status = StatusActive
			domain.ActivatedAt = &now
			domain.UpdatedAt = now
			if _, updateErr := service.repository.Update(domain); updateErr != nil {
				return fmt.Errorf("activate domain %s: %w", domain.ID, updateErr)
			}
			service.logger.Info().Str("domain_id", domain.ID).Str("target", domain.ProvisionTarget).Msg("activated domain")
		}
	}

	return nil
}

func normalizeHostname(hostname string) string {
	return strings.ToLower(strings.TrimSpace(hostname))
}
