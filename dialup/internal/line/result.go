package line

import "strings"

func isConnectResult(line string) bool {
	line = strings.TrimSpace(line)
	return line == "CONNECT" || strings.HasPrefix(line, "CONNECT ")
}

// logIdleLine reports unexpected result codes without flooding the log with
// ringing, caller ID and routine OK responses.
func (o Options) logIdleLine(line string) {
	line = strings.TrimSpace(line)
	if line == "" || line == "OK" || line == "RING" || line == "NO CARRIER" ||
		line == "ERROR" || strings.HasPrefix(line, "RING") ||
		strings.HasPrefix(line, "+CLIP:") || strings.HasPrefix(line, "+VCID") ||
		strings.HasPrefix(line, "+CRING:") || strings.HasPrefix(line, "DATE =") ||
		strings.HasPrefix(line, "TIME =") || strings.HasPrefix(line, "Modulation:") ||
		strings.HasPrefix(line, "Protocol:") || strings.HasPrefix(line, "Compression:") ||
		strings.HasPrefix(line, "TxRate:") {
		return
	}
	o.logf("modem: %s", line)
}
