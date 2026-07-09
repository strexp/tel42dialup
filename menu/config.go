package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// InstanceConfig represents a single dial-up instance configuration
type InstanceConfig struct {
	Name            string `json:"name"`
	SIPLogin        string `json:"sip_login"`
	PJSIPIPv6       bool   `json:"pjsip_ipv6,omitempty"`
	ModemInitString string `json:"modem_init_string,omitempty"`
	AGETTYProgram   string `json:"agetty_program,omitempty"`
}

// Config represents the full configuration file
type Config struct {
	Instances []InstanceConfig `json:"instances"`
}

// LoadConfig loads configuration from a JSON file
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Apply defaults
	for i := range config.Instances {
		if config.Instances[i].ModemInitString == "" {
			config.Instances[i].ModemInitString = "ATE0\\12AT+MS=103,1\\12ATA\\12"
		}
		if config.Instances[i].AGETTYProgram == "" {
			config.Instances[i].AGETTYProgram = "/usr/local/bin/dialup"
		}
	}

	return &config, nil
}

// GetInstance returns an instance by name, or nil if not found
func (c *Config) GetInstance(name string) *InstanceConfig {
	for i := range c.Instances {
		if c.Instances[i].Name == name {
			return &c.Instances[i]
		}
	}
	return nil
}

// GetInstanceByIndex returns an instance by index (0-based), or nil if out of range
func (c *Config) GetInstanceByIndex(index int) *InstanceConfig {
	if index < 0 || index >= len(c.Instances) {
		return nil
	}
	return &c.Instances[index]
}
