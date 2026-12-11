package models

import "time"

type BeaconInfo struct {
	Id          uint64
	BeaconId    uint16
	LastPayload uint16
	LastSeen    time.Time
}
