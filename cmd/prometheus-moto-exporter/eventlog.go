package main

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/sirupsen/logrus"

	"github.com/jahkeup/prometheus-moto-exporter/pkg/eventlog"
	"github.com/jahkeup/prometheus-moto-exporter/pkg/gather"
)

const (
	labelCategory = "category"
	labelPriority = "priority"
)

type eventLogMetrics struct {
	tracker *eventlog.Tracker

	EventsTotal   *prometheus.CounterVec
	BufferEntries *prometheus.GaugeVec
	BufferSize    prometheus.Gauge
	ScrapeSuccess prometheus.Gauge
}

func NewEventLogMetrics(tracker *eventlog.Tracker) *eventLogMetrics {
	const subsystem = "event_log"

	m := &eventLogMetrics{
		tracker: tracker,
		EventsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "events_total",
			Help:      "DOCSIS event log entries counted once per modem occurrence, labeled by category and syslog priority",
		}, []string{labelCategory, labelPriority}),
		BufferEntries: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "buffer_entries",
			Help:      "entries of each category currently in the modem event-log buffer",
		}, []string{labelCategory}),
		BufferSize: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "buffer_size",
			Help:      "entries currently in the modem event-log buffer",
		}),
		ScrapeSuccess: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "scrape_success",
			Help:      "1 if the last collect decoded a supported GetMotoStatusLog response, otherwise 0",
		}),
	}

	for _, category := range eventlog.Categories() {
		m.BufferEntries.WithLabelValues(category).Set(0)
	}

	// Restore persisted counters so a restart with --event-log-state-file
	// continues the same series instead of dropping back to zero.
	for key, count := range tracker.Counters() {
		if count <= 0 {
			continue
		}
		m.EventsTotal.WithLabelValues(key.Category, key.Priority).Add(float64(count))
	}

	return m
}

func (m *eventLogMetrics) RegisterMetrics(reg prometheus.Registerer) error {
	cs := []prometheus.Collector{
		m.EventsTotal,
		m.BufferEntries,
		m.BufferSize,
		m.ScrapeSuccess,
	}
	for _, c := range cs {
		if err := reg.Register(c); err != nil {
			return err
		}
	}
	return nil
}

func (m *eventLogMetrics) Record(info gather.EventLog) {
	if !info.Available {
		m.ScrapeSuccess.Set(0)
		return
	}

	fresh := m.tracker.Observe(info.Entries)
	for _, entry := range fresh {
		m.EventsTotal.WithLabelValues(entry.Category, entry.Priority).Inc()
	}

	counts := m.tracker.BufferCounts()
	for _, category := range eventlog.Categories() {
		m.BufferEntries.WithLabelValues(category).Set(float64(counts[category]))
	}
	m.BufferSize.Set(float64(m.tracker.BufferSize()))
	m.ScrapeSuccess.Set(1)

	if err := m.tracker.Save(); err != nil {
		logrus.WithError(err).Error("unable to persist event log state")
	}
}
