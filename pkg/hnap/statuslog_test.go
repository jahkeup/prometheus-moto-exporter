package hnap

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnmarshalSampleGetMotoStatusLog(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "getmotostatuslog.json"))
	require.NoError(t, err)

	var resp MotoStatusLogResponse
	require.NoError(t, json.Unmarshal(data, &resp))
	assert.Equal(t, OK, resp.Result)
	assert.True(t, resp.Supported())
	assert.Contains(t, resp.LogList, "DBC-ACK not received")
	assert.Contains(t, resp.LogList, "}-{")
}

func TestUnmarshalGetMotoStatusLogDirectObject(t *testing.T) {
	raw := []byte(`{"MotoStatusLogList":"22:58:56^Sat Dec 19 2026\n^Error (4)^DBC-ACK not received","GetMotoStatusLogResult":"OK"}`)

	var resp MotoStatusLogResponse
	require.NoError(t, json.Unmarshal(raw, &resp))
	assert.Equal(t, OK, resp.Result)
	assert.True(t, resp.Supported())
	assert.Equal(t, "22:58:56^Sat Dec 19 2026\n^Error (4)^DBC-ACK not received", resp.LogList)
}

func TestUnmarshalGetMotoStatusLogResponseWrapper(t *testing.T) {
	raw := []byte(`{"GetMotoStatusLogResponse":{"MotoStatusLogList":"","GetMotoStatusLogResult":"OK"}}`)

	var resp MotoStatusLogResponse
	require.NoError(t, json.Unmarshal(raw, &resp))
	assert.Equal(t, OK, resp.Result)
	assert.True(t, resp.Supported())
	assert.Empty(t, resp.LogList)
}

func TestUnmarshalGetMotoStatusLogStringEncoded(t *testing.T) {
	inner := `{"MotoStatusLogList":"","GetMotoStatusLogResult":"OK"}`
	raw, err := json.Marshal(inner)
	require.NoError(t, err)

	var resp MotoStatusLogResponse
	require.NoError(t, json.Unmarshal(raw, &resp))
	assert.True(t, resp.Supported())
}

func TestUnmarshalGetMotoStatusLogUnsupportedResult(t *testing.T) {
	raw := []byte(`{"MotoStatusLogList":"","GetMotoStatusLogResult":"ERROR"}`)

	var resp MotoStatusLogResponse
	require.NoError(t, json.Unmarshal(raw, &resp))
	assert.Equal(t, "ERROR", resp.Result)
	assert.False(t, resp.Supported())
}

func TestUnmarshalGetMotoStatusLogEmptyObject(t *testing.T) {
	var resp MotoStatusLogResponse
	require.NoError(t, json.Unmarshal([]byte(`{}`), &resp))
	assert.False(t, resp.Supported())
}
