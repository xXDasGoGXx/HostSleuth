package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/xXDasGoGXx/HostSleuth/internal/core"
)

// alertFlags registers the opt-in alert destinations on a flag set. Secrets
// come from the environment only (never flags, which show in `ps`).
func alertFlags(fs *flag.FlagSet) func() core.AlertConfig {
	emailTo := fs.String("alert-email-to", "", "opt-in: email alerts to this address (comma-separated for several)")
	emailFrom := fs.String("alert-email-from", "", "sender address for email alerts (default: the --alert-email-to address)")
	smtpAddr := fs.String("alert-smtp", "", "SMTP server host:port for email alerts (STARTTLS used when offered; login from HOSTSLEUTH_SMTP_USER / HOSTSLEUTH_SMTP_PASSWORD)")
	tlsName := fs.String("alert-smtp-tls-name", "", "certificate name to verify when --alert-smtp is an IP address (e.g. mail.example.org)")
	ntfy := fs.String("alert-ntfy", "", "opt-in: ntfy topic URL, e.g. https://ntfy.sh/my-topic (token from HOSTSLEUTH_NTFY_TOKEN)")
	webhook := fs.String("alert-webhook", "", "opt-in: POST a JSON alert to this URL (works with Discord and Slack incoming webhooks)")
	listeners := fs.Bool("alert-listeners", false, "also alert when a listening port disappears (off by default: reboots move many)")
	perHour := fs.Int("alert-max-per-hour", 6, "at most this many alert messages per hour")
	return func() core.AlertConfig {
		return core.AlertConfig{
			EmailTo: *emailTo, EmailFrom: *emailFrom, SMTPAddr: *smtpAddr, SMTPTLSName: *tlsName,
			SMTPUser: os.Getenv("HOSTSLEUTH_SMTP_USER"), SMTPPassword: os.Getenv("HOSTSLEUTH_SMTP_PASSWORD"),
			NtfyURL: *ntfy, NtfyToken: os.Getenv("HOSTSLEUTH_NTFY_TOKEN"), WebhookURL: *webhook,
			IncludeListeners: *listeners, MaxPerHour: *perHour,
		}
	}
}

// runAlertTest sends one test message to every configured destination.
func runAlertTest(args []string) {
	fs := flag.NewFlagSet("alert-test", flag.ExitOnError)
	cfgFn := alertFlags(fs)
	_ = fs.Parse(args)
	cfg := cfgFn()
	if err := cfg.Validate(); err != nil {
		log.Fatal(err)
	}
	if !cfg.Enabled() {
		log.Fatal("no alert destination given (--alert-email-to + --alert-smtp, --alert-ntfy or --alert-webhook)")
	}
	host, _ := os.Hostname()
	a := core.NewAlerter(cfg, host)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	ev := []core.Event{{At: time.Now(), Category: "system", Severity: "warning", Summary: "test alert from hostsleuth alert-test (nothing is wrong)"}}
	if _, err := a.Notify(ctx, ev); err != nil {
		log.Fatal("ALERT_TEST=FAILED ", err)
	}
	fmt.Println("ALERT_TEST=SENT", cfg.Destinations())
}
