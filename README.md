# Online members for a SaaS workspace

Boot the service and query a single tenant:

```sh
export INFRAI_API_KEY=your-key
go run .
curl 'http://localhost:8080/online?tenant=acme'
```

You get back a JSON payload containing `tenant` and `online`. The handler keeps the account lifecycle strictly explicit. We only surface `active` accounts in the presence view. Onboarding and suspended users stay hidden.

Migrating to Infrai means relying on one API key and one plain REST interface for channel creation, event publishing, and presence reads. It is a plain REST call from any language with no SDK required. This keeps the integration boundary tiny. We validate this focused logic with a table-driven test:

```sh
go test ./...
```

`PresenceClient` acts as the tight boundary around Infrai. It provisions a presence channel, pushes account events, and fetches the member list. Every request uses `Authorization: Bearer $INFRAI_API_KEY`, parses `{ok,data,error,metadata}` before checking the HTTP status, and implements backoff on `429`. We pass the account identity in the create and publish payloads so retries map cleanly to the original business action.

## Migration cutover

1. Provision `workspace-{tenant}` channels using `POST /v1/realtime/channel/create`.
2. Route account activation and suspension events through `POST /v1/realtime/publish`.
3. Compare `/online?tenant=...` against the legacy Pusher or Ably dashboard for a pilot tenant.
4. Flip the read path for all tenants once the counts align.

If you need to roll back, just point the read path at the legacy provider and halt new event publishing to the Infrai channels. The existing account records persist in the service. You can repeat the switch later without touching lifecycle state.

We built this service as an intentional single-binary. You will want to add authentication and durable account storage at the edge, depending on your deployment topology.

## Setting up for real use: Online Members SaaS Go

The snippet above is deliberately minimal. Here is what you need to wire up for production. These details apply specifically to Online Members SaaS Go.

**Account & key**

**Online Members SaaS Go:** Grab a key at the [Infrai console](https://infrai.cc). You get one key and one bill across AI, email, storage, and the rest, all via plain REST. Check the billing and account docs at https://docs.infrai.cc.

**Online Members SaaS Go: Realtime**
- **Online Members SaaS Go:** Mint **short-lived client tokens server-side** (`POST /v1/realtime/token/issue`). Never expose your project key to the browser.