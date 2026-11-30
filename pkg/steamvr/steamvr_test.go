package steamvr

import (
	"errors"
	"testing"
)

func TestQueryReal(t *testing.T) {
	d, err := Query()
	if errors.Is(err, ErrNotRunning) || errors.Is(err, ErrUnavailable) {
		if IsRunning() {
			t.Fatalf("IsRunning = true, Query = %v", err)
		}
		t.Skipf("Query: %v", err)
	}
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if !IsRunning() {
		t.Fatal("IsRunning = false after successful Query")
	}
	t.Logf("devices=%+v", d)
}
