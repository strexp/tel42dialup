package line

import "bytes"

// noCarrierScanner forwards call data to the login program and removes the
// D-Modem NO CARRIER result that ends the call. Result codes are framed with
// CRLF; keeping the longest matching suffix lets the marker cross reads.
type noCarrierScanner struct {
	pending []byte
}

var noCarrierMarker = []byte("\r\nNO CARRIER\r\n")

func (s *noCarrierScanner) feed(data []byte) (forward []byte, hungUp bool) {
	buf := make([]byte, 0, len(s.pending)+len(data))
	buf = append(buf, s.pending...)
	buf = append(buf, data...)
	s.pending = nil

	if idx := bytes.Index(buf, noCarrierMarker); idx >= 0 {
		return append([]byte(nil), buf[:idx]...), true
	}

	keep := 0
	max := len(noCarrierMarker) - 1
	if len(buf) < max {
		max = len(buf)
	}
	for n := max; n > 0; n-- {
		if bytes.Equal(buf[len(buf)-n:], noCarrierMarker[:n]) {
			keep = n
			break
		}
	}
	forward = append([]byte(nil), buf[:len(buf)-keep]...)
	s.pending = append(s.pending, buf[len(buf)-keep:]...)
	return forward, false
}
