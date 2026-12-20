package main

import (
	"net/url"
	"os"
	"os/signal"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"golang.org/x/net/context"

	"github.com/jahkeup/prometheus-moto-exporter/pkg/gather"
)

// TODO: read these in! Maybe use viper?
const (
	envEndpoint          = "MOTO_ENDPOINT"
	envUsername          = "MOTO_USERNAME"
	envPassword          = "MOTO_PASSWORD"
	envEventLogStateFile = "MOTO_EVENT_LOG_STATE_FILE"
)

func main() {
	if err := App().Execute(); err != nil {
		os.Exit(1)
	}
}

func App() *cobra.Command {

	var (
		logDebug          bool
		bindAddr          string
		endpoint          string
		username          string
		password          string
		interval          time.Duration
		eventLog          bool
		eventLogStateFile string
	)

	cmd := &cobra.Command{
		Use:   "prometheus-moto-exporter",
		Short: "Exporter for Motorola modems equipped with HNAP",
		// TODO: move to a build-time var
		Version: "0.1.0",
		// Don't print usage on run errors.
		SilenceUsage: true,
	}
	cmd.AddCommand(NewCheckCommand())

	cmd.Flags().StringVar(&bindAddr, "bind", "127.0.0.1:9731", "http server bind address")
	// NOTE: every tick performs a fresh HNAP login against the modem. Some
	// devices (eg: MB8600/MB8611) have been observed locking out logins after
	// too many attempts in a short window - keep this conservative (tens of
	// minutes) rather than the historical hardcoded 30s default.
	cmd.Flags().DurationVar(&interval, "interval", time.Second*30, "how often to login and collect metrics from the modem")

	cmd.PersistentFlags().StringVar(&endpoint, "endpoint", "https://192.168.100.1/HNAP1/", "modem HNAP endpoint")
	cmd.PersistentFlags().StringVar(&username, "username", "admin", "modem HNAP username")
	cmd.PersistentFlags().StringVar(&password, "password", "motorola", "modem HNAP password")

	cmd.PersistentFlags().BoolVar(&logDebug, "debug", false, "enable debug logging")
	cmd.PersistentFlags().BoolVar(&eventLog, "event-log", true, "export DOCSIS event-log metrics from GetMotoStatusLog")
	cmd.PersistentFlags().StringVar(&eventLogStateFile, "event-log-state-file", "", "optional JSON file used to persist event-log fingerprints and counters across restarts")

	var (
		endpointURL *url.URL
	)

	cmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		logrus.SetLevel(logrus.InfoLevel)
		if logDebug {
			logrus.SetLevel(logrus.DebugLevel)
		}

		if v := os.Getenv(envEndpoint); v != "" && !cmd.Flag("endpoint").Changed {
			endpoint = os.Getenv(envEndpoint)
		}
		if v := os.Getenv(envUsername); v != "" && !cmd.Flag("username").Changed {
			username = os.Getenv(envUsername)
		}
		if v := os.Getenv(envPassword); v != "" && !cmd.Flag("password").Changed {
			password = os.Getenv(envPassword)
		}
		if v := os.Getenv(envEventLogStateFile); v != "" && !cmd.Flag("event-log-state-file").Changed {
			eventLogStateFile = v
		}

		parsedEndpoint, err := url.Parse(endpoint)
		if err != nil {
			return err
		}
		endpointURL = parsedEndpoint

		return nil
	}

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		logrus.WithFields(logrus.Fields{
			"endpoint": endpointURL,
			"username": username,
		}).Debugf("configured for HNAP metrics")

		gatherer, err := gather.New(endpointURL, username, password)
		if err != nil {
			return err
		}

		server, err := NewServer(gatherer, ServerConfig{
			EventLog:          eventLog,
			EventLogStateFile: eventLogStateFile,
		})
		if err != nil {
			logrus.WithError(err).Error("unable to setup server")
			return err
		}

		ctx, cancel := context.WithCancel(context.Background())

		sigsent := make(chan os.Signal, 1)
		signal.Notify(sigsent, os.Interrupt)

		go func() {
			<-sigsent
			logrus.Info("SIGINT: shutting down server")
			cancel()
		}()

		err = server.Run(ctx, bindAddr, interval)
		if err != nil {
			logrus.WithError(err).Error("server error")
			return err
		}

		logrus.Info("done")

		return nil
	}

	return cmd
}
