package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"tel42dialup/internal/config"
	"tel42dialup/internal/line"
)

func runLine() {
	cfg, err := config.LoadConfig(defaultConfigPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "line: %v\n", err)
		os.Exit(1)
	}
	instance, index, err := instanceFromEnv(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "line: %v\n", err)
		os.Exit(1)
	}

	logger := log.New(os.Stderr, fmt.Sprintf("line %s: ", instance.Name), log.LstdFlags)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	err = line.Serve(ctx, line.Options{
		Device:       config.ModemDevice(index),
		InitString:   instance.ModemInitString,
		LoginProgram: instance.LoginProgram,
		Logf:         logger.Printf,
	})
	if err != nil && !errors.Is(err, context.Canceled) {
		logger.Printf("fatal: %v", err)
		os.Exit(1)
	}
}

func instanceFromEnv(cfg *config.Config) (*config.Instance, int, error) {
	if name := os.Getenv("INSTANCE_NAME"); name != "" {
		instance, index := cfg.FindInstance(name)
		if instance == nil {
			return nil, 0, fmt.Errorf("instance not found: %s", name)
		}
		return instance, index, nil
	}

	if value := os.Getenv("INSTANCE_INDEX"); value != "" {
		index, err := strconv.Atoi(value)
		if err != nil {
			return nil, 0, fmt.Errorf("invalid instance index: %s", value)
		}
		instance := cfg.InstanceAt(index)
		if instance == nil {
			return nil, 0, fmt.Errorf("instance index out of range: %d", index)
		}
		return instance, index, nil
	}

	return nil, 0, errors.New("INSTANCE_NAME or INSTANCE_INDEX environment variable required")
}
