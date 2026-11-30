package basestation

import (
	"errors"
	"testing"
	"time"
)

func TestIsBaseStationName(t *testing.T) {
	tests := map[string]bool{
		"LHB-1A2B3C":  true,
		"lhb-1a2b3c":  true,
		"LHB":         false,
		"LHBX":        false,
		"XLHB-1A2B3C": false,
		"":            false,
	}
	for name, want := range tests {
		if got := isBaseStationName(name); got != want {
			t.Errorf("isBaseStationName(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestPowerLabel(t *testing.T) {
	tests := map[byte]string{0x00: "SLEEP", 0x01: "Booting", 0x02: "STANDBY", 0x0b: "ON", 0x09: "Booting"}
	for in, want := range tests {
		if got := powerLabel(in); got != want {
			t.Errorf("powerLabel(0x%02x) = %q, want %q", in, got, want)
		}
	}
}

func TestNoDevice(t *testing.T) {
	SetDeviceControl(nil)
	if err := SetPower(true); !errors.Is(err, ErrNoDevice) {
		t.Errorf("SetPower = %v, want ErrNoDevice", err)
	}
	if _, err := GetPowerState(); !errors.Is(err, ErrNoDevice) {
		t.Errorf("GetPowerState = %v, want ErrNoDevice", err)
	}
	if err := SetPowerSome(false); !errors.Is(err, ErrNoDevice) {
		t.Errorf("SetPowerSome = %v, want ErrNoDevice", err)
	}
}

func TestInvalidAddressDoesNotTouchAdapter(t *testing.T) {
	if err := Identify("not-a-mac"); err == nil {
		t.Fatal("Identify(invalid) = nil, want error")
	}
}

func TestDisconnectWithoutConnection(t *testing.T) {
	if err := Disconnect(); err != nil {
		t.Errorf("Disconnect = %v, want nil", err)
	}
}

func TestStopScanningWhenNotScanning(t *testing.T) {
	if err := StopScanning(); err != nil {
		t.Errorf("StopScanning = %v, want nil", err)
	}
	if IsScanning() {
		t.Error("IsScanning = true, want false")
	}
}

func TestRunRecoversPanic(t *testing.T) {
	err := run(func() error { panic("boom") })
	if err == nil {
		t.Fatal("run(panic) = nil, want error")
	}
	if err := run(func() error { return nil }); err != nil {
		t.Fatalf("run after panic = %v, want nil", err)
	}
}

func TestRunTimeoutAndBusy(t *testing.T) {
	prev := opTimeout
	opTimeout = 30 * time.Millisecond
	defer func() { opTimeout = prev }()

	block := make(chan struct{})
	if err := run(func() error { <-block; return nil }); !errors.Is(err, ErrTimeout) {
		t.Fatalf("run(blocked) = %v, want ErrTimeout", err)
	}
	if err := run(func() error { return nil }); !errors.Is(err, ErrBusy) {
		t.Fatalf("run while stuck = %v, want ErrBusy", err)
	}
	close(block)
	deadline := time.Now().Add(time.Second)
	for {
		err := run(func() error { return nil })
		if err == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("run after release = %v, want nil", err)
		}
	}
}

func TestStaleConnIsNotDisconnectedTwice(t *testing.T) {
	const addr = "AA:BB:CC:DD:EE:01"
	c := &conn{gen: 0}
	connMu.Lock()
	conns[addr] = c
	drops[addr] = 1
	connMu.Unlock()
	defer func() {
		connMu.Lock()
		delete(conns, addr)
		delete(drops, addr)
		connMu.Unlock()
	}()

	if err := release(addr, c); err != nil {
		t.Fatalf("release(stale) = %v, want nil", err)
	}
	connMu.Lock()
	_, ok := conns[addr]
	connMu.Unlock()
	if ok {
		t.Error("stale conn still registered")
	}
}
