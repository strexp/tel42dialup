// Package config defines the tel42dialup configuration file and its validation.
package config

import (
	"encoding/json"
	"fmt"
	"os"
)

const (
	// DefaultSIPPort is the local SIP port of the first instance. Each
	// following instance gets the next port unless sip_port is set.
	DefaultSIPPort = 5060

	DefaultModemInitString = "ATE0\\12AT+MS=103,1\\12ATS0=1\\12"
	DefaultLoginProgram    = "/usr/local/bin/dmodem-login"
)

// Instance represents one modem and its SIP account.
type Instance struct {
	Name     string `json:"name"`
	SIPLogin string `json:"sip_login"`
	SIPPort  int    `json:"sip_port,omitempty"`
	// SIPListenAddr and SIPAcceptFrom are passed to dmodemd as
	// SIP_LISTEN_ADDR and SIP_ACCEPT_FROM.
	SIPListenAddr string `json:"sip_listen_addr,omitempty"`
	SIPAcceptFrom string `json:"sip_accept_from,omitempty"`

	ModemInitString string `json:"modem_init_string,omitempty"`
	LoginProgram    string `json:"login_program,omitempty"`
}

// Config is the top-level configuration file.
type Config struct {
	Instances []Instance `json:"instances"`
}

// LoadConfig reads and validates a configuration file.
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}
