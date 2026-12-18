package config

import (
	"fmt"
	"regexp"
)

var validName = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

func (c *Config) validate() error {
	names := make(map[string]bool, len(c.Instances))
	ports := make(map[int]string, len(c.Instances))

	for i := range c.Instances {
		inst := &c.Instances[i]

		if inst.Name == "" {
			return fmt.Errorf("instance %d: name is required", i)
		}
		if !validName.MatchString(inst.Name) || inst.Name == "." || inst.Name == ".." {
			return fmt.Errorf("instance %q: name may only contain letters, digits, '_', '.' and '-'", inst.Name)
		}
		if names[inst.Name] {
			return fmt.Errorf("duplicate instance name %q", inst.Name)
		}
		names[inst.Name] = true

		if inst.SIPLogin == "" {
			return fmt.Errorf("instance %q: sip_login is required", inst.Name)
		}

		inst.applyDefaults(i)
		if inst.SIPPort < 1 || inst.SIPPort > 65535 {
			return fmt.Errorf("instance %q: sip_port must be between 1 and 65535", inst.Name)
		}
		if other, ok := ports[inst.SIPPort]; ok {
			return fmt.Errorf("instances %q and %q use the same sip_port %d", other, inst.Name, inst.SIPPort)
		}
		ports[inst.SIPPort] = inst.Name
	}
	return nil
}

func (inst *Instance) applyDefaults(index int) {
	if inst.SIPPort == 0 {
		inst.SIPPort = DefaultSIPPort + index
	}
	if inst.ModemInitString == "" {
		inst.ModemInitString = DefaultModemInitString
	}
	if inst.LoginProgram == "" {
		inst.LoginProgram = DefaultLoginProgram
	}
}
