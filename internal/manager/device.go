package manager

import bs "BSManager/pkg/basestation"

func (m *Manager) syncBSPower() error {
	return bs.SetPower(m.powerOn.Load())
}

func (m *Manager) GetTrackerCount() int {
	return m.trackerCount
}

func (m *Manager) IsHMDConnected() bool {
	return m.hmdConnected.Load()
}

func (m *Manager) SetStatus(isActive bool) error {
	m.powerOn.Store(isActive)
	m.onStatusChanging(isActive)
	err := m.syncBSPower()
	if err != nil {
		return err
	}
	m.onStatusChanged(isActive)
	return nil
}
