package gather

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jahkeup/prometheus-moto-exporter/pkg/hnap"
)

func TestCollectionFromMultipleIncludesEventLog(t *testing.T) {
	resp := mustMultipleResponse(t, `{
		"GetMultipleHNAPsResponse": {
			"GetMotoStatusDownstreamChannelInfoResponse": {
				"MotoConnDownstreamChannel": "1^Locked^QAM256^33^663.0^-9.3^38.8^42325^10482^"
			},
			"GetMotoStatusUpstreamChannelInfoResponse": {
				"MotoConnUpstreamChannel": "1^Locked^SC-QAM^1^5120^17.3^58.8^"
			},
			"GetHomeAddressResponse": {
				"MotoHomeMacAddress": "00:00:00:00:00:00",
				"MotoHomeIpAddress": "192.168.100.1",
				"MotoHomeIpv6Address": "::",
				"MotoHomeSfVer": "8611-19.2.18"
			},
			"GetMotoStatusSoftwareResponse": {
				"StatusSoftwareSpecVer": "DOCSIS 3.1",
				"StatusSoftwareHdVer": "V1.0",
				"StatusSoftwareSfVer": "8611-19.2.18",
				"StatusSoftwareMac": "00:00:00:00:00:00",
				"StatusSoftwareSerialNum": "4321-MB8611-1234",
				"StatusSoftwareCertificate": "Install",
				"StatusSoftwareCustomerVer": "Prod_19.2"
			},
			"GetMotoStatusConnectionInfoResponse": {
				"MotoConnSystemUpTime": "1 days 00h:00m:00s",
				"MotoConnNetworkAccess": "Allowed"
			},
			"GetHomeConnectionResponse": {
				"MotoHomeOnline": "Connected",
				"MotoHomeDownNum": "1",
				"MotoHomeUpNum": "1"
			},
			"GetMotoStatusStartupSequenceResponse": {
				"MotoConnDSFreq": "663000000 Hz",
				"MotoConnConfigurationFileComment": "config.cm"
			},
			"GetMotoStatusLogResponse": {
				"MotoStatusLogList": "22:58:56^Sat Dec 19 2026\n^Error (4)^DBC-ACK not received}-{22:59:40^Sat Dec 19 2026\n^Critical (3)^No Ranging Response received - T3 time-out",
				"GetMotoStatusLogResult": "OK"
			},
			"GetMultipleHNAPsResult": "OK"
		}
	}`)

	col, err := collectionFromMultiple(resp)
	require.NoError(t, err)
	require.NotNil(t, col)
	assert.True(t, col.Online)
	assert.Equal(t, "8611-19.2.18", col.SoftwareVersion)
	assert.Len(t, col.Downstream, 1)
	assert.Len(t, col.Upstream, 1)
	assert.True(t, col.EventLog.Available)
	assert.Len(t, col.EventLog.Entries, 2)
	assert.Equal(t, "t3_timeout", col.EventLog.Entries[1].Category)
}

func TestCollectionFromMultipleDegradesWhenEventLogMissing(t *testing.T) {
	resp := mustMultipleResponse(t, `{
		"GetMultipleHNAPsResponse": {
			"GetMotoStatusDownstreamChannelInfoResponse": {
				"MotoConnDownstreamChannel": "1^Locked^QAM256^33^663.0^-9.3^38.8^42325^10482^"
			},
			"GetMotoStatusUpstreamChannelInfoResponse": {
				"MotoConnUpstreamChannel": "1^Locked^SC-QAM^1^5120^17.3^58.8^"
			},
			"GetHomeAddressResponse": {
				"MotoHomeMacAddress": "00:00:00:00:00:00",
				"MotoHomeIpAddress": "192.168.100.1",
				"MotoHomeIpv6Address": "::",
				"MotoHomeSfVer": "8600-18.2.17"
			},
			"GetMotoStatusSoftwareResponse": {
				"StatusSoftwareSpecVer": "DOCSIS 3.1",
				"StatusSoftwareHdVer": "V1.0",
				"StatusSoftwareSfVer": "8600-18.2.17",
				"StatusSoftwareMac": "00:00:00:00:00:00",
				"StatusSoftwareSerialNum": "4321-MB8600-1234",
				"StatusSoftwareCertificate": "Install",
				"StatusSoftwareCustomerVer": "Prod_18.2"
			},
			"GetMotoStatusConnectionInfoResponse": {
				"MotoConnSystemUpTime": "1 days 00h:00m:00s",
				"MotoConnNetworkAccess": "Allowed"
			},
			"GetHomeConnectionResponse": {
				"MotoHomeOnline": "Connected",
				"MotoHomeDownNum": "1",
				"MotoHomeUpNum": "1"
			},
			"GetMotoStatusStartupSequenceResponse": {
				"MotoConnDSFreq": "663000000 Hz",
				"MotoConnConfigurationFileComment": "config.cm"
			},
			"GetMultipleHNAPsResult": "OK"
		}
	}`)

	col, err := collectionFromMultiple(resp)
	require.NoError(t, err)
	require.NotNil(t, col)
	assert.True(t, col.Online)
	assert.Len(t, col.Downstream, 1)
	assert.False(t, col.EventLog.Available)
	assert.Empty(t, col.EventLog.Entries)
}

func TestCollectionFromMultipleDegradesWhenEventLogResultNotOK(t *testing.T) {
	resp := mustMultipleResponse(t, `{
		"GetMultipleHNAPsResponse": {
			"GetMotoStatusDownstreamChannelInfoResponse": {
				"MotoConnDownstreamChannel": "1^Locked^QAM256^33^663.0^-9.3^38.8^42325^10482^"
			},
			"GetMotoStatusUpstreamChannelInfoResponse": {
				"MotoConnUpstreamChannel": "1^Locked^SC-QAM^1^5120^17.3^58.8^"
			},
			"GetHomeAddressResponse": {
				"MotoHomeMacAddress": "00:00:00:00:00:00",
				"MotoHomeIpAddress": "192.168.100.1",
				"MotoHomeIpv6Address": "::",
				"MotoHomeSfVer": "8600-18.2.17"
			},
			"GetMotoStatusSoftwareResponse": {
				"StatusSoftwareSpecVer": "DOCSIS 3.1",
				"StatusSoftwareHdVer": "V1.0",
				"StatusSoftwareSfVer": "8600-18.2.17",
				"StatusSoftwareMac": "00:00:00:00:00:00",
				"StatusSoftwareSerialNum": "4321-MB8600-1234",
				"StatusSoftwareCertificate": "Install",
				"StatusSoftwareCustomerVer": "Prod_18.2"
			},
			"GetMotoStatusConnectionInfoResponse": {
				"MotoConnSystemUpTime": "1 days 00h:00m:00s",
				"MotoConnNetworkAccess": "Allowed"
			},
			"GetHomeConnectionResponse": {
				"MotoHomeOnline": "Connected",
				"MotoHomeDownNum": "1",
				"MotoHomeUpNum": "1"
			},
			"GetMotoStatusStartupSequenceResponse": {
				"MotoConnDSFreq": "663000000 Hz",
				"MotoConnConfigurationFileComment": "config.cm"
			},
			"GetMotoStatusLogResponse": {
				"MotoStatusLogList": "",
				"GetMotoStatusLogResult": "REBOOT"
			},
			"GetMultipleHNAPsResult": "OK"
		}
	}`)

	col, err := collectionFromMultiple(resp)
	require.NoError(t, err)
	assert.True(t, col.Online)
	assert.False(t, col.EventLog.Available)
}

func TestCollectionFromMultipleEmptyEventLogIsAvailable(t *testing.T) {
	resp := mustMultipleResponse(t, `{
		"GetMultipleHNAPsResponse": {
			"GetMotoStatusDownstreamChannelInfoResponse": {
				"MotoConnDownstreamChannel": "1^Locked^QAM256^33^663.0^-9.3^38.8^42325^10482^"
			},
			"GetMotoStatusUpstreamChannelInfoResponse": {
				"MotoConnUpstreamChannel": "1^Locked^SC-QAM^1^5120^17.3^58.8^"
			},
			"GetHomeAddressResponse": {
				"MotoHomeMacAddress": "00:00:00:00:00:00",
				"MotoHomeIpAddress": "192.168.100.1",
				"MotoHomeIpv6Address": "::",
				"MotoHomeSfVer": "8611-19.2.18"
			},
			"GetMotoStatusSoftwareResponse": {
				"StatusSoftwareSpecVer": "DOCSIS 3.1",
				"StatusSoftwareHdVer": "V1.0",
				"StatusSoftwareSfVer": "8611-19.2.18",
				"StatusSoftwareMac": "00:00:00:00:00:00",
				"StatusSoftwareSerialNum": "4321-MB8611-1234",
				"StatusSoftwareCertificate": "Install",
				"StatusSoftwareCustomerVer": "Prod_19.2"
			},
			"GetMotoStatusConnectionInfoResponse": {
				"MotoConnSystemUpTime": "1 days 00h:00m:00s",
				"MotoConnNetworkAccess": "Allowed"
			},
			"GetHomeConnectionResponse": {
				"MotoHomeOnline": "Connected",
				"MotoHomeDownNum": "1",
				"MotoHomeUpNum": "1"
			},
			"GetMotoStatusStartupSequenceResponse": {
				"MotoConnDSFreq": "663000000 Hz",
				"MotoConnConfigurationFileComment": "config.cm"
			},
			"GetMotoStatusLogResponse": {
				"MotoStatusLogList": "",
				"GetMotoStatusLogResult": "OK"
			},
			"GetMultipleHNAPsResult": "OK"
		}
	}`)

	col, err := collectionFromMultiple(resp)
	require.NoError(t, err)
	assert.True(t, col.EventLog.Available)
	assert.Empty(t, col.EventLog.Entries)
}

func mustMultipleResponse(t *testing.T, raw string) hnap.GetMultipleHNAPsResponse {
	t.Helper()
	var resp hnap.GetMultipleHNAPsResponse
	require.NoError(t, json.Unmarshal([]byte(raw), &resp))
	return resp
}
