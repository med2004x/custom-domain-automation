package tests

import (
	"context"
	"testing"
	"time"

	"github.com/med2004x/custom-domain-automation/src/app"
	"github.com/rs/zerolog"
)

func TestDomainTransitionsToActiveAfterProofAppears(t *testing.T) {
	repository := app.NewMemoryRepository()
	provider := app.NewMemoryDNSProvider()
	service := app.NewService(repository, provider, zerolog.Nop(), "shops.edge.internal")

	domain, err := service.RegisterDomain(app.CreateDomainInput{
		TenantID: "tenant-atlas",
		Hostname: "shop.atlas.example",
	})
	if err != nil {
		t.Fatalf("register domain: %v", err)
	}

	if err := provider.UpsertTXT(domain.Hostname, domain.VerificationValue); err != nil {
		t.Fatalf("upsert txt: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go service.Poll(ctx, 25*time.Millisecond)

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		currentDomain, exists, getErr := service.GetDomain(domain.ID)
		if getErr != nil {
			t.Fatalf("get domain: %v", getErr)
		}
		if !exists {
			t.Fatalf("expected domain to exist")
		}
		if currentDomain.Status == app.StatusActive {
			target, ok, lookupErr := provider.LookupTarget(domain.Hostname)
			if lookupErr != nil {
				t.Fatalf("lookup target: %v", lookupErr)
			}
			if !ok || target != "shops.edge.internal" {
				t.Fatalf("expected target to be provisioned, got ok=%v target=%s", ok, target)
			}
			return
		}
		time.Sleep(25 * time.Millisecond)
	}

	t.Fatalf("domain did not become active before timeout")
}
