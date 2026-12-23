# Changelog

All notable changes to destaque. Versions follow [SemVer](https://semver.org/); images are
published as `registry.gutocarvalho.net/images/poet:<version>-<build>`.

## 0.6.0 — 2026-12-22

- More than one replica: with `POET_SECRET` set, all of them sign and accept the same image links, and a page opened before an update keeps its images. Without it, nothing changes.

## 0.5.0 — 2026-12-22

- `/livez` and `/readyz`, for Kubernetes: the first says the process answers, the second that it can take requests (it is not stopping).
- A stop or an update no longer cuts the requests in progress.
- `/metrics` for Prometheus, on a port of its own: `POET_METRICS_LISTEN` (e.g. `:9090`), off by default.
- The log is one JSON object per line, plain text on a terminal.

## 0.4.0 — 2026-12-12

- **New address and name: destaque.bolha.us, "Destaque"** (same in PT and EN). The old addresses poesia.bolha.us and poet.bolha.us redirect there.
- **The repository is now `open/bolha/destaque`** (the old paths redirect), and the Go module path follows it.
- The downloaded file is named `destaque-<user>-<id>`.
- Settings (`POET_*`), the image (`images/poet`) and the cookies keep their names.

## 0.3.1 — 2026-11-13

- **The repository is now `open/bolha/poesia`** (the old path `open/bolha/poet` redirects), and the app calls itself poesia in the footer, the release notes and the docs. Settings (`POET_*`), the image (`images/poet`) and the cookies keep their names.

## 0.3.0 — 2026-11-13

- **New address and name: poesia.bolha.us, "Poesia"** (same in PT and EN). The old address poet.bolha.us redirects there.
- The downloaded file is named `poesia-<user>-<id>`.

## 0.2.0 — 2026-11-08

- **The bolha.io look** for the page, from `open/gcn/ui` (`assets/style.css`, a synced copy, and `VISUAL.md`), like the other bolha apps: light and dark from the system, system fonts, a header with the bubble, "A post as **an image**" as the heading, the card options in a card, pill buttons and the footer "version · source code · part of bolha.io · based on Mastopoet".
- **The image you download is the same as before**: the card has its own stylesheet (`assets/card.css`) and keeps its IBM Plex fonts and colours, checked pixel by pixel against the previous version.

## 0.1.7 — 2026-11-07

Hardening from the updated linters.

- The post id sent to the instance is path-escaped.
- The image declares its non-root user (65532) explicitly.

## 0.1.6 — 2026-11-06

- Release notes page, linked from the top of the page, and the same data at `/release-notes.json`.

## 0.1.5 — 2026-11-05

- Custom emoji are replaced only in the text of a post, never inside links or markup.

## 0.1.4 — 2026-10-31

First tagged version on poet.bolha.us.

- Turn a public post into a PNG or PDF to share, keeping its links.
- Media fetched only from public addresses, through a signed proxy.
- Version in the footer.
