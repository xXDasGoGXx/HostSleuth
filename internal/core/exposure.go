package core

import (
	"fmt"
	"net/netip"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Exposure Story answers "what on this host can other machines reach?" from
// the current snapshot alone: every listening socket and Docker-published
// port, grouped by how far it reaches (a public address, every address,
// one LAN address, this host only), with reverse proxies and outbound tunnel
// connectors called out. Read-only; nothing is probed from outside.

const (
	ReachPublic = "public" // bound to one specific public address
	ReachAll    = "all"    // bound to every address of the host
	ReachLAN    = "lan"    // bound to one private/LAN address
	ReachLocal  = "local"  // loopback only
)

var exposurePortRe = regexp.MustCompile(`^\s*(\[[0-9a-fA-F:.]+\]|[0-9.]+|[0-9a-fA-F:]*::[0-9a-fA-F:]*):(\d+)->\d+/(tcp|udp)`)

type ExposureItem struct {
	Protocol  string `json:"protocol"`
	Port      int    `json:"port"`
	Reach     string `json:"reach"`
	Address   string `json:"address,omitempty"`
	Owner     string `json:"owner"`
	Via       string `json:"via"` // "docker" or "process"
	Project   string `json:"project,omitempty"`
	Service   string `json:"service,omitempty"`
	Role      string `json:"role,omitempty"`
	Attention string `json:"attention,omitempty"`
}

type ExposureTunnel struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
	Via  string `json:"via"`
}

type ExposureStory struct {
	GeneratedAt time.Time        `json:"generated_at"`
	CapturedAt  time.Time        `json:"captured_at"`
	Host        string           `json:"host,omitempty"`
	Status      string           `json:"status"`
	Conclusion  string           `json:"conclusion"`
	Counts      map[string]int   `json:"counts"`
	Items       []ExposureItem   `json:"items"`
	Tunnels     []ExposureTunnel `json:"tunnels,omitempty"`
	Notes       []string         `json:"notes"`
}

var exposureServiceNames = map[int]string{
	21: "FTP", 22: "SSH", 23: "Telnet", 25: "SMTP", 53: "DNS", 80: "HTTP", 110: "POP3", 111: "RPC portmapper",
	139: "NetBIOS", 143: "IMAP", 389: "LDAP", 443: "HTTPS", 445: "SMB", 465: "SMTPS", 587: "Mail submission",
	631: "Printing (CUPS)", 873: "rsync", 993: "IMAPS", 995: "POP3S", 1883: "MQTT", 2049: "NFS", 2375: "Docker API",
	2376: "Docker API (TLS)", 3000: "web app", 3306: "MySQL/MariaDB", 3389: "Remote Desktop", 5432: "PostgreSQL",
	5353: "mDNS", 5900: "VNC", 6379: "Redis", 8006: "Proxmox", 8080: "web app", 8443: "HTTPS (alt)", 9000: "web app",
	9090: "Cockpit/Prometheus", 9200: "Elasticsearch", 11211: "memcached", 27017: "MongoDB", 51820: "WireGuard",
}

// Ports that should rarely answer beyond the host itself.
var exposureSensitivePorts = map[int]string{
	23: "Telnet sends passwords in clear text", 2375: "the Docker API without TLS gives full control of the host",
	3306: "a database", 5432: "a database", 6379: "Redis has no password by default", 9200: "a search database",
	11211: "memcached has no authentication", 27017: "a database", 5900: "remote screen access",
	3389: "remote desktop", 111: "RPC portmapper", 2049: "NFS file shares", 445: "SMB file shares", 139: "SMB file shares",
}

var exposureProxyHints = []string{"nginx-proxy-manager", "traefik", "caddy", "haproxy", "linuxserver/swag", "zoraxy", "npmplus"}
var exposureTunnelHints = map[string]string{
	"cloudflared": "Cloudflare Tunnel", "tailscale": "Tailscale", "ngrok": "ngrok", "frpc": "frp", "zrok": "zrok",
	"fosrl/newt": "Pangolin (newt)", "netbird": "NetBird", "zerotier": "ZeroTier", "headscale": "Headscale",
}

func BuildExposureStory(snap Snapshot) ExposureStory {
	story := ExposureStory{
		GeneratedAt: time.Now().UTC(),
		CapturedAt:  snap.CapturedAt,
		Host:        snap.Host.Hostname,
		Counts:      map[string]int{ReachPublic: 0, ReachAll: 0, ReachLAN: 0, ReachLocal: 0},
		Items:       []ExposureItem{},
	}
	seen := map[string]bool{}
	dockerPorts := map[string]bool{}
	add := func(it ExposureItem) {
		key := fmt.Sprintf("%s/%d/%s/%s", it.Protocol, it.Port, it.Reach, it.Owner)
		if seen[key] {
			return
		}
		seen[key] = true
		story.Items = append(story.Items, it)
	}

	for _, c := range snap.Containers {
		image := strings.ToLower(c.Image)
		for hint, kind := range exposureTunnelHints {
			if strings.Contains(image, hint) {
				story.Tunnels = append(story.Tunnels, ExposureTunnel{Name: c.Name, Kind: kind, Via: "docker"})
				break
			}
		}
		role := exposureRole(image, "")
		for _, part := range strings.Split(c.Ports, ",") {
			m := exposurePortRe.FindStringSubmatch(part)
			if m == nil {
				continue
			}
			port, err := strconv.Atoi(m[2])
			if err != nil {
				continue
			}
			bind := strings.Trim(m[1], "[]")
			reach := exposureReach(bind)
			dockerPorts[m[3]+"/"+m[2]] = true
			add(ExposureItem{Protocol: m[3], Port: port, Reach: reach, Address: exposureAddress(bind, reach),
				Owner: c.Name, Via: "docker", Project: c.ComposeProject, Service: exposureServiceNames[port], Role: role})
		}
	}

	for _, l := range snap.Listeners {
		if IsRoutineListener(l.Protocol, l.Address) {
			continue
		}
		host, _, port, ok := splitListenerAddress(l.Address)
		if !ok {
			continue
		}
		proto := strings.ToLower(l.Protocol)
		proc := exposureProcessName(l.Process)
		if (proc == "" || strings.Contains(proc, "docker-proxy")) && dockerPorts[proto+"/"+strconv.Itoa(port)] {
			continue // the container row already covers it
		}
		for hint, kind := range exposureTunnelHints {
			if hint != "tailscale" && strings.Contains(strings.ToLower(proc), hint) {
				story.Tunnels = append(story.Tunnels, ExposureTunnel{Name: proc, Kind: kind, Via: "process"})
			}
		}
		if strings.Contains(strings.ToLower(proc), "tailscaled") {
			story.Tunnels = append(story.Tunnels, ExposureTunnel{Name: proc, Kind: "Tailscale", Via: "process"})
		}
		owner := proc
		if owner == "" {
			owner = "process not visible (needs root)"
		}
		if strings.Contains(proc, "docker-proxy") {
			owner = "Docker (published port)"
		}
		reach := exposureReach(host)
		add(ExposureItem{Protocol: proto, Port: port, Reach: reach, Address: exposureAddress(host, reach),
			Owner: owner, Via: "process", Service: exposureServiceNames[port], Role: exposureRole("", proc)})
	}

	attention := 0
	for i := range story.Items {
		it := &story.Items[i]
		if it.Reach == ReachLocal {
			continue
		}
		if why, ok := exposureSensitivePorts[it.Port]; ok {
			it.Attention = fmt.Sprintf("%s answers beyond this host (%s)", exposureServiceLabel(*it), why)
			attention++
		} else if it.Reach == ReachPublic {
			it.Attention = "bound to a public address"
			attention++
		}
	}
	for _, it := range story.Items {
		story.Counts[it.Reach]++
	}
	story.Tunnels = dedupeTunnels(story.Tunnels)

	rank := map[string]int{ReachPublic: 0, ReachAll: 1, ReachLAN: 2, ReachLocal: 3}
	sort.SliceStable(story.Items, func(i, j int) bool {
		a, b := story.Items[i], story.Items[j]
		if (a.Attention != "") != (b.Attention != "") {
			return a.Attention != ""
		}
		if rank[a.Reach] != rank[b.Reach] {
			return rank[a.Reach] < rank[b.Reach]
		}
		if a.Port != b.Port {
			return a.Port < b.Port
		}
		return a.Owner < b.Owner
	})

	story.Status = "pass"
	if attention > 0 {
		story.Status = "warning"
	}
	if len(story.Items) == 0 && len(story.Tunnels) == 0 {
		story.Status = "unknown"
		story.Conclusion = "No listening ports were found in the snapshot (HostSleuth may lack permission to see them)."
	} else {
		story.Conclusion = exposureConclusion(story, attention)
	}
	story.Notes = []string{
		"\"Every address\" means any network this host is on can connect. The internet can reach it only if a router or firewall forwards that port; HostSleuth cannot see the router.",
		"A host firewall can still block a port listed here; HostSleuth reports what listens, not firewall rules.",
		"Outbound tunnels (Cloudflare, Tailscale and similar) can publish services with no open port at all. Which names they publish is set at the tunnel provider, not on this host.",
		"A reverse proxy on 80/443 is the front door for every site it forwards; check its host list to see what it publishes.",
	}
	return story
}

var exposureProcRe = regexp.MustCompile(`\("([^"]+)"`)

// exposureProcessName turns ss's `users:(("sshd",pid=1,fd=3),...)` into "sshd".
func exposureProcessName(raw string) string {
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "users:") {
		return raw
	}
	names := []string{}
	seen := map[string]bool{}
	for _, m := range exposureProcRe.FindAllStringSubmatch(raw, -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			names = append(names, m[1])
		}
	}
	return strings.Join(names, ", ")
}

func exposureReach(host string) string {
	if host == "" || host == "*" || host == "0.0.0.0" || host == "::" {
		return ReachAll
	}
	addr, err := netip.ParseAddr(strings.Trim(host, "[]"))
	if err != nil {
		return ReachAll
	}
	addr = addr.Unmap()
	switch {
	case addr.IsLoopback():
		return ReachLocal
	case addr.IsPrivate() || addr.IsLinkLocalUnicast() || netip.MustParsePrefix("100.64.0.0/10").Contains(addr):
		return ReachLAN
	default:
		return ReachPublic
	}
}

func exposureAddress(host, reach string) string {
	if reach == ReachAll {
		return ""
	}
	return strings.Trim(host, "[]")
}

func exposureRole(image, proc string) string {
	s := strings.ToLower(image + " " + proc)
	for _, h := range exposureProxyHints {
		if strings.Contains(s, h) {
			return "reverse proxy"
		}
	}
	for hint := range exposureTunnelHints {
		if strings.Contains(s, hint) {
			return "tunnel"
		}
	}
	return ""
}

func exposureServiceLabel(it ExposureItem) string {
	if it.Service != "" {
		return fmt.Sprintf("%s (:%d)", it.Service, it.Port)
	}
	return fmt.Sprintf(":%d", it.Port)
}

func dedupeTunnels(in []ExposureTunnel) []ExposureTunnel {
	seen := map[string]bool{}
	out := []ExposureTunnel{}
	for _, t := range in {
		k := t.Kind + "|" + t.Name
		if !seen[k] {
			seen[k] = true
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Kind+out[i].Name < out[j].Kind+out[j].Name })
	return out
}

func exposureConclusion(s ExposureStory, attention int) string {
	parts := []string{}
	plural := func(n int, one, many string) string {
		if n == 1 {
			return one
		}
		return many
	}
	if n := s.Counts[ReachPublic]; n > 0 {
		parts = append(parts, fmt.Sprintf("%d on a public address", n))
	}
	if n := s.Counts[ReachAll]; n > 0 {
		parts = append(parts, fmt.Sprintf("%d on every address", n))
	}
	if n := s.Counts[ReachLAN]; n > 0 {
		parts = append(parts, fmt.Sprintf("%d on one LAN address", n))
	}
	if n := s.Counts[ReachLocal]; n > 0 {
		parts = append(parts, fmt.Sprintf("%d on this host only", n))
	}
	out := "Listening: " + strings.Join(parts, ", ") + "."
	if len(parts) == 0 {
		out = "No listening ports."
	}
	if len(s.Tunnels) > 0 {
		kinds := []string{}
		seen := map[string]bool{}
		for _, t := range s.Tunnels {
			if !seen[t.Kind] {
				seen[t.Kind] = true
				kinds = append(kinds, t.Kind)
			}
		}
		out += fmt.Sprintf(" %d outbound tunnel %s (%s) can publish services without an open port.",
			len(s.Tunnels), plural(len(s.Tunnels), "connector", "connectors"), strings.Join(kinds, ", "))
	}
	if attention > 0 {
		out += fmt.Sprintf(" %d %s worth a look.", attention, plural(attention, "port is", "ports are"))
	}
	return out
}
