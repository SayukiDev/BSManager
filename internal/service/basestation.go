package service

import (
	"BSManager/log"
	bs "BSManager/pkg/basestation"

	"go.uber.org/zap"
)

type BaseStation struct {
	Name string `json:"name"`
	Addr string `json:"addr"`
	RSSI int    `json:"rssi"`
}

func (s *Service) SetOnScanUpdate(f func()) {
	if f == nil {
		f = func() {}
	}
	s.onScanUpdate = f
}

func (s *Service) SetOnScanStopped(f func(error)) {
	if f == nil {
		f = func(error) {}
	}
	s.onScanStopped = f
}

func (s *Service) handleScanStopped(err error) {
	s.scanning.Store(false)
	if err != nil {
		log.Error("scan failed", zap.Error(err))
	} else {
		log.Info("scan finished")
	}
	s.onScanStopped(err)
}

func (s *Service) StartScan() error {
	s.scanning.Store(true)
	log.Info("realtime scan start")
	if err := bs.Scanning(0); err != nil {
		s.scanning.Store(bs.IsScanning())
		log.Error("realtime scan error", zap.Error(err))
		return err
	}
	return nil
}

func (s *Service) StopScan() error {
	err := bs.StopScanning()
	if err != nil {
		log.Warn("stop scanning error", zap.Error(err))
	}
	return err
}

func (s *Service) GetScanedBaseStations() []BaseStation {
	temp := bs.GetBaseStation()
	bss := make([]BaseStation, 0, len(temp))
	for _, b := range temp {
		bss = append(bss, BaseStation{
			Name: b.Name,
			Addr: b.Addr,
			RSSI: int(b.RSSI),
		})
	}
	return bss
}

func (s *Service) IsScanning() bool {
	return s.scanning.Load()
}

func (s *Service) GetPowerState() (map[string]string, error) {
	s.opMu.Lock()
	defer s.opMu.Unlock()
	states, err := bs.GetPowerState()
	if err != nil {
		if len(states) == 0 {
			return nil, err
		}
		log.Warn("get power state partial error", zap.Error(err))
	}
	return states, nil
}

func (s *Service) GetPowerStateSome(addr ...string) (map[string]string, error) {
	s.opMu.Lock()
	defer s.opMu.Unlock()
	states, err := bs.GetPowerStateSome(addr...)
	if err != nil {
		if len(states) == 0 {
			return nil, err
		}
		log.Warn("get power state partial error", zap.Error(err))
	}
	return states, nil
}

func (s *Service) SetPower(on bool) error {
	s.opMu.Lock()
	defer s.opMu.Unlock()
	if err := s.M.SetStatus(on); err != nil {
		log.Error("set power error", zap.Bool("on", on), zap.Error(err))
		return err
	}
	return nil
}

func (s *Service) SetPowerSome(on bool, addr ...string) error {
	s.opMu.Lock()
	defer s.opMu.Unlock()
	if err := bs.SetPowerSome(on, addr...); err != nil {
		log.Error("set power error", zap.Bool("on", on), zap.Error(err))
		return err
	}
	return nil
}

func (s *Service) Identify(addr string) error {
	s.opMu.Lock()
	defer s.opMu.Unlock()
	return bs.Identify(addr)
}
