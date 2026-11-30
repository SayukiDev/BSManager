package basestation

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"tinygo.org/x/bluetooth"
)

type conn struct {
	dev      bluetooth.Device
	svc      bluetooth.DeviceService
	power    bluetooth.DeviceCharacteristic
	identify *bluetooth.DeviceCharacteristic
	gen      uint64
}

var (
	opSem = make(chan struct{}, 1)

	connMu    sync.Mutex
	targets   []string
	conns     = map[string]*conn{}
	drops     = map[string]uint64{}
	lastUse   time.Time
	idleTimer *time.Timer
)

func SetDeviceControl(addrs []string) {
	list := make([]string, 0, len(addrs))
	for _, a := range addrs {
		list = append(list, normalize(a))
	}
	connMu.Lock()
	targets = list
	connMu.Unlock()
}

func GetPowerState() (map[string]string, error) {
	states := make(map[string]string)
	err := each(controlled(), func(addr string, c *conn) error {
		buf := make([]byte, 1)
		n, err := c.power.Read(buf)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrEmptyValue
		}
		states[addr] = powerLabel(buf[0])
		return nil
	})
	if errors.Is(err, ErrTimeout) || errors.Is(err, ErrBusy) {
		return nil, err
	}
	return states, err
}

func GetPowerStateSome(addrs ...string) (map[string]string, error) {
	states := make(map[string]string)
	err := each(addrs, func(addr string, c *conn) error {
		buf := make([]byte, 1)
		n, err := c.power.Read(buf)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrEmptyValue
		}
		states[addr] = powerLabel(buf[0])
		return nil
	})
	if errors.Is(err, ErrTimeout) || errors.Is(err, ErrBusy) {
		return nil, err
	}
	return states, err
}

func SetPower(on bool) error {
	return SetPowerSome(on, controlled()...)
}

func SetPowerSome(on bool, addrs ...string) error {
	value := powerSleep
	if on {
		value = powerBooting
	}
	return each(addrs, func(_ string, c *conn) error {
		_, err := c.power.Write([]byte{value})
		return err
	})
}

func Identify(addr string) error {
	return each([]string{addr}, func(_ string, c *conn) error {
		if c.identify == nil {
			cs, err := c.svc.DiscoverCharacteristics([]bluetooth.UUID{identifyUUID})
			if err != nil {
				return err
			}
			if len(cs) == 0 {
				return ErrCharacteristicNotFound
			}
			c.identify = &cs[0]
		}
		_, err := c.identify.Write([]byte{identifyOn})
		return err
	})
}

func Disconnect() error {
	return run(closeAll)
}

func controlled() []string {
	connMu.Lock()
	defer connMu.Unlock()
	return slices.Clone(targets)
}

func run(fn func() error) error {
	t := time.NewTimer(opTimeout)
	defer t.Stop()
	select {
	case opSem <- struct{}{}:
	case <-t.C:
		return ErrBusy
	}
	done := make(chan error, 1)
	go func() {
		defer func() { <-opSem }()
		done <- protect(fn)
	}()
	select {
	case err := <-done:
		return err
	case <-t.C:
		return ErrTimeout
	}
}

func each(addrs []string, fn func(addr string, c *conn) error) error {
	if len(addrs) == 0 {
		return ErrNoDevice
	}
	return run(func() error {
		touch()
		defer touch()
		var errs []error
		for _, addr := range addrs {
			addr = normalize(addr)
			err := use(addr, func(c *conn) error { return fn(addr, c) })
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", addr, err))
			}
		}
		return errors.Join(errs...)
	})
}

func use(addr string, fn func(c *conn) error) error {
	for retried := false; ; retried = true {
		connMu.Lock()
		c := conns[addr]
		connMu.Unlock()
		cached := c != nil
		if !cached {
			var err error
			if c, err = dial(addr); err != nil {
				return err
			}
		}
		err := fn(c)
		if err == nil {
			return nil
		}
		time.Sleep(settleDelay)
		_ = release(addr, c)
		if !cached || retried {
			return err
		}
	}
}

func dial(addr string) (*conn, error) {
	if _, err := bluetooth.ParseMAC(addr); err != nil {
		return nil, err
	}
	if err := enable(); err != nil {
		return nil, err
	}
	connMu.Lock()
	gen := drops[addr]
	connMu.Unlock()

	var target bluetooth.Address
	target.Set(addr)
	dev, err := adapter.Connect(target, bluetooth.ConnectionParams{})
	if err != nil {
		return nil, err
	}
	c := &conn{dev: dev, gen: gen}
	if err := c.discover(); err != nil {
		time.Sleep(settleDelay)
		_ = release(addr, c)
		return nil, err
	}
	connMu.Lock()
	defer connMu.Unlock()
	if drops[addr] != gen {
		return nil, ErrDisconnected
	}
	conns[addr] = c
	return c, nil
}

func (c *conn) discover() error {
	ss, err := c.dev.DiscoverServices([]bluetooth.UUID{serviceUUID})
	if err != nil {
		return err
	}
	if len(ss) == 0 {
		return ErrServiceNotFound
	}
	cs, err := ss[0].DiscoverCharacteristics([]bluetooth.UUID{powerUUID})
	if err != nil {
		return err
	}
	if len(cs) == 0 {
		return ErrCharacteristicNotFound
	}
	c.svc = ss[0]
	c.power = cs[0]
	return nil
}

func release(addr string, c *conn) error {
	connMu.Lock()
	alive := drops[addr] == c.gen
	if conns[addr] == c {
		delete(conns, addr)
	}
	connMu.Unlock()
	if !alive {
		return nil
	}
	return protect(c.dev.Disconnect)
}

func closeAll() error {
	connMu.Lock()
	all := maps.Clone(conns)
	connMu.Unlock()
	var errs []error
	for addr, c := range all {
		if err := release(addr, c); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", addr, err))
		}
	}
	return errors.Join(errs...)
}

func onConnectChanged(device bluetooth.Device, connected bool) {
	defer func() { _ = recover() }()
	if connected {
		return
	}
	addr := device.Address.String()
	connMu.Lock()
	drops[addr]++
	delete(conns, addr)
	connMu.Unlock()
}

func touch() {
	connMu.Lock()
	defer connMu.Unlock()
	lastUse = time.Now()
	if idleTimer == nil {
		idleTimer = time.AfterFunc(idleTimeout, onIdle)
		return
	}
	idleTimer.Reset(idleTimeout)
}

func onIdle() {
	_ = run(func() error {
		connMu.Lock()
		idle := time.Since(lastUse) >= idleTimeout
		connMu.Unlock()
		if !idle {
			return nil
		}
		return closeAll()
	})
}
