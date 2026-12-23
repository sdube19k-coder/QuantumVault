package companion

import (
	"strings"
	"testing"
)

func TestClockSkew(t *testing.T) {
	r := Request{Chain: "qv-test-0123456789abcdef", KeyID: strings.Repeat("a", 64), Nonce: 1, ExpiryHeight: 151, Recipient: "community-pool", Amount: 12, Session: strings.Repeat("b", 32), Challenge: strings.Repeat("c", 32), Expires: 1300}
	if !r.Valid(1000) || r.Valid(991) || !r.ValidOnDevice(991) || !r.ValidOnDevice(970) || r.ValidOnDevice(969) || r.ValidOnDevice(1300) || r.Valid(1300) {
		t.Fatal("incorrect clock boundary")
	}
}
