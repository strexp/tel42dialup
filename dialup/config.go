package main

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
)

const (
	// defaultSIPPort is the local SIP port of the first instance. Each
	// following instance gets the next port unless sip_port is set.
	defaultSIPPort = 5060

	defaultModemInitString = "ATE0\\12AT+MS=103,1\\12ATS0=1\\12"
	defaultAGETTYProgram   = "/usr/local/bin/dmodem-login"
)

var validName = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

// InstanceConfig represents a single dial-up instance configuration
type InstanceConfig struct {
	Name     string `json:"name"`
	SIPLogin string `json:"sip_login"`
	SIPPort  int    `json:"sip_port,omitempty"`
	// SIPListenAddr and SIPAcceptFrom are passed to dmodemd as
	// SIP_LISTEN_ADDR and SIP_ACCEPT_FROM.
	SIPListenAddr string `json:"sip_listen_addr,omitempty"`
	SIPAcceptFrom string `json:"sip_accept_from,omitempty"`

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

	names := make(map[string]bool, len(config.Instances))
	ports := make(map[int]string, len(config.Instances))
	for i := range config.Instances {
		inst := &config.Instances[i]

		if inst.Name == "" {
			return nil, fmt.Errorf("instance %d: name is required", i)
		}
		if !validName.MatchString(inst.Name) || inst.Name == "." || inst.Name == ".." {
			return nil, fmt.Errorf("instance %q: name may only contain letters, digits, '_', '.' and '-'", inst.Name)
		}
		if names[inst.Name] {
			return nil, fmt.Errorf("duplicate instance name %q", inst.Name)
		}
		names[inst.Name] = true

		if inst.SIPLogin == "" {
			return nil, fmt.Errorf("instance %q: sip_login is required", inst.Name)
		}

		if inst.SIPPort == 0 {
			inst.SIPPort = defaultSIPPort + i
		}
		if inst.SIPPort < 1 || inst.SIPPort > 65535 {
			return nil, fmt.Errorf("instance %q: sip_port must be between 1 and 65535", inst.Name)
		}
		if other, ok := ports[inst.SIPPort]; ok {
			return nil, fmt.Errorf("instances %q and %q use the same sip_port %d", other, inst.Name, inst.SIPPort)
		}
		ports[inst.SIPPort] = inst.Name

		if inst.ModemInitString == "" {
			inst.ModemInitString = defaultModemInitString
		}
		if inst.AGETTYProgram == "" {
			inst.AGETTYProgram = defaultAGETTYProgram
		}
	}

	return &config, nil
}

// modemName returns the dmodemd name for an instance. D-Modem derives the
// pty link from the trailing digits, so instance i is always /dev/ttyDMi.
func modemName(index int) string {
	return fmt.Sprintf("dmodem%d", index)
}

// modemDevice returns the D-Modem serial device for an instance.
func modemDevice(index int) string {
	return fmt.Sprintf("/dev/ttyDM%d", index)
}

// modemTTYName returns the device name for agetty, which prepends /dev/
// itself. Passing the full path would make agetty open /dev//dev/ttyDM<n>.
func modemTTYName(index int) string {
	return fmt.Sprintf("ttyDM%d", index)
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
