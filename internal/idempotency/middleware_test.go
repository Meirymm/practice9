package idempotency

import "testing"

func TestStore(t *testing.T) {
	s := NewStore()
	if !s.Start("key") {
		t.Error("should start")
	}
}