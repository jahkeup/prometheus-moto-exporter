package eventlog

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTrackerCountsEachEntryOnceAcrossOverlappingPolls(t *testing.T) {
	tr := NewTracker(TrackerConfig{})

	first := Parse("22:58:56^Sat Dec 19 2026\n^Error (4)^DBC-ACK not received}-{22:59:32^Sat Dec 19 2026\n^Warning (5)^RNG-RSP power high}-{22:59:40^Sat Dec 19 2026\n^Critical (3)^No Ranging Response received - T3 time-out")
	newEvents := tr.Observe(first)
	assert.Len(t, newEvents, 3)
	assert.Equal(t, int64(3), tr.Total())

	// Identical buffer on the next poll must not increment counters.
	newEvents = tr.Observe(first)
	assert.Empty(t, newEvents)
	assert.Equal(t, int64(3), tr.Total())

	second := Parse("22:59:32^Sat Dec 19 2026\n^Warning (5)^RNG-RSP power high}-{22:59:40^Sat Dec 19 2026\n^Critical (3)^No Ranging Response received - T3 time-out}-{23:00:06^Sat Dec 19 2026\n^Critical (3)^Started Unicast Maintenance Ranging - No Response received - T3 time-out")
	newEvents = tr.Observe(second)
	require.Len(t, newEvents, 1)
	assert.Equal(t, CategoryT3Timeout, newEvents[0].Category)
	assert.Equal(t, int64(4), tr.Total())
	assert.Equal(t, int64(2), tr.Count(CategoryT3Timeout, "3"))
	assert.Equal(t, int64(1), tr.Count(CategoryDBCError, "4"))
	assert.Equal(t, int64(1), tr.Count(CategoryRNGRspPower, "5"))
}

func TestTrackerCountsIdenticalSameSecondEventsSeparately(t *testing.T) {
	tr := NewTracker(TrackerConfig{})
	entries := Parse("22:59:40^Sat Dec 19 2026\n^Critical (3)^No Ranging Response received - T3 time-out}-{22:59:40^Sat Dec 19 2026\n^Critical (3)^No Ranging Response received - T3 time-out")

	newEvents := tr.Observe(entries)
	assert.Len(t, newEvents, 2)
	assert.Equal(t, int64(2), tr.Count(CategoryT3Timeout, "3"))

	// Same two identical events on the next poll are not recounted.
	assert.Empty(t, tr.Observe(entries))
	assert.Equal(t, int64(2), tr.Total())
}

func TestTrackerDoesNotRecountWhenBufferRollsIdenticalEvents(t *testing.T) {
	tr := NewTracker(TrackerConfig{})

	first := Parse("22:59:40^Sat Dec 19 2026\n^Critical (3)^No Ranging Response received - T3 time-out}-{22:59:40^Sat Dec 19 2026\n^Critical (3)^No Ranging Response received - T3 time-out}-{23:00:06^Sat Dec 19 2026\n^Warning (5)^Dynamic Range Window violation")
	require.Len(t, tr.Observe(first), 3)

	// Oldest identical T3 rolled off; one identical T3 remains, plus a new T3 later.
	second := Parse("22:59:40^Sat Dec 19 2026\n^Critical (3)^No Ranging Response received - T3 time-out}-{23:00:06^Sat Dec 19 2026\n^Warning (5)^Dynamic Range Window violation}-{23:12:53^Sat Dec 19 2026\n^Critical (3)^No Ranging Response received - T3 time-out")
	newEvents := tr.Observe(second)
	require.Len(t, newEvents, 1)
	assert.Equal(t, "23:12:53", newEvents[0].TimeOfDay)
	assert.Equal(t, int64(3), tr.Count(CategoryT3Timeout, "3"))
}

func TestTrackerPersistenceRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "event-log-state.json")

	tr := NewTracker(TrackerConfig{StateFile: path})
	entries := Parse("22:58:56^Sat Dec 19 2026\n^Error (4)^DBC-ACK not received}-{22:59:40^Sat Dec 19 2026\n^Critical (3)^No Ranging Response received - T3 time-out")
	require.Len(t, tr.Observe(entries), 2)
	require.NoError(t, tr.Save())

	_, err := os.Stat(path)
	require.NoError(t, err)

	restored := NewTracker(TrackerConfig{StateFile: path})
	require.NoError(t, restored.Load())
	assert.Equal(t, int64(2), restored.Total())
	assert.Equal(t, int64(1), restored.Count(CategoryDBCError, "4"))
	assert.Equal(t, int64(1), restored.Count(CategoryT3Timeout, "3"))

	// Reloaded tracker must not recount the same buffer.
	assert.Empty(t, restored.Observe(entries))
	assert.Equal(t, int64(2), restored.Total())

	more := Parse("22:58:56^Sat Dec 19 2026\n^Error (4)^DBC-ACK not received}-{22:59:40^Sat Dec 19 2026\n^Critical (3)^No Ranging Response received - T3 time-out}-{23:13:03^Sat Dec 19 2026\n^Critical (3)^No Maintenance Broadcasts for Ranging opportunities received - T2 time-out")
	newEvents := restored.Observe(more)
	require.Len(t, newEvents, 1)
	assert.Equal(t, CategoryT2Timeout, newEvents[0].Category)
	assert.Equal(t, int64(3), restored.Total())
}

func TestTrackerLoadMissingFileStartsFresh(t *testing.T) {
	tr := NewTracker(TrackerConfig{StateFile: filepath.Join(t.TempDir(), "missing.json")})
	require.NoError(t, tr.Load())
	assert.Equal(t, int64(0), tr.Total())
}

func TestTrackerLoadCorruptFileStartsFresh(t *testing.T) {
	path := filepath.Join(t.TempDir(), "corrupt.json")
	require.NoError(t, os.WriteFile(path, []byte("{not json"), 0o600))

	tr := NewTracker(TrackerConfig{StateFile: path})
	err := tr.Load()
	require.Error(t, err)
	assert.Equal(t, int64(0), tr.Total())
}

func TestTrackerSaveWithoutStateFileIsNoop(t *testing.T) {
	tr := NewTracker(TrackerConfig{})
	require.NoError(t, tr.Save())
}

func TestTrackerBufferSnapshot(t *testing.T) {
	tr := NewTracker(TrackerConfig{})
	entries := Parse("22:58:56^Sat Dec 19 2026\n^Error (4)^DBC-ACK not received}-{22:59:40^Sat Dec 19 2026\n^Critical (3)^No Ranging Response received - T3 time-out}-{23:12:53^Sat Dec 19 2026\n^Critical (3)^No Ranging Response received - T3 time-out")
	tr.Observe(entries)

	snap := tr.BufferCounts()
	assert.Equal(t, 1, snap[CategoryDBCError])
	assert.Equal(t, 2, snap[CategoryT3Timeout])
	assert.Equal(t, 3, tr.BufferSize())
}
