package core

import "time"

type Onlooker struct {
	DeviceID    string
	Name        string
	Address     string
	Way         string
	OnlyWatches bool
	Since       time.Time
	BeganBefore bool
}

type Onlookers interface {
	Of(deviceID string) []Onlooker
}
