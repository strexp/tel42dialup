package line

import "testing"

func TestIsConnectResult(t *testing.T) {
	for _, line := range []string{"CONNECT", "CONNECT 56000", "CONNECT 33600/ARQ/V34"} {
		if !isConnectResult(line) {
			t.Errorf("isConnectResult(%q) = false", line)
		}
	}
	for _, line := range []string{"RING", "NO CARRIER", "CONNECTING", "OK"} {
		if isConnectResult(line) {
			t.Errorf("isConnectResult(%q) = true", line)
		}
	}
}
