package core

import (
	"strings"
	"testing"
	"time"
)

func containerStoryFixture() (Snapshot, []Event) {
	now := time.Date(2026, 10, 15, 22, 0, 0, 0, time.UTC)
	snap := Snapshot{SchemaVersion: snapshotSchemaVersion, CapturedAt: now, Mode: dockerDeploymentMode, Containers: []ContainerInfo{
		{ID: "a1", Name: "media", Image: "example/media:latest", ImageVersion: "1.42.1", Status: "Up 2 hours", StartedAt: "2026-10-15T20:00:00Z", ImageID: "sha256:m"},
		{ID: "b2", Name: "vpn", Image: "example/vpn:5", Status: "Up 4 minutes (healthy)", RestartCount: 6, StartedAt: "2026-10-15T21:56:00Z", ImageID: "sha256:v"},
		{ID: "c3", Name: "backup", Image: "example/backup:1", Status: "Up 3 days (unhealthy)", HealthFailingStreak: 4, StartedAt: "2026-10-12T22:00:00Z", ImageID: "sha256:b"},
		{ID: "d4", Name: "quiet", Image: "example/quiet:2", Status: "Up 9 days", StartedAt: "2026-10-06T22:00:00Z", ImageID: "sha256:q"},
	}}
	at := func(d time.Duration) time.Time { return now.Add(-d) }
	ev := func(t time.Time, cat, sev, s string) Event {
		return Event{At: t, Category: cat, Severity: sev, Summary: s}
	}
	events := []Event{
		ev(at(8*24*time.Hour), "container", "warning", "container restarted: vpn (crashed, exit code 1)"), // outside 7 days
		ev(at(30*time.Hour), "container", "warning", "container restarted: vpn (killed for running out of memory)"),
		ev(at(30*time.Hour), "listener", "warning", "listener disappeared: tcp 192.0.2.10:8080"),
		ev(at(30*time.Hour-time.Minute), "listener", "info", "listener appeared: tcp 192.0.2.10:8080"),
		ev(at(5*time.Hour), "container", "warning", "container restarted: vpn (crashed, exit code 2)"),
		ev(at(4*time.Minute), "container", "warning", "container restarted: vpn (crashed, exit code 2)"),
		ev(at(4*time.Minute), "container", "info", "container changed: vpn: running (healthy) -> running (unhealthy)"),
		ev(at(3*time.Minute), "container", "info", "container changed: vpn: running (unhealthy) -> running (healthy)"),
		ev(at(3*time.Hour), "listener", "warning", "listener disappeared: tcp 192.0.2.10:9999"), // not near any vpn change
		ev(at(2*time.Hour), "container", "info", "container updated: media: example/media:latest, version 1.41.0 → 1.42.1"),
		ev(at(90*time.Minute), "container", "info", "container restarted: media (stopped by SIGTERM, exit code 143)"),
		ev(at(10*time.Hour), "container", "info", "container changed: backup: running (healthy) -> running (unhealthy)"),
	}
	return snap, events
}

func TestContainerEventNameParsesEveryShape(t *testing.T) {
	cases := map[string][2]string{
		"container restarted: vpn (crashed, exit code 2)":                  {"vpn", "restart"},
		"container updated: media: example/media:latest, now version 2":    {"media", "update"},
		"container recreated: media (same image)":                          {"media", "recreate"},
		"container changed: vpn: running (healthy) -> running (unhealthy)": {"vpn", "state"},
		"container appeared: new-app (running)":                            {"new-app", "appeared"},
		"container disappeared: old-app (was running)":                     {"old-app", "disappeared"},
	}
	for summary, want := range cases {
		name, kind := containerEventName(Event{Category: "container", Summary: summary})
		if name != want[0] || kind != want[1] {
			t.Errorf("%q -> %q/%q, want %q/%q", summary, name, kind, want[0], want[1])
		}
	}
	if name, _ := containerEventName(Event{Category: "listener", Summary: "container restarted: x (y)"}); name != "" {
		t.Error("non-container category parsed")
	}
}

func TestContainerListPutsTroubleFirst(t *testing.T) {
	snap, events := containerStoryFixture()
	list := BuildContainerList(snap, events)
	var order []string
	for _, c := range list.Containers {
		order = append(order, c.Name+":"+c.Attention)
	}
	if got := strings.Join(order, " "); got != "backup:unhealthy vpn:crash-looping media: quiet:" {
		t.Fatalf("order = %s", got)
	}
	vpn := list.Containers[1]
	if vpn.Restarts7d != 3 || vpn.Restarts24h != 2 || vpn.Crashes7d != 3 || vpn.OOMKills7d != 1 || vpn.Unhealthy7d != 1 || vpn.RestartCount != 6 {
		t.Fatalf("vpn summary: %+v", vpn)
	}
	media := list.Containers[2]
	if media.Restarts7d != 1 || media.Crashes7d != 0 || !strings.Contains(media.LastUpdate, "1.41.0 → 1.42.1") || media.ImageVersion != "1.42.1" {
		t.Fatalf("media summary: %+v", media)
	}
}

func TestContainerStoryConclusionsAndNearbyContext(t *testing.T) {
	snap, events := containerStoryFixture()

	vpn := BuildContainerStory(snap, events, "vpn")
	if !vpn.Found || vpn.Status != "warning" {
		t.Fatalf("vpn story: %+v", vpn)
	}
	if want := "vpn is running now. It restarted 3 times in 7 days (3 crashes, 1 out-of-memory kill). Docker reported it unhealthy once."; vpn.Conclusion != want {
		t.Fatalf("vpn conclusion:\n%q\nwant\n%q", vpn.Conclusion, want)
	}
	if len(vpn.Timeline) != 5 {
		t.Fatalf("vpn timeline (7-day window): %d %+v", len(vpn.Timeline), vpn.Timeline)
	}
	if len(vpn.Nearby) != 2 || !strings.Contains(vpn.Nearby[0].Summary, ":8080") {
		t.Fatalf("nearby listener context: %+v", vpn.Nearby)
	}

	backup := BuildContainerStory(snap, events, "backup")
	if backup.Status != "fail" || backup.Conclusion != "backup is running but Docker reports it unhealthy, failing 4 health checks in a row." {
		t.Fatalf("backup: %s %q", backup.Status, backup.Conclusion)
	}

	media := BuildContainerStory(snap, events, "media")
	if media.Status != "pass" || media.Conclusion != "media is running and healthy. It restarted once in 7 days. None were crashes. Its image was updated in the last 7 days (example/media:latest, version 1.41.0 \u2192 1.42.1)." {
		t.Fatalf("media: %s %q", media.Status, media.Conclusion)
	}

	quiet := BuildContainerStory(snap, events, "quiet")
	if quiet.Status != "pass" || !strings.Contains(quiet.Conclusion, "no restarts, crashes or health problems") {
		t.Fatalf("quiet: %+v", quiet)
	}

	gone := BuildContainerStory(snap, events, "nope")
	if gone.Found || gone.Status != "unknown" {
		t.Fatalf("missing container: %+v", gone)
	}
}

func TestContainerStoryMatchesPublishedPortsOnly(t *testing.T) {
	now := time.Date(2026, 10, 15, 22, 0, 0, 0, time.UTC)
	snap := Snapshot{SchemaVersion: snapshotSchemaVersion, CapturedAt: now, Containers: []ContainerInfo{
		{ID: "a1", Name: "media", Image: "example/media:latest", Status: "Up 5 hours (healthy)", Ports: "0.0.0.0:8096->8096/tcp, [::]:8096->8096/tcp", StartedAt: "x"},
	}}
	u := now.Add(-5 * time.Hour)
	boot := now.Add(-3 * 24 * time.Hour)
	events := []Event{
		{At: boot, Category: "container", Severity: "info", Summary: "container changed: media: running (health: starting) -> running (healthy)"},
		{At: boot, Category: "listener", Severity: "info", Summary: "listener appeared: tcp 0.0.0.0:443"},
		{At: boot, Category: "listener", Severity: "info", Summary: "listener appeared: tcp 0.0.0.0:8096"},
		{At: u, Category: "container", Severity: "info", Summary: "container updated: media: example/media:latest, version 1 → 2"},
		{At: u, Category: "listener", Severity: "warning", Summary: "listener disappeared: tcp 0.0.0.0:8096"},
		{At: u, Category: "listener", Severity: "warning", Summary: "listener disappeared: tcp 0.0.0.0:8123"},
		{At: u.Add(time.Minute), Category: "listener", Severity: "info", Summary: "listener appeared: tcp 0.0.0.0:8096"},
	}
	story := BuildContainerStory(snap, events, "media")
	if len(story.Nearby) != 2 {
		t.Fatalf("want only the update's own published-port changes, got %+v", story.Nearby)
	}
	for _, e := range story.Nearby {
		if !strings.HasSuffix(e.Summary, ":8096") || e.At.Before(u) {
			t.Fatalf("unexpected nearby event: %+v", e)
		}
	}
	if !strings.Contains(strings.Join(story.Notes, " "), "ports this container publishes") {
		t.Fatalf("notes: %v", story.Notes)
	}
}

// The real week that prompted 1.6.1: two host reboots, one docker restart
// that ended in SIGKILL (recorded by 1.6.0 as a crash), and one five-minute
// unhealthy spell while a backup upload was in progress.
func backblazeWeekFixture() (Snapshot, []Event) {
	now := time.Date(2026, 12, 6, 15, 33, 0, 0, time.UTC)
	snap := Snapshot{SchemaVersion: snapshotSchemaVersion, CapturedAt: now, Mode: dockerDeploymentMode, Containers: []ContainerInfo{
		{ID: "s1", Name: "snapshotter", Image: "debian", Status: "Up 44 hours (healthy)", StartedAt: "2026-12-04T19:37:12Z", ImageID: "sha256:d"},
		{ID: "u1", Name: "uploader", Image: "debian", Status: "Up 44 hours (healthy)", StartedAt: "2026-12-04T19:37:12Z", ImageID: "sha256:d"},
	}}
	at := func(s string) time.Time {
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			panic(err)
		}
		return t
	}
	ev := func(t, cat, sev, s string) Event { return Event{At: at(t), Category: cat, Severity: sev, Summary: s} }
	return snap, []Event{
		ev("2026-12-01T00:59:49Z", "system", "warning", "host reboot detected: current boot started 2026-12-01T00:57:30Z"),
		ev("2026-12-01T00:59:49Z", "container", "warning", "container restarted: snapshotter (how the previous run ended was not reported)"),
		ev("2026-12-01T00:59:49Z", "container", "warning", "container restarted: uploader (how the previous run ended was not reported)"),
		ev("2026-12-02T01:01:50Z", "container", "warning", "container changed: uploader: running (healthy) -> running (unhealthy)"),
		ev("2026-12-02T01:06:50Z", "container", "info", "container changed: uploader: running (unhealthy) -> running (healthy)"),
		ev("2026-12-04T02:32:50Z", "container", "info", "container recreated: snapshotter (same image)"),
		ev("2026-12-04T17:53:17Z", "container", "warning", "container restarted: snapshotter (killed with SIGKILL, exit code 137)"),
		ev("2026-12-04T19:37:13Z", "system", "warning", "host reboot detected: current boot started 2026-12-04T19:35:40Z"),
		ev("2026-12-04T19:37:13Z", "container", "warning", "container restarted: snapshotter (how the previous run ended was not reported)"),
		ev("2026-12-04T19:37:13Z", "container", "warning", "container restarted: uploader (how the previous run ended was not reported)"),
	}
}

func TestOldRecoveredProblemsDoNotKeepTheBadge(t *testing.T) {
	snap, events := backblazeWeekFixture()
	list := BuildContainerList(snap, events)
	byName := map[string]ContainerSummary{}
	for _, c := range list.Containers {
		byName[c.Name] = c
	}
	snapshotter, uploader := byName["snapshotter"], byName["uploader"]
	if snapshotter.Attention != "" || uploader.Attention != "" {
		t.Fatalf("badges for recovered, days-old problems: snapshotter %q uploader %q", snapshotter.Attention, uploader.Attention)
	}
	if snapshotter.Restarts7d != 3 || snapshotter.RebootRestarts7d != 2 || snapshotter.Crashes7d != 1 || snapshotter.Crashes24h != 0 {
		t.Fatalf("snapshotter counts: %+v", snapshotter)
	}
	if snapshotter.LastProblem != "restarted after it was killed with SIGKILL (exit code 137)" || snapshotter.LastProblemAt == nil {
		t.Fatalf("snapshotter last problem: %q", snapshotter.LastProblem)
	}
	if uploader.Restarts7d != 2 || uploader.RebootRestarts7d != 2 || uploader.Unhealthy7d != 1 || uploader.Unhealthy24h != 0 {
		t.Fatalf("uploader counts: %+v", uploader)
	}
	if uploader.LastProblem != "unhealthy for 5 minutes, then recovered" || !uploader.LastProblemAt.Equal(time.Date(2026, 12, 2, 1, 1, 50, 0, time.UTC)) {
		t.Fatalf("uploader last problem: %q at %v", uploader.LastProblem, uploader.LastProblemAt)
	}

	story := BuildContainerStory(snap, events, "uploader")
	want := "uploader is running and healthy now. It restarted twice in 7 days. All of them were the host rebooting. Docker reported it unhealthy once. The last problem was 5 days ago (unhealthy for 5 minutes, then recovered); nothing since."
	if story.Status != "pass" || story.Conclusion != want {
		t.Fatalf("uploader story: %s\n%q\nwant\n%q", story.Status, story.Conclusion, want)
	}
	story = BuildContainerStory(snap, events, "snapshotter")
	if story.Status != "pass" || !strings.Contains(story.Conclusion, "(1 crash). 2 were the host rebooting.") || strings.Contains(story.Conclusion, "None were crashes") {
		t.Fatalf("snapshotter story: %q", story.Conclusion)
	}
}

func TestRecentOrRepeatedProblemsKeepTheBadge(t *testing.T) {
	snap, events := backblazeWeekFixture()
	now := snap.CapturedAt
	// The same unhealthy spell, but within the last day.
	recent := append(append([]Event{}, events...),
		Event{At: now.Add(-3 * time.Hour), Category: "container", Severity: "warning", Summary: "container changed: snapshotter: running (healthy) -> running (unhealthy)"},
		Event{At: now.Add(-3*time.Hour + 5*time.Minute), Category: "container", Severity: "info", Summary: "container changed: snapshotter: running (unhealthy) -> running (healthy)"},
	)
	// A second unhealthy spell days later: a pattern.
	repeated := append(append([]Event{}, events...),
		Event{At: now.Add(-50 * time.Hour), Category: "container", Severity: "warning", Summary: "container changed: uploader: running (healthy) -> running (unhealthy)"},
		Event{At: now.Add(-50*time.Hour + 5*time.Minute), Category: "container", Severity: "info", Summary: "container changed: uploader: running (unhealthy) -> running (healthy)"},
	)
	for name, tc := range map[string]struct {
		events []Event
		who    string
	}{"recent": {recent, "snapshotter"}, "repeated": {repeated, "uploader"}} {
		for _, c := range BuildContainerList(snap, tc.events).Containers {
			if c.Name == tc.who && c.Attention != "unstable" {
				t.Errorf("%s: %s attention %q, want unstable (%+v)", name, c.Name, c.Attention, c)
			}
		}
	}
	// Unhealthy right now always wins, and its story says it still is.
	sick := snap
	sick.Containers = append([]ContainerInfo{}, snap.Containers...)
	sick.Containers[1].Status = "Up 44 hours (unhealthy)"
	sickEvents := append(append([]Event{}, events...), Event{At: now.Add(-10 * time.Minute), Category: "container", Severity: "warning", Summary: "container changed: uploader: running (healthy) -> running (unhealthy)"})
	for _, c := range BuildContainerList(sick, sickEvents).Containers {
		if c.Name == "uploader" && (c.Attention != "unhealthy" || c.LastProblem != "unhealthy, and still is") {
			t.Fatalf("unhealthy now: %+v", c)
		}
	}
}

func TestReplayDoesNotDrawRequestedStopsAsCrashes(t *testing.T) {
	now := time.Date(2026, 12, 6, 15, 0, 0, 0, time.UTC)
	snap := Snapshot{SchemaVersion: snapshotSchemaVersion, CapturedAt: now, Mode: dockerDeploymentMode, Containers: []ContainerInfo{{ID: "s1", Name: "snapshotter", Image: "debian", Status: "Up 2 hours"}}}
	events := []Event{
		{At: now.Add(-time.Hour), Category: "container", Severity: "info", Summary: "container restarted: snapshotter (stopped through Docker, ended by SIGKILL after the stop timeout, exit code 137)"},
		{At: now.Add(-30 * time.Minute), Category: "container", Severity: "warning", Summary: "container restarted: snapshotter (killed with SIGKILL, exit code 137)"},
	}
	r := BuildReplay(snap, events)
	var kinds []string
	for _, e := range r.Events {
		if e.Container == "snapshotter" {
			kinds = append(kinds, e.Kind)
		}
	}
	if strings.Join(kinds, ",") != "clean,crash" {
		t.Fatalf("replay kinds: %v", kinds)
	}
}
