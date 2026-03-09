package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/med2004x/custom-domain-automation/src/app"
)

func main() {
	config, err := app.ParseConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "configuration error: %v\n", err)
		os.Exit(1)
	}

	logger, err := app.NewLogger(config.LogLevel)
	if err != nil {
		fmt.Fprintf(os.Stderr, "logger error: %v\n", err)
		os.Exit(1)
	}

	repository := app.NewMemoryRepository()
	provider := app.NewMemoryDNSProvider()
	service := app.NewService(repository, provider, logger, config.ProvisionTarget)
	server := app.NewServer(service, logger, config)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go service.Poll(ctx, config.PollInterval)

	if err := server.Start(ctx); err != nil {
		logger.Error().Err(err).Msg("server exited")
		os.Exit(1)
	}
}
