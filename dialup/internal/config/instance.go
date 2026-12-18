package config

import "fmt"

// ModemName returns the dmodemd name for an instance. D-Modem derives the
// pty link from the trailing digits, so instance i is always /dev/ttyDMi.
func ModemName(index int) string {
	return fmt.Sprintf("dmodem%d", index)
}

// ModemDevice returns the D-Modem serial device for an instance.
func ModemDevice(index int) string {
	return fmt.Sprintf("/dev/ttyDM%d", index)
}

// FindInstance returns an instance and its index by name, or nil and -1 if
// not found.
func (c *Config) FindInstance(name string) (*Instance, int) {
	for i := range c.Instances {
		if c.Instances[i].Name == name {
			return &c.Instances[i], i
		}
	}
	return nil, -1
}

// InstanceAt returns an instance by index, or nil if out of range.
func (c *Config) InstanceAt(index int) *Instance {
	if index < 0 || index >= len(c.Instances) {
		return nil
	}
	return &c.Instances[index]
}
