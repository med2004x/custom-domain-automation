package app

import "time"

type DomainStatus string

const (
	StatusPendingVerification DomainStatus = "pending_verification"
	StatusVerified            DomainStatus = "verified"
	StatusActive              DomainStatus = "active"
)

type Domain struct {
	ID                string       `json:"id"`
	TenantID          string       `json:"tenant_id"`
	Hostname          string       `json:"hostname"`
	Status            DomainStatus `json:"status"`
	VerificationName  string       `json:"verification_name"`
	VerificationValue string       `json:"verification_value"`
	ProvisionTarget   string       `json:"provision_target"`
	VerifiedAt        *time.Time   `json:"verified_at,omitempty"`
	ActivatedAt       *time.Time   `json:"activated_at,omitempty"`
	CreatedAt         time.Time    `json:"created_at"`
	UpdatedAt         time.Time    `json:"updated_at"`
}

type CreateDomainInput struct {
	TenantID string `json:"tenant_id"`
	Hostname string `json:"hostname"`
}

type InjectProofInput struct {
	Value string `json:"value"`
}

type DomainRepository interface {
	Create(domain Domain) (Domain, error)
	Update(domain Domain) (Domain, error)
	GetByID(domainID string) (Domain, bool, error)
	List() ([]Domain, error)
}

type DNSProvider interface {
	LookupTXT(hostname string) (string, bool, error)
	UpsertTXT(hostname string, value string) error
	ProvisionTarget(hostname string, target string) error
	LookupTarget(hostname string) (string, bool, error)
}
