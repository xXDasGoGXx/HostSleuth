package core

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/smtp"
	"strings"
	"sync"
	"time"
)

// Alerts are OPT-IN. Nothing leaves the host unless the operator sets at
// least one destination (email, ntfy or a webhook). Only the event summaries
// HostSleuth already records are sent: no environment, no file contents.

type AlertConfig struct {
	EmailTo          string
	EmailFrom        string
	SMTPAddr         string // host:port
	SMTPTLSName      string // name the server's certificate must carry, when SMTPAddr is an IP
	SMTPUser         string
	SMTPPassword     string
	NtfyURL          string
	NtfyToken        string
	WebhookURL       string
	IncludeListeners bool
	MaxPerHour       int
}

func (c AlertConfig) Enabled() bool {
	return (c.EmailTo != "" && c.SMTPAddr != "") || c.NtfyURL != "" || c.WebhookURL != ""
}

func (c AlertConfig) Validate() error {
	if c.EmailTo != "" && c.SMTPAddr == "" {
		return errors.New("--alert-email-to needs --alert-smtp host:port")
	}
	if c.SMTPAddr != "" {
		if _, _, err := net.SplitHostPort(c.SMTPAddr); err != nil {
			return fmt.Errorf("--alert-smtp must be host:port: %w", err)
		}
	}
	for _, u := range []string{c.NtfyURL, c.WebhookURL} {
		if u != "" && !strings.HasPrefix(u, "https://") && !strings.HasPrefix(u, "http://") {
			return fmt.Errorf("alert URL must start with http:// or https://: %q", u)
		}
	}
	return nil
}

func (c AlertConfig) Destinations() []string {
	var out []string
	if c.EmailTo != "" && c.SMTPAddr != "" {
		out = append(out, "email")
	}
	if c.NtfyURL != "" {
		out = append(out, "ntfy")
	}
	if c.WebhookURL != "" {
		out = append(out, "webhook")
	}
	return out
}

var alertBadWords = []string{"failed", "exited", "inactive", "unhealthy", "dead", "restarting", "paused"}

// SelectAlertEvents keeps what deserves a message: warnings (reboots,
// restarts, things that disappeared or went bad) and recoveries of a
// service or container from a bad state. Routine listener churn never;
// other listener changes only when asked for.
func SelectAlertEvents(events []Event, includeListeners bool) []Event {
	var out []Event
	for _, e := range events {
		if IsRoutineEvent(e) || (e.Category == "listener" && !includeListeners) {
			continue
		}
		if e.Severity == "warning" || e.Severity == "critical" {
			out = append(out, e)
			continue
		}
		if (e.Category == "container" || e.Category == "service") && strings.Contains(e.Summary, " changed: ") {
			parts := strings.SplitN(e.Summary, " -> ", 2)
			if len(parts) == 2 && hasAny(parts[0], alertBadWords) && !hasAny(parts[1], alertBadWords) {
				e.Severity = "recovered"
				out = append(out, e)
			}
		}
	}
	return out
}

func hasAny(s string, words []string) bool {
	for _, w := range words {
		if strings.Contains(s, w) {
			return true
		}
	}
	return false
}

type Alerter struct {
	Config AlertConfig
	Host   string

	mu         sync.Mutex
	sent       []time.Time
	recent     map[string]time.Time
	suppressed int
	now        func() time.Time
	deliver    func(ctx context.Context, subject, body string, events []Event) error
}

func NewAlerter(cfg AlertConfig, host string) *Alerter {
	if cfg.MaxPerHour <= 0 {
		cfg.MaxPerHour = 6
	}
	a := &Alerter{Config: cfg, Host: host, recent: map[string]time.Time{}, now: time.Now}
	a.deliver = a.send
	return a
}

// Notify sends one message for the alert-worthy events of one snapshot.
// The same summary is not repeated within 6 hours, and at most MaxPerHour
// messages go out per hour; what is held back is counted in the next one.
func (a *Alerter) Notify(ctx context.Context, events []Event) (bool, error) {
	picked := SelectAlertEvents(events, a.Config.IncludeListeners)
	a.mu.Lock()
	now := a.now()
	fresh := picked[:0:0]
	for _, e := range picked {
		key := e.Severity + "|" + e.Summary
		if t, ok := a.recent[key]; ok && now.Sub(t) < 6*time.Hour {
			continue
		}
		a.recent[key] = now
		fresh = append(fresh, e)
	}
	for k, t := range a.recent {
		if now.Sub(t) >= 6*time.Hour {
			delete(a.recent, k)
		}
	}
	if len(fresh) == 0 {
		a.mu.Unlock()
		return false, nil
	}
	kept := a.sent[:0]
	for _, t := range a.sent {
		if now.Sub(t) < time.Hour {
			kept = append(kept, t)
		}
	}
	a.sent = kept
	if len(a.sent) >= a.Config.MaxPerHour {
		a.suppressed += len(fresh)
		a.mu.Unlock()
		return false, nil
	}
	a.sent = append(a.sent, now)
	held := a.suppressed
	a.suppressed = 0
	a.mu.Unlock()

	subject, body := AlertMessage(a.Host, fresh, held)
	return true, a.deliver(ctx, subject, body, fresh)
}

func AlertMessage(host string, events []Event, held int) (string, string) {
	if host == "" {
		host = "this host"
	}
	first := events[0].Summary
	if len(first) > 120 {
		first = first[:117] + "..."
	}
	subject := fmt.Sprintf("HostSleuth on %s: %s", host, first)
	if len(events) > 1 {
		subject += fmt.Sprintf(" (+%d more)", len(events)-1)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "HostSleuth noticed on %s:\n\n", host)
	for i, e := range events {
		if i == 30 {
			fmt.Fprintf(&b, "... and %d more\n", len(events)-30)
			break
		}
		fmt.Fprintf(&b, "- [%s] %s (%s)\n", e.Severity, e.Summary, e.At.Local().Format("2006-01-02 15:04"))
	}
	if held > 0 {
		fmt.Fprintf(&b, "\n%d earlier change(s) were held back by the hourly limit; see Changes in HostSleuth.\n", held)
	}
	b.WriteString("\nTiming is context, not proof of cause. Open HostSleuth for the full story.\n")
	return subject, b.String()
}

func (a *Alerter) send(ctx context.Context, subject, body string, events []Event) error {
	var errs []string
	c := a.Config
	if c.EmailTo != "" && c.SMTPAddr != "" {
		if err := sendAlertEmail(c, subject, body); err != nil {
			errs = append(errs, "email: "+err.Error())
		}
	}
	client := &http.Client{Timeout: 15 * time.Second}
	if c.NtfyURL != "" {
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.NtfyURL, strings.NewReader(body))
		req.Header.Set("Title", subject)
		req.Header.Set("Tags", "rotating_light")
		req.Header.Set("Priority", "4")
		if c.NtfyToken != "" {
			req.Header.Set("Authorization", "Bearer "+c.NtfyToken)
		}
		if err := doAlertRequest(client, req); err != nil {
			errs = append(errs, "ntfy: "+err.Error())
		}
	}
	if c.WebhookURL != "" {
		short := subject + "\n" + body
		if len(short) > 1900 {
			short = short[:1900]
		}
		payload, _ := json.Marshal(map[string]any{"text": short, "content": short, "subject": subject, "host": a.Host, "events": events})
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.WebhookURL, bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		if err := doAlertRequest(client, req); err != nil {
			errs = append(errs, "webhook: "+err.Error())
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

func doAlertRequest(client *http.Client, req *http.Request) error {
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return nil
}

func sendAlertEmail(c AlertConfig, subject, body string) error {
	host, _, _ := net.SplitHostPort(c.SMTPAddr)
	from := c.EmailFrom
	if from == "" {
		from = c.EmailTo
	}
	conn, err := net.DialTimeout("tcp", c.SMTPAddr, 15*time.Second)
	if err != nil {
		return err
	}
	_ = conn.SetDeadline(time.Now().Add(45 * time.Second))
	cl, err := smtp.NewClient(conn, host)
	if err != nil {
		conn.Close()
		return err
	}
	defer cl.Close()
	if ok, _ := cl.Extension("STARTTLS"); ok {
		name := host
		if c.SMTPTLSName != "" {
			name = c.SMTPTLSName
		}
		if err := cl.StartTLS(&tls.Config{ServerName: name, MinVersion: tls.VersionTLS12}); err != nil {
			return fmt.Errorf("STARTTLS: %w", err)
		}
	}
	if c.SMTPUser != "" {
		if err := cl.Auth(smtp.PlainAuth("", c.SMTPUser, c.SMTPPassword, host)); err != nil {
			return fmt.Errorf("login: %w", err)
		}
	}
	if err := cl.Mail(from); err != nil {
		return err
	}
	for _, to := range strings.Split(c.EmailTo, ",") {
		if to = strings.TrimSpace(to); to != "" {
			if err := cl.Rcpt(to); err != nil {
				return err
			}
		}
	}
	w, err := cl.Data()
	if err != nil {
		return err
	}
	id := make([]byte, 12)
	_, _ = rand.Read(id)
	domain := "hostsleuth.local"
	if at := strings.LastIndex(from, "@"); at >= 0 {
		domain = from[at+1:]
	}
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMessage-ID: <%s@%s>\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s",
		from, c.EmailTo, strings.ReplaceAll(subject, "\n", " "), time.Now().Format(time.RFC1123Z), hex.EncodeToString(id), domain,
		strings.ReplaceAll(body, "\n", "\r\n"))
	if _, err := w.Write([]byte(msg)); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return cl.Quit()
}
