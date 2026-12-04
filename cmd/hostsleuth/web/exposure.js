// Exposure: what on this host other machines can reach, from the snapshot.
(() => {
  const REACH = { public: "Public address", all: "Every address", lan: "One LAN address", local: "This host only" };
  function install() {
    if (byId("view-exposure")) return;
    const nav = document.querySelector(".nav-tabs"), main = document.querySelector("main");
    if (!nav || !main) return;
    const tab = document.createElement("button");
    tab.className = "nav-tab"; tab.dataset.view = "exposure"; tab.textContent = "Exposure";
    tab.addEventListener("click", () => showView("exposure"));
    const reboot = nav.querySelector('[data-view="reboot"]');
    reboot ? reboot.before(tab) : nav.append(tab);
    const s = document.createElement("section");
    s.className = "view"; s.id = "view-exposure"; s.dataset.viewPanel = "exposure";
    s.innerHTML = `<section class="panel section-panel"><div class="reboot-story-heading"><div>
<p class="eyebrow">EXPOSURE</p><h1>What can other machines reach on this host?</h1>
<p class="section-copy">Every listening port and Docker-published port, by how far it reaches, plus reverse proxies and outbound tunnels. Read from the snapshot; nothing is probed from outside.</p>
</div><button class="secondary-button" id="exposureRefresh" type="button">Refresh</button></div>
<h2 id="exposureConclusion" class="exposure-conclusion"></h2><div id="exposureTunnels"></div><div id="exposureGroups" aria-live="polite"></div>
<ul class="container-story-notes" id="exposureNotes"></ul></section>`;
    main.append(s);
    byId("exposureRefresh").addEventListener("click", load);
    document.addEventListener("hostsleuth:view", (e) => { if (e.detail === "exposure") load(); });
    if (activeViewName() === "exposure") load();
  }
  function el(tag, cls, txt) { const n = document.createElement(tag); if (cls) n.className = cls; if (txt != null) n.textContent = txt; return n; }
  async function load() {
    const g = byId("exposureGroups");
    g.replaceChildren(makeEmpty("Reading listeners…"));
    try {
      const r = await fetch("/api/exposure", { cache: "no-store" });
      if (!r.ok) throw new Error((await r.text()) || `request failed (${r.status})`);
      render(await r.json());
    } catch (err) { g.replaceChildren(makeEmpty(`HostSleuth could not read exposure: ${err.message || err}`)); }
  }
  function render(d) {
    text(byId("exposureConclusion"), d.conclusion || "");
    const t = byId("exposureTunnels"); t.replaceChildren();
    if ((d.tunnels || []).length) {
      const c = el("div", "context-card exposure-tunnels");
      c.append(el("p", "subsection-label", "Outbound tunnels (publish without open ports)"));
      d.tunnels.forEach((x) => c.append(el("div", "exposure-row", `${x.kind} — ${x.name} (${x.via})`)));
      t.append(c);
    }
    const g = byId("exposureGroups"); g.replaceChildren();
    ["public", "all", "lan", "local"].forEach((reach) => {
      const items = (d.items || []).filter((i) => i.reach === reach);
      if (!items.length) return;
      const c = el("div", `context-card exposure-group reach-${reach}`);
      c.append(el("p", "subsection-label", `${REACH[reach]} · ${items.length}`));
      items.forEach((i) => {
        const row = el("div", `exposure-row${i.attention ? " attention" : ""}`);
        row.append(el("span", "exposure-port", `${i.port}/${i.protocol}`),
          el("span", "", [i.service, i.role].filter(Boolean).join(" · ") || "—"),
          el("span", "exposure-owner", [i.owner, i.project && `(${i.project})`, i.address].filter(Boolean).join(" ")));
        if (i.attention) row.append(el("span", "exposure-attn", i.attention));
        c.append(row);
      });
      g.append(c);
    });
    if (!g.children.length) g.append(makeEmpty("No listening ports in the snapshot."));
    const n = byId("exposureNotes"); n.replaceChildren(...(d.notes || []).map((x) => el("li", "", x)));
  }
  install();
})();
