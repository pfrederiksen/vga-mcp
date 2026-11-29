# Architecture

```
MCP client (stdio or Streamable HTTP)
        │
        ▼
  internal/mcp  (tool handlers)
        │
   ┌────┴─────┐
   ▼          ▼
scraper     portal  ←── auth (cookie jar + login POST only)
   │          │
   └────┬─────┘
        ▼
  httputil + cache (TTL, single-flight, spacing, backoff)
        ▼
   vgagolf.org (public WordPress / Laravel app)
```

## Event identity

State events use a SHA-1 hash of `state|raw` as `id`, and `state|normalized_title` as `stable_key` (same idea as the standalone vga-events CLI). Cross-state duplicates are collapsed with `also_in`.

## Transports

- **stdio:** default for Claude Desktop / Cursor MCP configs
- **HTTP:** `--http addr` serves Streamable HTTP at `/mcp`; loopback by default; bearer token required off-loopback

## Out of scope

Golf Genius pages (beyond the single redirect lookup that turns a portal Register link into a public event-site URL), registration/payment/withdrawal, Stripe billing portal, benefits codes, and bulk member directory crawls.
