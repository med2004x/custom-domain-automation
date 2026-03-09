package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/med2004x/custom-domain-automation/src/app"
	"github.com/rs/zerolog"
)

func TestCreateDomainRejectsInvalidHostname(t *testing.T) {
	service := app.NewService(app.NewMemoryRepository(), app.NewMemoryDNSProvider(), zerolog.Nop(), "shops.edge.internal")
	server := app.NewServer(service, zerolog.Nop(), app.Config{
		Port:            "8090",
		LogLevel:        "info",
		PollInterval:    time.Second,
		ProvisionTarget: "shops.edge.internal",
	})

	request := httptest.NewRequest(http.MethodPost, "/domains", strings.NewReader(`{"tenant_id":"tenant-atlas","hostname":"bad host"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	server.Handler().ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestInjectProofEndpointAcceptsKnownDomain(t *testing.T) {
	service := app.NewService(app.NewMemoryRepository(), app.NewMemoryDNSProvider(), zerolog.Nop(), "shops.edge.internal")
	domain, err := service.RegisterDomain(app.CreateDomainInput{
		TenantID: "tenant-atlas",
		Hostname: "shop.atlas.example",
	})
	if err != nil {
		t.Fatalf("register domain: %v", err)
	}

	server := app.NewServer(service, zerolog.Nop(), app.Config{
		Port:            "8090",
		LogLevel:        "info",
		PollInterval:    time.Second,
		ProvisionTarget: "shops.edge.internal",
	})

	request := httptest.NewRequest(http.MethodPost, "/domains/"+domain.ID+"/dns-proof", strings.NewReader(`{"value":"`+domain.VerificationValue+`"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	server.Handler().ServeHTTP(response, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, response.Code)
	}

	var payload map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if payload["message"] != "proof accepted for verification polling" {
		t.Fatalf("unexpected response message: %#v", payload["message"])
	}
}
