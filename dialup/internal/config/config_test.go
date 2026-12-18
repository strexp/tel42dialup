package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadConfigDefaults(t *testing.T) {
	path := writeConfig(t, `{
		"instances": [
			{"name": "one", "sip_login": "a:b@example.com"},
			{"name": "two", "sip_login": "c:d@example.com", "sip_port": 6000}
		]
	}`)

	config, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := config.Instances[0].SIPPort; got != 5060 {
		t.Errorf("first instance port = %d, want 5060", got)
	}
	if got := config.Instances[1].SIPPort; got != 6000 {
		t.Errorf("explicit port = %d, want 6000", got)
	}
	if got := config.Instances[0].ModemInitString; got != DefaultModemInitString {
		t.Errorf("default init string = %q", got)
	}
	if got := config.Instances[0].LoginProgram; got != DefaultLoginProgram {
		t.Errorf("default login program = %q", got)
	}
	if DefaultLoginProgram != "/usr/local/bin/dmodem-login" {
		t.Errorf("default login program is not D-Modem/login: %q", DefaultLoginProgram)
	}
}

func TestLoadConfigRejectsDuplicatePorts(t *testing.T) {
	path := writeConfig(t, `{
		"instances": [
			{"name": "one", "sip_login": "a:b@example.com", "sip_port": 5060},
			{"name": "two", "sip_login": "c:d@example.com", "sip_port": 5060}
		]
	}`)

	if _, err := LoadConfig(path); err == nil || !strings.Contains(err.Error(), "same sip_port") {
		t.Fatalf("expected duplicate sip_port error, got %v", err)
	}
}

func TestLoadConfigRejectsDuplicateNames(t *testing.T) {
	path := writeConfig(t, `{
		"instances": [
			{"name": "one", "sip_login": "a:b@example.com", "sip_port": 5060},
			{"name": "one", "sip_login": "c:d@example.com", "sip_port": 5061}
		]
	}`)

	if _, err := LoadConfig(path); err == nil || !strings.Contains(err.Error(), "duplicate instance name") {
		t.Fatalf("expected duplicate name error, got %v", err)
	}
}

func TestModemDeviceName(t *testing.T) {
	if got := ModemDevice(3); got != "/dev/ttyDM3" {
		t.Errorf("ModemDevice(3) = %q", got)
	}
	if got := ModemName(3); got != "dmodem3" {
		t.Errorf("ModemName(3) = %q", got)
	}
}
