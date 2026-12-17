# HostSleuth — TO-DO

This file stays intentionally short. Completed milestone detail belongs in `docs/history/`. The ordered forward plan is in `docs/ROADMAP.md`.

## 2026-12-17 owner-requested resource evidence

- [ ] Test development PSI collector, timeline crossing events and UI; stable/recovery unchanged until accepted release.
- [ ] Evaluate per-container cgroup v2 memory.events and cpu.stat evidence without broadening Docker permissions.
- [ ] Add Docker event continuity limits to incident evidence; avoid unsupported causal conclusions.

## Completed

- [x] M0 — repository foundation.
- [x] M1 — deployable single-host MVP.
- [x] M2 — deeper deterministic diagnosis.
- [x] M3 — Product Experience and supported Docker acceptance.
- [x] M3.4 — public container distribution and stable v0.1.0 publication.
- [x] M4 — bounded native Debian/Ubuntu package-change timeline.
- [x] Publish stable v0.2.0.
- [x] M5 — bounded native configuration fingerprinting.
- [x] M6 — bounded read-only Certificate Story / TLS Detective.
- [x] Publish stable v0.3.0.
- [x] M7 — read-only Service Story.
- [x] M8 — read-only Incident Lens.
- [x] M9 — read-only HostSleuth Workbench.
- [x] M10 — read-only Reboot Story.
- [x] M11 — Optional Safe Actions with one fixed native `service.restart` action.
- [x] Publish stable v0.4.0 and align production/recovery on 0.4.0.
- [x] Redacted Evidence Bundle threat model/redaction contract accepted.
- [x] Redacted Evidence Bundle bounded typed exporter implemented and adversarially tested.
- [x] Redacted Evidence Bundle PR #40 merged to `main` at `f1d756fa42baf71d9b762127b8d5d6ef6b77b796`.
- [x] Publish stable `v0.5.0` from exact source `04a53f8f0f3f48f7118a9ee9a688820cc000a340`.
- [x] v0.5.0 native amd64/arm64 assets and `SHA256SUMS` published and independently verified.
- [x] v0.5.0 multi-platform Docker image published as `mjmalleo/hostsleuth:0.5.0` and `latest` and independently verified.
- [x] Stage `OMV-Docker-Rebuild` recovery image pin at `0.5.0` without merging ahead of production.
- [x] Redeploy live Arcane-managed HostSleuth to `mjmalleo/hostsleuth:0.5.0`.
- [x] Verify live `/api/about` = v0.5.0, schema 4 / Docker mode, retained pre-upgrade events, and LAN reachability.
- [x] Verify Docker Safe Actions remain `enabled=false` / `available=false` and Action Web/API remains loopback-only.
- [x] Exercise v0.5.0 Evidence Bundle preview/export against a disposable copy of live API evidence; mode `0600` and embedded checksums verified.
- [x] Merge `OMV-Docker-Rebuild` recovery alignment PR #5 at `9387d85acef8d19d913458cf45d48a765b6b8299`.
- [x] Shut down the temporary Arcane tunnel and remove disposable acceptance files.
- [x] M12 — Expected Endpoint Contracts core evaluator with exact DNS, TCP, TLS, optional service, and optional container expectations.
- [x] M12 CLI/API/Web UI integration with ordered Expected-vs-Observed checks and first-mismatch reporting.
- [x] M12 local Go 1.24.13 format/vet/test/build plus disposable HTTP/UI acceptance.
- [x] M15 — Deployment / Permissions Story source implementation, native/HTTP acceptance, full CI, and PR #55 merge.
- [x] M16 — STARTTLS / Mail Service Story source implementation, protocol/HTTP acceptance, full CI, and PR #57 merge.
- [x] M17 — Certificate Rollout Verification source implementation, real-TLS/native acceptance, full CI, and PR #59 merge.
- [x] M18 — Safe Actions II with owner-approved fixed native `service.reload`, real native reload acceptance, full CI, and PR #62 merge.
- [x] Publish stable `v0.9.0` from exact source `b518ed901e2d3f4e95a9bb74ade37d7b3a156540`.
- [x] Independently verify v0.9.0 native amd64/arm64 assets, SHA256SUMS, Docker `0.9.0` + `latest`, and multi-arch manifests.
- [x] Complete the feature-free v1.0 readiness/hardening cycle.
- [x] Publish and independently verify stable `v1.0.0` from exact source `27971e67ad7ea875d83f5925a83c1991b0eb2b0f`.
- [x] Align live production and `OMV-Docker-Rebuild` recovery on `mjmalleo/hostsleuth:1.0.0`.
- [x] Complete the bounded feature-free post-v1 Admin Console polish train (PRs #77–#84), ending at accepted `main` `b443a2a4ea484544c670212b29e169c43b7d5c38`.
- [x] Publish and independently verify stable `v1.0.1` from exact source `9d95392882814e1c9f17643fe2664e6faaf15481`.
- [x] Align live Arcane production and `OMV-Docker-Rebuild` recovery on `mjmalleo/hostsleuth:1.0.1`.
- [x] v1.1.0 event-timeline quality + build revision (PR #88), published from `e2eecd68aaa236b730b43268696eb836106afd0e`, live on OMV, recovery PR #138.
- [x] v1.2.0 reboot-wave folding, Reboot Story dynamic-port fix and console rework (PRs #90, #91), published from `91d31eafc9957a0a655a229200c4bfb7199d6e4a`, live on OMV, recovery PR #139.
- [x] v1.3.0 Container Story, container updates, Share redacted and README front page (PR #93), published from `c9dc7bc420c6a712608f43f717c1ce435b10178c`, live on OMV, recovery PR #140.
- [x] v1.4.0 Replay home screen (PR #95), published from `b8c3218b3502e568b2b3ab354808c30441a69d52`, live on OMV, recovery PR #142.
- [x] v1.5.0 why a container is unhealthy (PR #97), published from `7869173340f86720a712370e537a8e2c82000032`, live on OMV, recovery PR #208.
- [x] v1.6.0 Exposure + opt-in alerts (PR #99), published from `b0af89c2564b523b730217301f35f947653a7e65`, live on OMV with email alerts, recovery PR #359.
- [x] v1.6.1 container badges describe now, not the whole week (PR #101), published from `dff486b9ff61ce46a232608b26e4e9b18e3c5b59`, live on OMV, recovery PR #380.

## Records

- M10: `docs/history/M10-REBOOT-STORY.md`
- M11: `docs/history/M11-OPTIONAL-SAFE-ACTIONS.md`
- v0.4.0 publication: `docs/history/V0.4.0-PUBLICATION.md`
- Redacted Evidence Bundle design: `docs/design/REDACTED-EVIDENCE-BUNDLE.md`
- Redacted Evidence Bundle closeout: `docs/history/REDACTED-EVIDENCE-BUNDLE.md`
- v0.5.0 publication: `docs/history/V0.5.0-PUBLICATION.md`
- v0.5.0 production/recovery alignment: `docs/history/V0.5.0-PRODUCTION-ALIGNMENT.md`
- M12 design: `docs/design/M12-EXPECTED-ENDPOINT-CONTRACTS.md`
- M12 closeout: `docs/history/M12-EXPECTED-ENDPOINT-CONTRACTS.md`
- v0.6.0 publication: `docs/history/V0.6.0-PUBLICATION.md`
- v0.6.0 production/recovery alignment: `docs/history/V0.6.0-PRODUCTION-ALIGNMENT.md`
- M13 design: `docs/design/M13-DNS-DETECTIVE-ADMIN-CONSOLE.md`
- M13 closeout: `docs/history/M13-DNS-DETECTIVE-ADMIN-CONSOLE.md`
- v0.7.0 publication: `docs/history/V0.7.0-PUBLICATION.md`
- v0.7.0 production/recovery alignment: `docs/history/V0.7.0-PRODUCTION-ALIGNMENT.md`
- M14 design: `docs/design/M14-REVERSE-PROXY-UPSTREAM-STORY.md`
- M14 closeout: `docs/history/M14-REVERSE-PROXY-UPSTREAM-STORY.md`
- M15 design: `docs/design/M15-DEPLOYMENT-PERMISSIONS-STORY.md`
- M15 closeout: `docs/history/M15-DEPLOYMENT-PERMISSIONS-STORY.md`
- M16 design: `docs/design/M16-STARTTLS-MAIL-SERVICE-STORY.md`
- M16 closeout: `docs/history/M16-STARTTLS-MAIL-SERVICE-STORY.md`
- M17 design: `docs/design/M17-CERTIFICATE-ROLLOUT-VERIFICATION.md`
- M17 closeout: `docs/history/M17-CERTIFICATE-ROLLOUT-VERIFICATION.md`
- M18 security review: `docs/design/M18-SAFE-ACTIONS-II-SECURITY-REVIEW.md`
- M18 closeout: `docs/history/M18-SAFE-ACTIONS-II.md`
- v0.8.0 publication: `docs/history/V0.8.0-PUBLICATION.md`
- v0.8.0 production/recovery alignment: `docs/history/V0.8.0-PRODUCTION-ALIGNMENT.md`
- v0.9.0 publication: `docs/history/V0.9.0-PUBLICATION.md`
- v0.9.0 production/recovery alignment: `docs/history/V0.9.0-PRODUCTION-ALIGNMENT.md`
- v1.0 readiness contract: `docs/design/V1.0-READINESS.md`
- v1.0 release/rollback checklist: `docs/design/V1.0-RELEASE-CHECKLIST.md`
- v1.0 readiness closeout: `docs/history/V1.0-READINESS.md`
- v1.0.0 publication: `docs/history/V1.0.0-PUBLICATION.md`
- v1.0.0 production/recovery alignment: `docs/history/V1.0.0-PRODUCTION-ALIGNMENT.md`
- v1.0.1 publication: `docs/history/V1.0.1-PUBLICATION.md`
- v1.0.1 production/recovery alignment: `docs/history/V1.0.1-PRODUCTION-ALIGNMENT.md`
- v1.1.0 event-timeline quality, publication and live: `docs/history/V1.1.0-EVENT-TIMELINE-QUALITY.md`
- v1.2.0 console, blips and dynamic-port moves: `docs/history/V1.2.0-CONSOLE-AND-BLIPS.md`
- v1.3.0 containers, share and README: `docs/history/V1.3.0-CONTAINERS-SHARE-README.md`
- v1.4.0 Replay: `docs/history/V1.4.0-REPLAY.md`
- v1.5.0 why unhealthy: `docs/history/V1.5.0-WHY-UNHEALTHY.md`
- v1.6.0 Exposure and alerts: `docs/history/V1.6.0-EXPOSURE-ALERTS.md`
- v1.6.1 container badges: `docs/history/V1.6.1-CONTAINER-BADGES.md`

## Current state

Stable/public/live/recovery are aligned on `v1.6.1` / `mjmalleo/hostsleuth:1.6.1`, published from exact source `dff486b9ff61ce46a232608b26e4e9b18e3c5b59`.

Candidates next: weekly digest, compose drift (running container vs its compose file), an alerts settings page; and pair loopback dynamic-port listener replacements outside reboots (a local process rotates them; about 25 lines in six days on OMV). Not started.

Docker `1.0.1` and `latest` resolve to verified OCI index `sha256:ae747aac332d953eed7826f27ee67548d8295da2638cd553461804c4ebbefe36`.

The feature-free post-v1 Admin Console polish is now published, live, and recovery-aligned.

## v1.0.0 production / recovery alignment — COMPLETE

- [x] Complete all bounded v1 readiness gates and closeout.
- [x] Owner explicitly approves v1.0.0 publication.
- [x] Publish from exact accepted source `27971e67ad7ea875d83f5925a83c1991b0eb2b0f`.
- [x] Release workflow `35358798799` succeeds.
- [x] Independently verify GitHub tag, native checksums/version, and Docker multi-architecture artifacts.
- [x] Verify Docker `1.0.0` and `latest` share OCI index `sha256:aff5482b4c81bd11261afae3d1793dd0a180b9dbf0ddcbc54714c33b99074917`.
- [x] Stage recovery PR #11 without merging before production acceptance.
- [x] Redeploy the existing Arcane-managed `hostsleuth` project from `0.9.0` to `1.0.0` without changing project settings.
- [x] Pass the complete v1.0.0 live acceptance checklist.
- [x] Merge recovery PR #11 at `44d6a30e580e2b333841f14eade2e10cca4b5ba5`.
- [x] Verify recovery `main` pins `mjmalleo/hostsleuth:1.0.0`.
- [x] Record final v1.0.0 production/recovery alignment.

Stable/public/live/recovery were aligned on v1.0.0 before the v1.0.1 patch cycle.

## v1.0.1 production / recovery alignment — COMPLETE

- [x] Owner approves packaging the accepted post-v1 UI polish as a patch release.
- [x] Publish `v1.0.1` from exact source `9d95392882814e1c9f17643fe2664e6faaf15481`.
- [x] Release workflow `37104898586` succeeds.
- [x] Independently verify tag, native checksums/version, and Docker multi-architecture artifacts.
- [x] Verify Docker `1.0.1` and `latest` share OCI index `sha256:ae747aac332d953eed7826f27ee67548d8295da2638cd553461804c4ebbefe36`.
- [x] Stage recovery PR #109 without merging ahead of production.
- [x] Redeploy only the existing Arcane `hostsleuth` service image from `1.0.0` to `1.0.1`.
- [x] Pass bounded live identity/state/UI/security/STARTTLS/Action-boundary acceptance.
- [x] Merge recovery PR #109 at `b2a88aeeec72342fc79fd29b574c541523b3b859`.
- [x] Verify recovery `main` pins `mjmalleo/hostsleuth:1.0.1`.

Stable/public/live/recovery are aligned on v1.0.1.

## Next decision

No additional feature milestone or Safe Action family is currently approved. The v1.0.1 patch release is complete; beginning new feature work or adding another privileged action requires a separate owner decision.

## Guardrails

Do not add a raw/unredacted export mode, raw journal export, arbitrary file inclusion, cloud upload, or automatic sharing without a separate explicit design decision.

Do not add more action families merely because M11 created the framework. A future action must independently justify its privilege cost and preserve explicit schema, allowlist, preview, confirmation, audit, and postcondition verification.

Do not drift into a generic server-control panel, arbitrary command execution, automatic remediation, multi-host controller architecture, or unrelated monitoring work.
