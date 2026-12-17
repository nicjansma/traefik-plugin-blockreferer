# traefik-plugin-blockreferer

A [Traefik](https://traefik.io/traefik/) middleware plugin that blocks requests whose
`Referer` header matches one of the configured regular expressions, returning
`403 Forbidden`. This stops the request at the Traefik edge, before it reaches
any backend (e.g. nginx or Apache).

## Why

A trailing-dot referrer (`https://example.com.` / `https://www.example.com.`)
is a tell-tale sign of a scraper doing FQDN lookups that real browsers never
emit:

Example Apache rule that blocks trailing-dog referrers:

```apache
RewriteCond %{HTTP_REFERER} ^https?://(?:www\.)?example\.com\.(?:[:/]|$) [NC]
RewriteRule ^/ - [F,L]
```

Traefik's built-in middleware cannot return 403 based on a request header
regex, and the commonly-installed `blockuseragent` plugin only inspects
`User-Agent`. This plugin provides the same semantics at the edge.

## Configuration

### Static (Traefik)

Local mode (no public repository needed — source lives on the server):

```yaml
experimental:
  localPlugins:
    blockreferer:
      moduleName: github.com/nicjansma/traefik-plugin-blockreferer
```

### Dynamic (Traefik file provider)

```yaml
http:
  middlewares:
    example-referer-blocker:
      plugin:
        blockreferer:
          regex:
            - "^https?://(?:www\\.)?example\\.com\\.(?:[:/]|$)"
```

Then attach `example-referer-blocker@file` to the router(s) you want to protect.

## Semantics

- If the `Referer` header matches any `regex`, the request is rejected with
  `403 Forbidden`. Blocks are not logged by the plugin by default (they still
  show as 403s in the Traefik access log); set `log: true` to write a JSON
  line per block to the Traefik log. Traefik records plugin output at `ERR`
  level, so leave this off in production.
- Regexes are compiled with the `(?i)` case-insensitive flag.
- `regexAllow` entries are checked first; a match bypasses the block
  (useful as a safety valve / false-positive escape hatch).
- An absent `Referer` header is treated as an empty string — by default the
  pattern `^https?://...` will not match, so those requests pass through.

## Development

```sh
go test ./...
go vet ./...
```

This plugin is intentionally dependency-free (stdlib `net/http`, `regexp`).

## AI Disclosure

This project was 100% AI generated.  It has been reviewed, tweaked and tested by Nic.  It is being supported by Nic.
