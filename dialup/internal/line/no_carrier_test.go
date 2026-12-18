package line

import "testing"

func TestNoCarrierScanner(t *testing.T) {
	var s noCarrierScanner
	forward, hungUp := s.feed([]byte("before\r\nNO "))
	if string(forward) != "before" || hungUp {
		t.Fatalf("first feed = %q, %v; want before, false", forward, hungUp)
	}
	forward, hungUp = s.feed([]byte("CARRIER\r\nafter"))
	if string(forward) != "" || !hungUp {
		t.Fatalf("second feed = %q, %v; want empty, true", forward, hungUp)
	}

	var s2 noCarrierScanner
	forward, hungUp = s2.feed([]byte("plain data"))
	if string(forward) != "plain data" || hungUp {
		t.Fatalf("plain feed = %q, %v", forward, hungUp)
	}
}
