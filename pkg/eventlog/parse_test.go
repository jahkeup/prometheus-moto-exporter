package eventlog

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseSampleMB8611Log(t *testing.T) {
	raw := loadSampleLogList(t)

	entries := Parse(raw)
	require.Len(t, entries, 32)

	first := entries[0]
	assert.Equal(t, "22:58:56", first.TimeOfDay)
	assert.Equal(t, "Sat Dec 19 2026", first.Date)
	assert.Equal(t, "Error (4)", first.Level)
	assert.Equal(t, "4", first.Priority)
	assert.Equal(t, "error", first.Severity)
	assert.Contains(t, first.Message, "DBC-ACK not received")
	assert.Equal(t, CategoryDBCError, first.Category)
	require.False(t, first.Timestamp.IsZero())
	assert.Equal(t, 2026, first.Timestamp.Year())
	assert.Equal(t, time.December, first.Timestamp.Month())
	assert.Equal(t, 19, first.Timestamp.Day())
	assert.Equal(t, 22, first.Timestamp.Hour())
	assert.Equal(t, 58, first.Timestamp.Minute())
	assert.Equal(t, 56, first.Timestamp.Second())

	// Date field contains an embedded newline before the next caret.
	assert.NotContains(t, first.Date, "\n")

	last := entries[len(entries)-1]
	assert.Equal(t, "23:38:54", last.TimeOfDay)
	assert.Equal(t, CategoryRNGRspPower, last.Category)
	assert.Equal(t, "5", last.Priority)
}

func TestParseEmbeddedNewlineAndMissingTrailingDelimiter(t *testing.T) {
	raw := "22:58:56^Sat Dec 19 2026\n^Error (4)^DBC-ACK not received}-{22:59:32^Sat Dec 19 2026\n^Warning (5)^RNG-RSP CCAP Commanded Power in Excess of 6 dB Below the Value Corresponding to the Top of the DRW"

	entries := Parse(raw)
	require.Len(t, entries, 2)
	assert.Equal(t, "Sat Dec 19 2026", entries[0].Date)
	assert.Equal(t, CategoryDBCError, entries[0].Category)
	assert.Equal(t, CategoryRNGRspPower, entries[1].Category)
}

func TestParseTimeNotEstablished(t *testing.T) {
	raw := "00:00:00^Time Not Established\n^Critical (3)^No Ranging Response received - T3 time-out"

	entries := Parse(raw)
	require.Len(t, entries, 1)
	assert.Equal(t, "Time Not Established", entries[0].Date)
	assert.True(t, entries[0].Timestamp.IsZero())
	assert.Equal(t, CategoryT3Timeout, entries[0].Category)
	assert.Equal(t, "3", entries[0].Priority)
}

func TestParseSkipsMalformedEntries(t *testing.T) {
	raw := "not-a-valid-entry}-{22:58:56^Sat Dec 19 2026\n^Error (4)^DBC-ACK not received}-{also bad^only two fields"

	entries := Parse(raw)
	require.Len(t, entries, 1)
	assert.Equal(t, CategoryDBCError, entries[0].Category)
}

func TestParseEmptyAndWhitespace(t *testing.T) {
	assert.Empty(t, Parse(""))
	assert.Empty(t, Parse("   \n"))
	assert.Empty(t, Parse("}-{}-{"))
}

func TestParseKeepsCaretsInsideMessage(t *testing.T) {
	raw := "01:02:03^Sat Dec 19 2026\n^Notice (6)^something with a ^ caret in the message"

	entries := Parse(raw)
	require.Len(t, entries, 1)
	assert.Equal(t, "something with a ^ caret in the message", entries[0].Message)
}

func TestParseUnknownPriority(t *testing.T) {
	raw := "01:02:03^Sat Dec 19 2026\n^WeirdLevel^mystery event"

	entries := Parse(raw)
	require.Len(t, entries, 1)
	assert.Equal(t, "unknown", entries[0].Priority)
	assert.Equal(t, "unknown", entries[0].Severity)
	assert.Equal(t, CategoryOther, entries[0].Category)
}

func loadSampleLogList(t *testing.T) string {
	t.Helper()
	path := filepath.Join("..", "hnap", "testdata", "getmotostatuslog.json")
	data, err := os.ReadFile(path)
	require.NoError(t, err)

	var payload struct {
		GetMotoStatusLog struct {
			MotoStatusLogList string `json:"MotoStatusLogList"`
		} `json:"GetMotoStatusLog"`
	}
	require.NoError(t, json.Unmarshal(data, &payload))
	require.NotEmpty(t, payload.GetMotoStatusLog.MotoStatusLogList)
	return payload.GetMotoStatusLog.MotoStatusLogList
}
