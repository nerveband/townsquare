---
title: Townsquare v0.13.0 library refresh
date: 2026-12-14
tags: [townsquare, whatsapp, telegram, release]
status: active
---

Local candidate on `feature/library-refresh`, base `91d0403`. Awaiting Main Boss approval. Nothing pushed, signed, installed or restarted. No live account tests.

## Upstream review

Checked Go module latest versions and GitHub comparisons:

- [whatsmeow](https://github.com/tulir/whatsmeow/compare/189ca997a8a8...c9d56b97bb4c): December 9 pin. Group creation history-sharing mode, metadata-only sends and unwrapping forwarded bot messages. No new group management or WhatsApp writes added. Channels and polls are not new in this range.
- [gotd](https://github.com/gotd/td/compare/v0.163.0...v0.180.0): cross-data-center QR approval, connection recovery, RPC retries, update backoff, document metadata and peer caching. New lifecycle, logout, trace, fleet and channel audit tools. Kept existing account lifecycle and avoided importing sessions or collecting chat history.
- [Bot API](https://github.com/go-telegram/bot/compare/v1.27.0...v1.32.0): API 10.4 and 10.5, inline query handlers, webhook replies, Mini App validation, sticker uploads and graceful shutdown. Configured three seconds of handler grace, not a guarantee against process termination.

Silent notifications were already supported upstream. Enabled them across account, topic, bot and newly queued Telegram chat posts through Settings, API and CLI. Default off. No rescheduling existing queue entries or changes to stories, owner alerts or WhatsApp pacing.

## Verification and release boundary

`make ui` preceded builds. Demo screenshots checked at 1280, 820 and 390 pixels. CLI help and local dry run verified. Settings validation and loopback bot tests passed. First vet run timed out; default ffmpeg lacked drawtext. With ffmpeg-full first on PATH, `make check` passed including all Go tests, platform vet and 92 routes. Staticcheck unavailable. Verified HTML, JS and CSS bytes inside the local v0.13.0 binary. No signed package dry run yet.

After approval, follow docs/releasing.md from clean synced master. Publishing enables automatic updates. A manual deploy backs up the database, replaces the app and restarts the service only in a safe gap with nothing sending or due within 15 minutes. Before publication, discard the candidate to roll back. After publication, ship a corrected higher patch, never replace a tag.

## Reusable Lessons

Use `PATH=/opt/homebrew/opt/ffmpeg-full/bin:$PATH make check` on this build machine. Check embedded asset bytes, not just index.html. The dist ignore rule hides new hashed bundles from ordinary staging.
