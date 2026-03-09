package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/rs/zerolog"
)

type Config struct {
	Port            string
	LogLevel        string
	PollInterval    time.Duration
	ProvisionTarget string
}

func ParseConfig() (Config, error) {
	port := strings.TrimSpace(getEnv("APP_PORT", "8090"))
	pollInterval := time.Duration(parseInt(getEnv("POLL_INTERVAL_SECONDS", "1"))) * time.Second
	provisionTarget := strings.TrimSpace(getEnv("PROVISION_TARGET", "shops.edge.internal"))

	if port == "" {
		return Config{}, fmt.Errorf("parse config: APP_PORT is required")
	}
	if provisionTarget == "" {
		return Config{}, fmt.Errorf("parse config: PROVISION_TARGET is required")
	}

	return Config{
		Port:            port,
		LogLevel:        getEnv("LOG_LEVEL", "info"),
		PollInterval:    pollInterval,
		ProvisionTarget: provisionTarget,
	}, nil
}

func NewLogger(level string) (zerolog.Logger, error) {
	parsedLevel, err := zerolog.ParseLevel(level)
	if err != nil {
		return zerolog.Logger{}, fmt.Errorf("parse log level %s: %w", level, err)
	}
	zerolog.SetGlobalLevel(parsedLevel)
	logger := zerolog.New(os.Stdout).With().Timestamp().Logger()
	return logger, nil
}

type Server struct {
	service *Service
	logger  zerolog.Logger
	config  Config
}

func NewServer(service *Service, logger zerolog.Logger, config Config) *Server {
	return &Server{service: service, logger: logger, config: config}
}

func (server *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", server.handleHealth)
	mux.HandleFunc("GET /readyz", server.handleReady)
	mux.HandleFunc("GET /domains", server.handleListDomains)
	mux.HandleFunc("POST /domains", server.handleCreateDomain)
	mux.HandleFunc("GET /domains/", server.handleGetDomain)
	mux.HandleFunc("POST /domains/", server.handleInjectProof)

	return server.logging(server.recoverer(mux))
}

func (server *Server) handleHealth(response http.ResponseWriter, _ *http.Request) {
	writeJSON(response, http.StatusOK, map[string]any{
		"service": "custom-domain-automation",
		"status":  "ok",
	})
}

func (server *Server) handleReady(response http.ResponseWriter, _ *http.Request) {
	ready := server.service.IsReady(server.config.PollInterval * 3)
	statusCode := http.StatusOK
	if !ready {
		statusCode = http.StatusServiceUnavailable
	}
	writeJSON(response, statusCode, map[string]any{
		"service": "custom-domain-automation",
		"ready":   ready,
	})
}

func (server *Server) handleListDomains(response http.ResponseWriter, _ *http.Request) {
	domains, err := server.service.ListDomains()
	if err != nil {
		writeError(response, http.StatusInternalServerError, err)
		return
	}
	writeJSON(response, http.StatusOK, map[string]any{"domains": domains})
}

func (server *Server) handleCreateDomain(response http.ResponseWriter, request *http.Request) {
	var input CreateDomainInput
	if err := json.NewDecoder(request.Body).Decode(&input); err != nil {
		writeError(response, http.StatusBadRequest, fmt.Errorf("decode request body: %w", err))
		return
	}

	domain, err := server.service.RegisterDomain(input)
	if err != nil {
		writeError(response, http.StatusBadRequest, err)
		return
	}

	writeJSON(response, http.StatusCreated, map[string]any{"domain": domain})
}

func (server *Server) handleGetDomain(response http.ResponseWriter, request *http.Request) {
	domainID, action, ok := parseDomainPath(request.URL.Path)
	if !ok || action != "" {
		http.NotFound(response, request)
		return
	}

	domain, exists, err := server.service.GetDomain(domainID)
	if err != nil {
		writeError(response, http.StatusInternalServerError, err)
		return
	}
	if !exists {
		writeError(response, http.StatusNotFound, fmt.Errorf("domain %s not found", domainID))
		return
	}

	writeJSON(response, http.StatusOK, map[string]any{"domain": domain})
}

func (server *Server) handleInjectProof(response http.ResponseWriter, request *http.Request) {
	domainID, action, ok := parseDomainPath(request.URL.Path)
	if !ok || action != "dns-proof" {
		http.NotFound(response, request)
		return
	}

	var input InjectProofInput
	if err := json.NewDecoder(request.Body).Decode(&input); err != nil {
		writeError(response, http.StatusBadRequest, fmt.Errorf("decode request body: %w", err))
		return
	}
	if strings.TrimSpace(input.Value) == "" {
		writeError(response, http.StatusBadRequest, fmt.Errorf("dns proof value is required"))
		return
	}

	domain, err := server.service.InjectProof(domainID, input.Value)
	if err != nil {
		statusCode := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			statusCode = http.StatusNotFound
		}
		writeError(response, statusCode, err)
		return
	}

	writeJSON(response, http.StatusAccepted, map[string]any{
		"domain":  domain,
		"message": "proof accepted for verification polling",
	})
}

func (server *Server) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		startedAt := time.Now()
		writer := &statusRecorder{ResponseWriter: response, statusCode: http.StatusOK}
		next.ServeHTTP(writer, request)

		server.logger.Info().
			Str("method", request.Method).
			Str("path", request.URL.Path).
			Int("status_code", writer.statusCode).
			Dur("latency", time.Since(startedAt)).
			Msg("handled request")
	})
}

func (server *Server) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				server.logger.Error().Any("panic", recovered).Msg("recovered panic")
				writeError(response, http.StatusInternalServerError, fmt.Errorf("internal server error"))
			}
		}()
		next.ServeHTTP(response, request)
	})
}

func (server *Server) Start(ctx context.Context) error {
	httpServer := &http.Server{
		Addr:              ":" + server.config.Port,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
	}()

	server.logger.Info().Str("port", server.config.Port).Msg("starting server")
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("listen and serve: %w", err)
	}
	return nil
}

func writeError(response http.ResponseWriter, statusCode int, err error) {
	writeJSON(response, statusCode, map[string]any{"error": err.Error()})
}

func writeJSON(response http.ResponseWriter, statusCode int, payload any) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(statusCode)
	_ = json.NewEncoder(response).Encode(payload)
}

func parseDomainPath(path string) (string, string, bool) {
	trimmedPath := strings.TrimPrefix(path, "/domains/")
	if trimmedPath == path || trimmedPath == "" {
		return "", "", false
	}
	segments := strings.Split(trimmedPath, "/")
	if len(segments) == 1 {
		return segments[0], "", true
	}
	if len(segments) == 2 {
		return segments[0], segments[1], true
	}
	return "", "", false
}

type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (recorder *statusRecorder) WriteHeader(statusCode int) {
	recorder.statusCode = statusCode
	recorder.ResponseWriter.WriteHeader(statusCode)
}

func getEnv(key string, fallback string) string {
	value := strings.TrimSpace(strings.Trim(os.Getenv(key), "\""))
	if value == "" {
		return fallback
	}
	return value
}

func parseInt(value string) int {
	parsedValue, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || parsedValue <= 0 {
		return 1
	}
	return parsedValue
}
