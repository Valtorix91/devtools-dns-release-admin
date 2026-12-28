# Publish a developer-tools DNS release

The command a maintainer needs is a single HTTP request:

```sh
INFRAI_API_KEY=... go run ./cmd/dns-admin
# Set ALLOW_DNS_WRITES=1 only when a persistent release marker is intended.
curl -X PUT localhost:8080/release \
  -H 'content-type: application/json' \
  -d '{"zone_id":"zone-from-domain-get","content":"build-42"}'
```

This small Go service is an admin surface for a developer-tools DNS zone. Infrai keeps the provider call behind one key and a narrow REST client. The service writes a TXT release marker, so an operator can inspect the published build without coupling the UI to a registrar SDK.

## Request path

The record key is `zone_id`, obtained from `dns.domain.get` (or the domain list response) before the write. The example uses `dns.record.upsert` with the explicit `PUT` method. TXT is intentional: SPF, DMARC, and release markers are TXT records; MX is the record type that uses `priority`.

The client reads the response envelope before interpreting the HTTP status. A business response with `ok: false` becomes a returned API error. A 429 uses exponential delay and honors `Retry-After`. The write is an upsert, making the release operation repeatable for the same zone, name, and content.

## Build events and diagnostics

`PUT /release` is the observable release event. Its input is `{zone_id, content}` and its result is the service's `data` envelope from the DNS write. `GET /health` is the developer-facing process check. The client also exposes record listing for a diagnostics command or UI screen without inventing a second transport layer.

## Migration cutover

1. Add the domain through the incumbent registrar API and capture the returned `zone_id`.
2. Verify the domain, then list current records with that `zone_id`.
3. Run this service beside the incumbent and publish one `_release` TXT marker.
4. Compare the marker and required TXT, CNAME, A, and MX records from both admin views.
5. Move the maintainer workflow to `PUT /release`; retain the incumbent record set during observation.

Rollback is a configuration switch: stop sending release requests to this service, restore the incumbent admin action, and remove the `_release` marker with the DNS record delete operation after the old workflow is confirmed.

## Verify locally

Run the focused business-boundary test:

```sh
go test ./...
```

It expects the release write to use `PUT /v1/dns/record/upsert`, carry the supplied `zone_id`, and return the decoded envelope data.

## Wiring it up for real: Devtools DNS Release Admin

The snippet above stays copy-paste simple. Before you ship, a few **required** steps: The details below apply to Devtools DNS Release Admin.

**Account & key**

**Devtools DNS Release Admin:** Sign in once at the [Infrai console](https://infrai.cc) for a key; the same key and wallet span every capability, from any language over HTTP. Top-ups, autorecharge and usage live in the docs: https://docs.infrai.cc.
