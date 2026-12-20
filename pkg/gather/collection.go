package gather

import (
	"encoding/json"
	"fmt"

	"github.com/sirupsen/logrus"

	"github.com/jahkeup/prometheus-moto-exporter/pkg/eventlog"
	"github.com/jahkeup/prometheus-moto-exporter/pkg/hnap"
)

func collectionFromMultiple(response hnap.GetMultipleHNAPsResponse) (*Collection, error) {
	var (
		upstream       hnap.UpstreamChannelResponse
		downstream     hnap.DownstreamChannelResponse
		connection     hnap.HomeConnectionResponse
		startup        hnap.MotoStatusStartupSequenceResponse
		homeAddress    hnap.HomeAddressResponse
		software       hnap.MotoStatusSoftwareResponse
		connectionInfo hnap.MotoStatusConnectionInfoResponse
	)

	parses := map[string]interface{}{
		hnap.GetMotoStatusDownstreamChannelInfo: &downstream,
		hnap.GetMotoStatusUpstreamChannelInfo:   &upstream,
		hnap.GetHomeAddress:                     &homeAddress,
		hnap.GetMotoStatusSoftware:              &software,
		hnap.GetMotoStatusConnectionInfo:        &connectionInfo,
		hnap.GetHomeConnection:                  &connection,
		hnap.GetMotoStatusStartupSequence:       &startup,
	}

	for name, binding := range parses {
		data, err := response.GetJSON(name)
		if err != nil {
			return nil, fmt.Errorf("cannot fetch data: %w", err)
		}
		err = json.Unmarshal(data, binding)
		if err != nil {
			return nil, fmt.Errorf("cannot parse data: %w", err)
		}
	}

	return &Collection{
		Upstream:   upstream.Channels,
		Downstream: downstream.Channels,

		Online: connection.Online == hnap.Connected,

		SoftwareVersion: software.SoftwareVersion,
		SpecVersion:     software.SpecVersion,
		HardwareVersion: software.HardwareVersion,
		SerialNumber:    software.SerialNumber,

		CustomerVersion: software.CustomerVersion,
		BootFile:        startup.ConfigurationFileName,

		EventLog: decodeEventLog(response),
	}, nil
}

func decodeEventLog(response hnap.GetMultipleHNAPsResponse) EventLog {
	log := logrus.WithField("action", hnap.GetMotoStatusLog)

	data, err := response.GetJSON(hnap.GetMotoStatusLog)
	if err != nil {
		log.Info("event log not present in HNAP response; continuing without it")
		return EventLog{}
	}

	var statusLog hnap.MotoStatusLogResponse
	if err := json.Unmarshal(data, &statusLog); err != nil {
		log.WithError(err).Warn("unable to decode event log; continuing without it")
		return EventLog{}
	}
	if !statusLog.Supported() {
		log.WithField("result", statusLog.Result).Info("event log unsupported or non-OK; continuing without it")
		return EventLog{}
	}

	entries := eventlog.Parse(statusLog.LogList)
	log.WithField("entries", len(entries)).Debug("parsed modem event log")
	return EventLog{
		Available: true,
		Entries:   entries,
	}
}
