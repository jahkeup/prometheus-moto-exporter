package eventlog

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClassify(t *testing.T) {
	cases := []struct {
		message  string
		category string
	}{
		{"No Ranging Response received - T3 time-out;CM-MAC=aa:bb:cc:dd:ee:ff", CategoryT3Timeout},
		{"Started Unicast Maintenance Ranging - No Response received - T3 time-out", CategoryT3Timeout},
		{"Received Response to Broadcast Maintenance Request, But no Unicast Maintenance opportunities received - T4 time out", CategoryT4Timeout},
		{"No Maintenance Broadcasts for Ranging opportunities received - T2 time-out", CategoryT2Timeout},
		{"RNG-RSP CCAP Commanded Power in Excess of 6 dB Below the Value Corresponding to the Top of the DRW", CategoryRNGRspPower},
		{"Dynamic Range Window violation", CategoryDRWViolation},
		{"DBC-ACK not received;CM-MAC=aa:bb:cc:dd:ee:ff", CategoryDBCError},
		{"DBC-REQ Mismatch Between Calculated Value for P1.6hi Compared to CCAP Provided Value", CategoryDBCError},
		{"SYNC Timing Synchronization failure", CategorySyncTiming},
		{"US profile assignment change. US Chan ID: 8; Previous Profile: 11 13; New Profile: 12 13.", CategoryProfileChange},
		{"CM-STATUS message sent. Event Type Code: 24; Chan ID: 33; DSID: N/A; MAC Addr: N/A; OFDM/OFDMA Profile ID: 2.", CategoryCMStatus},
		{"DHCP FAILED - Discover sent, no offer received", CategoryDHCPOrTime},
		{"Received Response to Broadcast Maintenance Request, But no Unicast Maintenance opportunities received - T4 timeout", CategoryT4Timeout},
		{"TLV-11 - unrecognized OID", CategoryOther},
	}

	for _, tc := range cases {
		t.Run(tc.category+"/"+tc.message[:min(24, len(tc.message))], func(t *testing.T) {
			assert.Equal(t, tc.category, Classify(tc.message))
		})
	}
}

func TestCategoriesAreBounded(t *testing.T) {
	seen := map[string]struct{}{}
	for _, c := range Categories() {
		_, dup := seen[c]
		assert.False(t, dup, "duplicate category %s", c)
		seen[c] = struct{}{}
		assert.NotContains(t, c, " ")
		assert.NotContains(t, c, ":")
	}
	assert.Contains(t, Categories(), CategoryOther)
	assert.LessOrEqual(t, len(Categories()), 16)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
