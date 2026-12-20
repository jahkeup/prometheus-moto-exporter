package main

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jahkeup/prometheus-moto-exporter/pkg/eventlog"
	"github.com/jahkeup/prometheus-moto-exporter/pkg/gather"
)

func TestEventLogMetricsDedupAndBoundedLabels(t *testing.T) {
	tracker := eventlog.NewTracker(eventlog.TrackerConfig{})
	metrics := NewEventLogMetrics(tracker)
	reg := prometheus.NewRegistry()
	require.NoError(t, metrics.RegisterMetrics(reg))

	entries := eventlog.Parse("22:58:56^Sat Dec 19 2026\n^Error (4)^DBC-ACK not received;CM-MAC=aa:bb:cc:dd:ee:ff}-{22:59:40^Sat Dec 19 2026\n^Critical (3)^No Ranging Response received - T3 time-out;CM-MAC=aa:bb:cc:dd:ee:ff")
	metrics.Record(gather.EventLog{Available: true, Entries: entries})
	metrics.Record(gather.EventLog{Available: true, Entries: entries})

	families, err := reg.Gather()
	require.NoError(t, err)

	var events float64
	for _, family := range families {
		for _, metric := range family.GetMetric() {
			for _, label := range metric.GetLabel() {
				assert.NotContains(t, label.GetValue(), "aa:bb:cc:dd:ee:ff")
				assert.NotContains(t, label.GetValue(), "DBC-ACK")
			}
		}
		if family.GetName() == "moto_event_log_events_total" {
			for _, metric := range family.GetMetric() {
				events += metric.GetCounter().GetValue()
			}
		}
	}
	assert.Equal(t, float64(2), events)
}

func TestEventLogMetricsUnsupportedDoesNotResetCounters(t *testing.T) {
	tracker := eventlog.NewTracker(eventlog.TrackerConfig{})
	metrics := NewEventLogMetrics(tracker)
	reg := prometheus.NewRegistry()
	require.NoError(t, metrics.RegisterMetrics(reg))

	entries := eventlog.Parse("22:59:40^Sat Dec 19 2026\n^Critical (3)^No Ranging Response received - T3 time-out")
	metrics.Record(gather.EventLog{Available: true, Entries: entries})
	metrics.Record(gather.EventLog{Available: false})

	families, err := reg.Gather()
	require.NoError(t, err)

	var success float64
	var events float64
	for _, family := range families {
		switch family.GetName() {
		case "moto_event_log_scrape_success":
			success = family.GetMetric()[0].GetGauge().GetValue()
		case "moto_event_log_events_total":
			for _, metric := range family.GetMetric() {
				events += metric.GetCounter().GetValue()
			}
		}
	}
	assert.Equal(t, float64(0), success)
	assert.Equal(t, float64(1), events)
}
