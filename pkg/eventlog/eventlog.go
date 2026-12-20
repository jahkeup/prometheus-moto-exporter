package eventlog

import (
	"regexp"
	"strings"
	"time"
)

const (
	CategoryT3Timeout     = "t3_timeout"
	CategoryT4Timeout     = "t4_timeout"
	CategoryT2Timeout     = "t2_timeout"
	CategoryRNGRspPower   = "rng_rsp_power"
	CategoryDRWViolation  = "drw_violation"
	CategoryDBCError      = "dbc_error"
	CategorySyncTiming    = "sync_timing"
	CategoryProfileChange = "profile_change"
	CategoryCMStatus      = "cm_status"
	CategoryDHCPOrTime    = "dhcp_or_time"
	CategoryOther         = "other"

	rowSep = "}-{"
	colSep = "^"

	priorityUnknown = "unknown"
	severityUnknown = "unknown"
)

var (
	priorityRE = regexp.MustCompile(`\((\d+)\)`)

	categories = []string{
		CategoryT3Timeout,
		CategoryT4Timeout,
		CategoryT2Timeout,
		CategoryRNGRspPower,
		CategoryDRWViolation,
		CategoryDBCError,
		CategorySyncTiming,
		CategoryProfileChange,
		CategoryCMStatus,
		CategoryDHCPOrTime,
		CategoryOther,
	}

	dateLayouts = []string{
		"Mon Jan 2 2006",
		"Mon Jan _2 2006",
	}
)

// Entry is one parsed DOCSIS event-log row. Message is retained for
// fingerprinting and classification only; it must never be used as a
// Prometheus label.
type Entry struct {
	TimeOfDay string
	Date      string
	Level     string
	Priority  string
	Severity  string
	Message   string
	Category  string
	Timestamp time.Time
}

// Categories returns the bounded set of event classification labels.
func Categories() []string {
	out := make([]string, len(categories))
	copy(out, categories)
	return out
}

// Parse splits a MotoStatusLogList payload into entries. Unparseable rows are
// skipped so a single corrupt record cannot drop the rest of the buffer.
func Parse(raw string) []Entry {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}

	parts := strings.Split(raw, rowSep)
	entries := make([]Entry, 0, len(parts))
	for _, part := range parts {
		entry, ok := parseEntry(part)
		if !ok {
			continue
		}
		entries = append(entries, entry)
	}
	return entries
}

func parseEntry(part string) (Entry, bool) {
	part = strings.TrimSpace(part)
	if part == "" {
		return Entry{}, false
	}

	fields := strings.SplitN(part, colSep, 4)
	if len(fields) < 4 {
		return Entry{}, false
	}

	timeOfDay := strings.TrimSpace(fields[0])
	date := strings.TrimSpace(fields[1])
	level := strings.TrimSpace(fields[2])
	message := strings.TrimSpace(fields[3])
	if timeOfDay == "" || date == "" || level == "" {
		return Entry{}, false
	}

	priority, severity := parsePriority(level)
	entry := Entry{
		TimeOfDay: timeOfDay,
		Date:      date,
		Level:     level,
		Priority:  priority,
		Severity:  severity,
		Message:   message,
		Category:  Classify(message),
		Timestamp: parseTimestamp(date, timeOfDay),
	}
	return entry, true
}

func parsePriority(level string) (priority, severity string) {
	severity = severityUnknown
	priority = priorityUnknown

	lower := strings.ToLower(level)
	switch {
	case strings.Contains(lower, "emerg"):
		severity = "emergency"
	case strings.Contains(lower, "alert"):
		severity = "alert"
	case strings.Contains(lower, "crit"):
		severity = "critical"
	case strings.Contains(lower, "err"):
		severity = "error"
	case strings.Contains(lower, "warn"):
		severity = "warning"
	case strings.Contains(lower, "notice"):
		severity = "notice"
	case strings.Contains(lower, "info"):
		severity = "informational"
	case strings.Contains(lower, "debug"):
		severity = "debug"
	}

	if m := priorityRE.FindStringSubmatch(level); len(m) == 2 {
		priority = m[1]
	} else if severity != severityUnknown {
		priority = severityToPriority(severity)
	}
	return priority, severity
}

func severityToPriority(severity string) string {
	// Motorola MB8611 logs use Critical (3), Error (4), Warning (5), Notice (6).
	switch severity {
	case "emergency":
		return "0"
	case "alert":
		return "1"
	case "critical":
		return "3"
	case "error":
		return "4"
	case "warning":
		return "5"
	case "notice":
		return "6"
	case "informational":
		return "6"
	case "debug":
		return "7"
	default:
		return priorityUnknown
	}
}

func parseTimestamp(date, timeOfDay string) time.Time {
	if strings.EqualFold(date, "Time Not Established") || strings.EqualFold(timeOfDay, "Time Not Established") {
		return time.Time{}
	}

	stamp := date + " " + timeOfDay
	for _, layout := range dateLayouts {
		if ts, err := time.ParseInLocation(layout+" 15:04:05", stamp, time.Local); err == nil {
			return ts
		}
	}
	return time.Time{}
}

// Classify maps a DOCSIS event message onto a bounded category label.
func Classify(message string) string {
	m := strings.ToLower(message)
	switch {
	case strings.Contains(m, "t3 time"):
		return CategoryT3Timeout
	case strings.Contains(m, "t4 time"):
		return CategoryT4Timeout
	case strings.Contains(m, "t2 time"):
		return CategoryT2Timeout
	case strings.Contains(m, "rng-rsp") && strings.Contains(m, "power"):
		return CategoryRNGRspPower
	case strings.Contains(m, "dynamic range window") || strings.Contains(m, "drw"):
		return CategoryDRWViolation
	case strings.Contains(m, "dbc-"):
		return CategoryDBCError
	case strings.Contains(m, "profile assignment") || strings.Contains(m, "profile change"):
		return CategoryProfileChange
	case strings.Contains(m, "cm-status"):
		return CategoryCMStatus
	case strings.Contains(m, "sync") || strings.Contains(m, "timing"):
		return CategorySyncTiming
	case strings.Contains(m, "dhcp") || strings.Contains(m, "tod") || strings.Contains(m, "time of day"):
		return CategoryDHCPOrTime
	default:
		return CategoryOther
	}
}

func (e Entry) baseFingerprint() string {
	return e.TimeOfDay + "\x1f" + e.Date + "\x1f" + e.Level + "\x1f" + e.Message
}
