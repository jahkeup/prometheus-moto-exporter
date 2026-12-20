package eventlog

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

const (
	stateVersion = 1
	maxSeen      = 5000
)

// TrackerConfig controls optional persistence of de-duplication state.
type TrackerConfig struct {
	StateFile string
}

// Tracker de-duplicates modem event-log buffers across polls and keeps
// cumulative counters. It is safe for concurrent use.
type Tracker struct {
	mu sync.Mutex

	stateFile string

	seen       map[string]int64
	counters   map[string]int64
	lastBuffer []string
	buffer     []Entry
}

type persistedState struct {
	Version    int              `json:"version"`
	Seen       map[string]int64 `json:"seen"`
	Counters   map[string]int64 `json:"counters"`
	LastBuffer []string         `json:"last_buffer"`
}

// CounterKey is a bounded Prometheus label pair.
type CounterKey struct {
	Category string
	Priority string
}

// NewTracker returns an in-memory tracker. When StateFile is set, Load and
// Save persist fingerprints and counters across process restarts.
func NewTracker(cfg TrackerConfig) *Tracker {
	return &Tracker{
		stateFile: cfg.StateFile,
		seen:      map[string]int64{},
		counters:  map[string]int64{},
	}
}

// Load restores persisted state. A missing file is not an error. A corrupt
// file returns an error and leaves the tracker empty.
func (t *Tracker) Load() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.stateFile == "" {
		return nil
	}

	data, err := os.ReadFile(t.stateFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	var state persistedState
	if err := json.Unmarshal(data, &state); err != nil {
		t.resetLocked()
		return fmt.Errorf("parse event log state: %w", err)
	}

	t.seen = state.Seen
	if t.seen == nil {
		t.seen = map[string]int64{}
	}
	t.counters = state.Counters
	if t.counters == nil {
		t.counters = map[string]int64{}
	}
	t.lastBuffer = append([]string(nil), state.LastBuffer...)
	return nil
}

// Save writes state to StateFile using a temp file and rename. It is a no-op
// when persistence is disabled.
func (t *Tracker) Save() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.stateFile == "" {
		return nil
	}

	state := persistedState{
		Version:    stateVersion,
		Seen:       t.seen,
		Counters:   t.counters,
		LastBuffer: t.lastBuffer,
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}

	dir := filepath.Dir(t.stateFile)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}

	tmp := t.stateFile + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, t.stateFile)
}

// Observe records a newly scraped buffer and returns entries that have not
// been counted before.
func (t *Tracker) Observe(entries []Entry) []Entry {
	t.mu.Lock()
	defer t.mu.Unlock()

	current := fingerprints(entries)
	fresh := t.freshEntriesLocked(entries, current)
	now := time.Now().Unix()

	occ := occurrenceNumbers(entries)
	counted := make([]Entry, 0, len(fresh))
	freshStart := len(entries) - len(fresh)
	useSuffix := freshStart >= 0 && sameEntries(suffixEntries(entries, len(fresh)), fresh)

	fallbackOcc := map[string]int{}
	for i, entry := range fresh {
		var n int
		if useSuffix {
			n = occ[freshStart+i]
		} else {
			base := entry.baseFingerprint()
			fallbackOcc[base]++
			n = fallbackOcc[base]
		}
		fp := occurrenceKey(entry.baseFingerprint(), n)
		t.seen[fp] = now
		t.counters[counterKey(entry.Category, entry.Priority)]++
		counted = append(counted, entry)
	}

	// Remember every currently buffered occurrence so a later fallback pass
	// (missing LastBuffer) still treats them as seen.
	seenOcc := map[string]int{}
	for _, entry := range entries {
		base := entry.baseFingerprint()
		seenOcc[base]++
		fp := occurrenceKey(base, seenOcc[base])
		if _, ok := t.seen[fp]; !ok {
			t.seen[fp] = now
		}
	}

	t.pruneSeenLocked()
	t.lastBuffer = current
	t.buffer = append([]Entry(nil), entries...)
	return counted
}

func (t *Tracker) freshEntriesLocked(entries []Entry, current []string) []Entry {
	if len(t.lastBuffer) > 0 {
		overlap := suffixPrefixOverlap(t.lastBuffer, current)
		if overlap > 0 || len(entries) == 0 {
			return append([]Entry(nil), entries[overlap:]...)
		}
	}
	return t.unseenByOccurrence(entries)
}

func (t *Tracker) unseenByOccurrence(entries []Entry) []Entry {
	occ := map[string]int{}
	var fresh []Entry
	for _, entry := range entries {
		base := entry.baseFingerprint()
		occ[base]++
		fp := occurrenceKey(base, occ[base])
		if _, ok := t.seen[fp]; ok {
			continue
		}
		fresh = append(fresh, entry)
	}
	return fresh
}

// Count returns the cumulative de-duplicated count for a category/priority.
func (t *Tracker) Count(category, priority string) int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.counters[counterKey(category, priority)]
}

// Total returns the cumulative number of unique events counted.
func (t *Tracker) Total() int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	var n int64
	for _, v := range t.counters {
		n += v
	}
	return n
}

// Counters returns a copy of cumulative counts keyed by category and priority.
func (t *Tracker) Counters() map[CounterKey]int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make(map[CounterKey]int64, len(t.counters))
	for k, v := range t.counters {
		category, priority := splitCounterKey(k)
		out[CounterKey{Category: category, Priority: priority}] = v
	}
	return out
}

// BufferCounts returns the current buffer size by category.
func (t *Tracker) BufferCounts() map[string]int {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := map[string]int{}
	for _, entry := range t.buffer {
		out[entry.Category]++
	}
	return out
}

// BufferSize returns the number of entries in the last observed buffer.
func (t *Tracker) BufferSize() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.buffer)
}

func (t *Tracker) pruneSeenLocked() {
	if len(t.seen) <= maxSeen {
		return
	}
	type pair struct {
		fp string
		ts int64
	}
	all := make([]pair, 0, len(t.seen))
	for fp, ts := range t.seen {
		all = append(all, pair{fp: fp, ts: ts})
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].ts == all[j].ts {
			return all[i].fp < all[j].fp
		}
		return all[i].ts < all[j].ts
	})
	drop := len(t.seen) - maxSeen
	for i := 0; i < drop; i++ {
		delete(t.seen, all[i].fp)
	}
}

func (t *Tracker) resetLocked() {
	t.seen = map[string]int64{}
	t.counters = map[string]int64{}
	t.lastBuffer = nil
	t.buffer = nil
}

func fingerprints(entries []Entry) []string {
	out := make([]string, len(entries))
	for i, entry := range entries {
		out[i] = entry.baseFingerprint()
	}
	return out
}

func suffixPrefixOverlap(prev, curr []string) int {
	max := len(prev)
	if len(curr) < max {
		max = len(curr)
	}
	for k := max; k > 0; k-- {
		if equalStrings(prev[len(prev)-k:], curr[:k]) {
			return k
		}
	}
	return 0
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func occurrenceNumbers(entries []Entry) []int {
	occ := map[string]int{}
	out := make([]int, len(entries))
	for i, entry := range entries {
		base := entry.baseFingerprint()
		occ[base]++
		out[i] = occ[base]
	}
	return out
}

func occurrenceKey(base string, n int) string {
	return fmt.Sprintf("%s\x1f#%d", base, n)
}

func counterKey(category, priority string) string {
	return category + "|" + priority
}

func splitCounterKey(key string) (string, string) {
	for i := 0; i < len(key); i++ {
		if key[i] == '|' {
			return key[:i], key[i+1:]
		}
	}
	return key, priorityUnknown
}

func suffixEntries(entries []Entry, n int) []Entry {
	if n <= 0 {
		return nil
	}
	if n > len(entries) {
		n = len(entries)
	}
	return entries[len(entries)-n:]
}

func sameEntries(a, b []Entry) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].baseFingerprint() != b[i].baseFingerprint() {
			return false
		}
	}
	return true
}
