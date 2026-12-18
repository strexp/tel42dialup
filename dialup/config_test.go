package main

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
	if got := config.Instances[0].ModemInitString; got != defaultModemInitString {
		t.Errorf("default init string = %q", got)
	}
	if got := config.Instances[0].AGETTYProgram; got != defaultAGETTYProgram {
		t.Errorf("default agetty program = %q", got)
	}
	if defaultAGETTYProgram != "/usr/local/bin/dmodem-login" {
		t.Errorf("default agetty program is not D-Modem/login: %q", defaultAGETTYProgram)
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

func TestInstanceEnvReplacesInheritedValue(t *testing.T) {
	env := instanceEnv([]string{"PATH=/bin", "SIP_LOGIN=inherited:inherited@inherited"}, map[string]string{
		"SIP_LOGIN": "override:override@override",
	})

	var login []string
	for _, item := range env {
		if strings.HasPrefix(item, "SIP_LOGIN=") {
			login = append(login, item)
		}
	}
	if len(login) != 1 || login[0] != "SIP_LOGIN=override:override@override" {
		t.Errorf("SIP_LOGIN entries = %v", login)
	}
}

func TestModemTTYNameForAgetty(t *testing.T) {
	if got := modemDevice(3); got != "/dev/ttyDM3" {
		t.Errorf("modemDevice(3) = %q", got)
	}
	if got := modemTTYName(3); got != "ttyDM3" {
		t.Errorf("modemTTYName(3) = %q, agetty expects a name without /dev/", got)
	}

	argv := agettyArgv(&InstanceConfig{AGETTYProgram: "/usr/local/bin/dmodem-login"}, 3)
	if got := argv[len(argv)-1]; got != "ttyDM3" {
		t.Errorf("agetty device argument = %q, want ttyDM3", got)
	}
}
