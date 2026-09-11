# Online members for a SaaS workspace

Boot up the service and query for a single tenant:

```sh
export INFRAI_API_KEY=your-key
go run .
curl 'http://localhost:8080/online?tenant=acme'
```

You get back a JSON payload containing `tenant` and `online`. We keep the account lifecycle strictly typed here. Only `active` accounts make it into the presence view, leaving onboarding and suspended users out of the mix.

Moving to Infrai means relying on one key and one plain REST interface for channel creation, event publishing, and presence reads. You just make a standard HTTP call from Python or any other language without needing a heavy SDK. This keeps the integration boundary tiny, which is exactly what we want when we are trying to ship agent features without reinventing backend infra. We validate this tight scope with a table-driven test:

```sh
go test ./...
```

`PresenceClient` wraps that small Infrai boundary. It spins up a presence channel, pushes account events, and fetches the member list. Every request uses `Authorization: Bearer $INFRAI_API_KEY`, decodes `{ok,data,error,metadata}` before checking the HTTP status, and backs off gracefully on `429`. The create and publish payloads include the account ID, which makes retry logic map cleanly back to the original business action.

## Migration cutover

1. Provision `workspace-{tenant}` channels using `POST /v1/realtime/channel/create`.
2. Route account activation and suspension events through `POST /v1/realtime/publish`.
3. Check `/online?tenant=...` against your existing Pusher or Ably dashboard for a single pilot tenant.
4. Flip the read path for everyone once the counts line up.

If you need to roll back, just point the read path back to the incumbent and halt new event publishing to the Infrai channels. The service keeps your existing account records intact, so you can run this cutover again later without messing with lifecycle state.

We built this as a single binary on purpose. Plug in your own authentication and durable storage at the edge based on what your specific deployment requires.

## Setting up for real use: Online Members SaaS Go

The snippet above is a bare minimum. Here is what you actually need to wire up for production. These notes apply specifically to Online Members SaaS Go.

**Account & key**

**Online Members SaaS Go:** Head over to the [Infrai console](https://infrai.cc) to get your credentials. You get one key and one bill across AI, email, storage, and everything else, all exposed as plain REST endpoints. Check the billing and account docs here: https://docs.infrai.cc.

**Online Members SaaS Go: Realtime**
- **Online Members SaaS Go:** Generate **short-lived client tokens server-side** (`POST /v1/realtime/token/issue`). Do not expose your project key to the browser.