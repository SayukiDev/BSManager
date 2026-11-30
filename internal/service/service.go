package service

import (
	"BSManager/internal/manager"
	"BSManager/log"
	bs "BSManager/pkg/basestation"
	"BSManager/settings"
	"sync"
	"sync/atomic"
	"time"

	"go.uber.org/zap"
)

const warmupScan = 10 * time.Second

type Service struct {
	M    *manager.Manager
	Sets *settings.Settings

	opMu sync.Mutex

	scanning      atomic.Bool
	onScanUpdate  func()
	onScanStopped func(error)
}

func NewService(sets *settings.Settings) *Service {
	s := &Service{
		M:             manager.NewManager(sets),
		Sets:          sets,
		onScanUpdate:  func() {},
		onScanStopped: func(error) {},
	}
	bs.SetDeviceControl(sets.GetContent().EnabledAddrs())
	bs.SetOnScanUpdate(func() { s.onScanUpdate() })
	bs.SetOnScanStopped(s.handleScanStopped)
	return s
}

func (s *Service) SetOnStatusChanged(f func(bool)) {
	s.M.SetOnStatusChanged(f)
}

func (s *Service) SetOnStatusChanging(f func(bool)) {
	s.M.SetOnStatusChanging(f)
}

func (s *Service) Start() error {
	c := s.Sets.GetContent()
	if !c.Setuped || len(c.EnabledAddrs()) == 0 {
		log.Info("setup is not completed, manager is not started")
		return nil
	}
	if s.scanning.CompareAndSwap(false, true) {
		if err := bs.Scanning(warmupScan); err != nil {
			s.scanning.Store(bs.IsScanning())
			log.Error("scan failed", zap.Error(err))
		}
	}
	return s.M.Start()
}

func (s *Service) Stop() {
	s.M.Close()
}

func (s *Service) Restart() error {
	s.Stop()
	return s.Start()
}

func (s *Service) Shutdown(timeout time.Duration) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.Stop()
		if err := bs.StopScanning(); err != nil {
			log.Warn("stop scanning error", zap.Error(err))
		}
		if err := bs.Disconnect(); err != nil {
			log.Warn("disconnect error", zap.Error(err))
		}
	}()
	select {
	case <-done:
	case <-time.After(timeout):
		log.Warn("ble cleanup timed out")
	}
}
