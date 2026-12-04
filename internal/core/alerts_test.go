package core

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func alertEvents() []Event {
	at := time.Date(2026, 12, 3, 20, 0, 0, 0, time.UTC)
	return []Event{
		{At: at, Category: "container", Severity: "warning", Summary: "container changed: web: Up 2 hours (healthy) -> Up 2 hours (unhealthy)"},
		{At: at, Category: "container", Severity: "info", Summary: "container changed: db: Up 1 hour (unhealthy) -> Up 1 hour (healthy)"},
		{At: at, Category: "container", Severity: "info", Summary: "container appeared: new (Up 1 second)"},
		{At: at, Category: "listener", Severity: "warning", Summary: "listener disappeared: tcp 0.0.0.0:8080"},
		{At: at, Category: "system", Severity: "warning", Summary: "host reboot detected: kernel boot identity changed"},
		{At: at, Category: "package", Severity: "info", Summary: "package upgraded: curl"},
	}
}

func TestSelectAlertEvents(t *testing.T) {
	got := SelectAlertEvents(alertEvents(), false)
	if len(got) != 3 {
		t.Fatalf("want unhealthy + recovered + reboot, got %+v", got)
	}
	if got[1].Severity != "recovered" || !strings.Contains(got[1].Summary, "db") {
		t.Fatalf("recovery not tagged: %+v", got[1])
	}
	if n := len(SelectAlertEvents(alertEvents(), true)); n != 4 {
		t.Fatalf("with listeners want 4, got %d", n)
	}
}

func TestAlerterDedupeAndRateLimit(t *testing.T) {
	a := NewAlerter(AlertConfig{WebhookURL: "http://x", MaxPerHour: 2}, "nas")
	now := time.Date(2026, 12, 3, 20, 0, 0, 0, time.UTC)
	a.now = func() time.Time { return now }
	var bodies []string
	a.deliver = func(_ context.Context, subject, body string, _ []Event) error {
		bodies = append(bodies, subject+"\n"+body)
		return nil
	}
	ev := func(s string) []Event {
		return []Event{{At: now, Category: "container", Severity: "warning", Summary: s}}
	}
	if sent, _ := a.Notify(context.Background(), ev("container disappeared: a (was Up)")); !sent {
		t.Fatal("first must send")
	}
	if sent, _ := a.Notify(context.Background(), ev("container disappeared: a (was Up)")); sent {
		t.Fatal("same summary within 6h must not repeat")
	}
	_, _ = a.Notify(context.Background(), ev("container disappeared: b (was Up)"))
	if sent, _ := a.Notify(context.Background(), ev("container disappeared: c (was Up)")); sent {
		t.Fatal("third message in the hour must be held")
	}
	now = now.Add(61 * time.Minute)
	if sent, _ := a.Notify(context.Background(), ev("container disappeared: d (was Up)")); !sent {
		t.Fatal("after an hour it must send again")
	}
	if !strings.Contains(bodies[len(bodies)-1], "1 earlier change(s) were held back") {
		t.Fatalf("held count missing: %s", bodies[len(bodies)-1])
	}
	if sent, _ := a.Notify(context.Background(), []Event{{Category: "package", Severity: "info", Summary: "x"}}); sent {
		t.Fatal("info events must not alert")
	}
}

func TestAlertNtfyAndWebhook(t *testing.T) {
	var ntfyTitle, ntfyAuth, ntfyBody string
	var hook map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if r.URL.Path == "/topic" {
			ntfyTitle, ntfyAuth, ntfyBody = r.Header.Get("Title"), r.Header.Get("Authorization"), string(b)
		} else {
			_ = json.Unmarshal(b, &hook)
		}
	}))
	defer srv.Close()
	a := NewAlerter(AlertConfig{NtfyURL: srv.URL + "/topic", NtfyToken: "tk", WebhookURL: srv.URL + "/hook"}, "nas")
	if sent, err := a.Notify(context.Background(), alertEvents()); !sent || err != nil {
		t.Fatalf("sent=%v err=%v", sent, err)
	}
	if !strings.HasPrefix(ntfyTitle, "HostSleuth on nas: container changed: web") || ntfyAuth != "Bearer tk" || !strings.Contains(ntfyBody, "[recovered]") {
		t.Fatalf("ntfy: %q %q %q", ntfyTitle, ntfyAuth, ntfyBody)
	}
	if hook["host"] != "nas" || !strings.Contains(hook["text"].(string), "reboot") || hook["content"] == nil {
		t.Fatalf("webhook: %+v", hook)
	}
}

func TestAlertEmailPlainSMTP(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	got := make(chan string, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		r := bufio.NewReader(c)
		say := func(s string) { _, _ = c.Write([]byte(s + "\r\n")) }
		say("220 test")
		var data strings.Builder
		inData := false
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			if inData {
				if line == ".\r\n" {
					inData = false
					say("250 ok")
					continue
				}
				data.WriteString(line)
				continue
			}
			switch cmd := strings.ToUpper(strings.TrimSpace(line)); {
			case strings.HasPrefix(cmd, "EHLO"), strings.HasPrefix(cmd, "HELO"):
				say("250 test")
			case cmd == "DATA":
				inData = true
				say("354 go")
			case cmd == "QUIT":
				say("221 bye")
				got <- data.String()
				return
			default:
				say("250 ok")
			}
		}
	}()
	cfg := AlertConfig{SMTPAddr: ln.Addr().String(), EmailTo: "me@example.org", EmailFrom: "hs@example.org"}
	if err := sendAlertEmail(cfg, "HostSleuth on nas: test", "line one\nline two\n"); err != nil {
		t.Fatal(err)
	}
	msg := <-got
	for _, want := range []string{"Subject: HostSleuth on nas: test", "Date: ", "Message-ID: <", "@example.org>", "line two"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("message lacks %q:\n%s", want, msg)
		}
	}
}

func TestAlertConfigValidate(t *testing.T) {
	if (AlertConfig{}).Enabled() {
		t.Fatal("no destination must mean disabled")
	}
	if err := (AlertConfig{EmailTo: "a@b"}).Validate(); err == nil {
		t.Fatal("email without SMTP must be refused")
	}
	if err := (AlertConfig{NtfyURL: "ftp://x"}).Validate(); err == nil {
		t.Fatal("non-http URL must be refused")
	}
	if d := (AlertConfig{SMTPAddr: "m:25", EmailTo: "a@b", NtfyURL: "https://n/t"}).Destinations(); len(d) != 2 {
		t.Fatalf("destinations %v", d)
	}
}
