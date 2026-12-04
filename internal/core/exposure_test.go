package core

import (
	"strings"
	"testing"
)

func exposureFixture() Snapshot {
	return Snapshot{
		Host: HostInfo{Hostname: "nas"},
		Listeners: []Listener{
			{Protocol: "tcp", Address: "0.0.0.0:22", Process: `users:(("sshd",pid=812,fd=3))`},
			{Protocol: "tcp", Address: "[::]:22", Process: "sshd"},
			{Protocol: "tcp", Address: "0.0.0.0:443", Process: `users:(("docker-proxy",pid=1,fd=4))`},
			{Protocol: "tcp", Address: "[::]:443"}, // Docker mode: process not visible
			{Protocol: "tcp", Address: "0.0.0.0:6379", Process: "redis-server"},
			{Protocol: "tcp", Address: "192.168.2.181:8096", Process: "java"},
			{Protocol: "tcp", Address: "127.0.0.1:4822", Process: "guacd"},
			{Protocol: "tcp", Address: "203.0.113.7:25", Process: "master"},
			{Protocol: "udp", Address: "[fe80::1]%eth0:546", Process: "dhclient"}, // routine link-local
			{Protocol: "tcp", Address: "0.0.0.0:9999", Process: "docker-proxy"},   // no matching container
		},
		Containers: []ContainerInfo{
			{Name: "npm", Image: "jc21/nginx-proxy-manager:latest", ComposeProject: "proxy",
				Ports: "0.0.0.0:443->443/tcp, [::]:443->443/tcp, 127.0.0.1:8181->81/tcp"},
			{Name: "tunnel", Image: "cloudflare/cloudflared:2026.10.4"},
			{Name: "web", Image: "nginx:alpine", Ports: "80/tcp"},
		},
	}
}

func TestExposureClassifiesReachAndDedupes(t *testing.T) {
	s := BuildExposureStory(exposureFixture())
	find := func(owner string, port int) *ExposureItem {
		for i := range s.Items {
			if s.Items[i].Owner == owner && s.Items[i].Port == port {
				return &s.Items[i]
			}
		}
		return nil
	}
	if it := find("npm", 443); it == nil || it.Reach != ReachAll || it.Via != "docker" || it.Role != "reverse proxy" || it.Project != "proxy" {
		t.Fatalf("npm 443 wrong: %+v", it)
	}
	if it := find("npm", 8181); it == nil || it.Reach != ReachLocal || it.Address != "127.0.0.1" {
		t.Fatalf("npm 8181 wrong: %+v", it)
	}
	if find("Docker (published port)", 443) != nil {
		t.Fatal("docker-proxy listener for a known container port must not be listed twice")
	}
	if it := find("Docker (published port)", 9999); it == nil {
		t.Fatal("unmatched docker-proxy port must still be listed")
	}
	n22 := 0
	for _, it := range s.Items {
		if it.Port == 22 {
			n22++
		}
	}
	if n22 != 1 {
		t.Fatalf("sshd on 0.0.0.0 and [::] must be one row, got %d", n22)
	}
	if it := find("java", 8096); it == nil || it.Reach != ReachLAN || it.Address != "192.168.2.181" {
		t.Fatalf("LAN bind wrong: %+v", it)
	}
	if it := find("guacd", 4822); it == nil || it.Reach != ReachLocal {
		t.Fatalf("loopback wrong: %+v", it)
	}
	if it := find("master", 25); it == nil || it.Reach != ReachPublic || it.Attention == "" {
		t.Fatalf("public bind must be flagged: %+v", it)
	}
	for _, it := range s.Items {
		if it.Port == 546 {
			t.Fatal("routine link-local listener must be skipped")
		}
		if it.Owner == "web" {
			t.Fatal("an unpublished container port must not be listed")
		}
	}
}

func TestExposureFlagsSensitiveAndOrders(t *testing.T) {
	s := BuildExposureStory(exposureFixture())
	if s.Status != "warning" {
		t.Fatalf("status = %q", s.Status)
	}
	if s.Items[0].Attention == "" {
		t.Fatalf("flagged items must come first: %+v", s.Items[0])
	}
	var redis *ExposureItem
	for i := range s.Items {
		if s.Items[i].Port == 6379 {
			redis = &s.Items[i]
		}
	}
	if redis == nil || !strings.Contains(redis.Attention, "Redis") {
		t.Fatalf("redis on every address must be flagged: %+v", redis)
	}
	for _, it := range s.Items {
		if it.Reach == ReachLocal && it.Attention != "" {
			t.Fatalf("loopback must never be flagged: %+v", it)
		}
	}
}

func TestExposureTunnelsAndConclusion(t *testing.T) {
	s := BuildExposureStory(exposureFixture())
	if len(s.Tunnels) != 1 || s.Tunnels[0].Kind != "Cloudflare Tunnel" || s.Tunnels[0].Name != "tunnel" {
		t.Fatalf("tunnels = %+v", s.Tunnels)
	}
	for _, want := range []string{"on a public address", "on every address", "on one LAN address", "on this host only", "Cloudflare Tunnel", "worth a look"} {
		if !strings.Contains(s.Conclusion, want) {
			t.Fatalf("conclusion %q lacks %q", s.Conclusion, want)
		}
	}
	if len(s.Notes) == 0 {
		t.Fatal("limits must be stated")
	}
}

func TestExposureEmptySnapshot(t *testing.T) {
	s := BuildExposureStory(Snapshot{})
	if s.Status != "unknown" || len(s.Items) != 0 {
		t.Fatalf("empty snapshot: %+v", s)
	}
}

func TestExposureCGNATIsLAN(t *testing.T) {
	if r := exposureReach("100.99.240.106"); r != ReachLAN {
		t.Fatalf("Tailscale/CGNAT address should be LAN, got %s", r)
	}
	if r := exposureReach("::1"); r != ReachLocal {
		t.Fatalf("::1 = %s", r)
	}
}

func TestExposureProcessName(t *testing.T) {
	if got := exposureProcessName(`users:(("nginx",pid=1,fd=6),("nginx",pid=2,fd=6))`); got != "nginx" {
		t.Fatalf("got %q", got)
	}
	s := BuildExposureStory(exposureFixture())
	for _, it := range s.Items {
		if it.Port == 443 && it.Owner != "npm" {
			t.Fatalf("443 seen without process must fold into the container row: %+v", it)
		}
	}
}
