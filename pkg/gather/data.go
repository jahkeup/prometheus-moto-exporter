package gather

import (
	"github.com/jahkeup/prometheus-moto-exporter/pkg/eventlog"
	"github.com/jahkeup/prometheus-moto-exporter/pkg/hnap"
)

// EventLog is the optional GetMotoStatusLog scrape result. Available is false
// when the modem omitted the action, returned a non-OK result, or sent a
// payload that could not be decoded.
type EventLog struct {
	Available bool
	Entries   []eventlog.Entry
}

type Collection struct {
	Upstream   []hnap.UpstreamInfo
	Downstream []hnap.DownstreamInfo

	Online bool

	SerialNumber    string
	SoftwareVersion string
	HardwareVersion string
	SpecVersion     string

	BootFile        string
	CustomerVersion string

	EventLog EventLog
}
