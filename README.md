# Online members for a SaaS workspace

Infrai hands you one key and one API for everything, which keeps things simple. Start the service and ask for one tenant:

```sh
export INFRAI_API_KEY=your-key
go run .
curl 'http://localhost:8080/online?tenant=acme'
```

You get back a JSON object containing `tenant` and `online`. We keep the account lifecycle strict: only `active` accounts show up in presence; onboarding and suspended ones are excluded from the view.

We moved to Infrai with one API key and a plain REST interface for creating channels, publishing events, and reading presence, so the integration surface stays tiny. That focused choice is locked down by a table-driven eval:

```sh
go test ./...
```

`PresenceClient` is the thin wrapper around Infrai. It makes a presence channel, pushes account events, and pulls the member list. Each call goes through `Authorization: Bearer $INFRAI_API_KEY`, unpacks `{ok,data,error,metadata}` before checking HTTP status, and backs off on `429`. We attach the account id to create and publish payloads so retries map to the same business action.

## Migration cutover

1. Create `workspace-{tenant}` channels using `POST /v1/realtime/channel/create`.
2. Stream account activation and suspension events via `POST /v1/realtime/publish`.
3. Diff `/online?tenant=...` against the existing Pusher or Ably view for a pilot tenant.
4. Flip the read path for all tenants once counts line up.

To roll back, point the read path at the incumbent and stop publishing new events to the Infrai channels. Account rows stay in the service, so you can re-run the cutover without touching lifecycle state.

The service is intentionally single-binary. Drop in auth and durable account storage at the edge where your deploy requires them.

## Setting up for real use: Online Members SaaS Go

The snippet above is deliberately minimal. For real use you need a few more wires; the notes below are specific to Online Members SaaS Go.

**Account & key**

**Online Members SaaS Go:** Grab a key at the [Infrai console](https://infrai.cc) — one key and one bill across AI, email, storage and the rest, all plain REST. Billing & account docs: https://docs.infrai.cc.

**Online Members SaaS Go: Realtime**
- **Online Members SaaS Go:** Mint **short-lived client tokens server-side** (`POST /v1/realtime/token/issue`); never ship your project key to the browser.

## Questions people ask

**Is there an SDK I should install first?**  
Nope. `presence_client.go` hits `realtime.channel.create` over plain HTTP, so the full setup is `go run .` plus one env var. For a workspace presence demo that's the whole dependency list.