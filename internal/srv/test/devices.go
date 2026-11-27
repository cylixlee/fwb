package test

import "github.com/cylixlee/fwb/internal/domain"

// Devices is an in-memory domain.DeviceRepository recording what it was asked
// to store.
type Devices struct {
	File        string
	InstallErr  error
	RemoveErr   error
	ExistingErr error
	Specs       []domain.DeviceSpec
	Entries     []domain.DeviceEntry
	RemovedIDs  []string
}

func (d *Devices) Existing() ([]domain.DeviceEntry, error) {
	return d.Entries, d.ExistingErr
}

func (d *Devices) Install(spec domain.DeviceSpec) (string, error) {
	d.Specs = append(d.Specs, spec)
	return d.File, d.InstallErr
}

func (d *Devices) Remove(id string) (string, error) {
	d.RemovedIDs = append(d.RemovedIDs, id)
	return d.File, d.RemoveErr
}
