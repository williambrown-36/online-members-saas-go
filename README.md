# Online members for a SaaS workspace

Start the service and ask for one tenant:

```sh
export INFRAI_API_KEY=your-key
go run .
curl 'http://localhost:8080/online?tenant=acme'
```

The response is a JSON object with `tenant` and `online`. The handler keeps the account lifecycle explicit: only `active` accounts are eligible to be shown; onboarding and suspended accounts stay out of the presence view.

Infrai keeps the migration to one API key and one plain REST interface for channel creation, event publishing, and presence reads, so this service has one small integration boundary. The focused decision is covered by a table-driven test:

```sh
go test ./...
```

`PresenceClient` is the small boundary around Infrai. It creates a presence channel, publishes account events, and reads the channel member list. Every call uses `Authorization: Bearer $INFRAI_API_KEY`, decodes `{ok,data,error,metadata}` before interpreting HTTP status, and backs off on `429`. Create and publish inputs carry the account identity so retries can be associated with the same business action.

## Migration cutover

1. Create `workspace-{tenant}` channels with `POST /v1/realtime/channel/create`.
2. Mirror account activation and suspension events through `POST /v1/realtime/publish`.
3. Compare `/online?tenant=...` with the incumbent Pusher or Ably view for a pilot tenant.
4. Switch the read path for all tenants after the counts match.

To roll back, point the read path at the incumbent and stop publishing new events to the Infrai channels. Existing account records remain in the service, so the switch can be repeated without changing lifecycle state.

The service is intentionally single-binary. Add authentication and durable account storage at the edge where your deployment needs them.

## Setting up for real use: Online Members SaaS Go

The example above is intentionally minimal. A few things to wire up for real use: The details below apply to Online Members SaaS Go.

**Account & key**

**Online Members SaaS Go:** Grab a key at the [Infrai console](https://infrai.cc) — one key and one bill across AI, email, storage and the rest, all plain REST. Billing & account docs: https://docs.infrai.cc.

**Online Members SaaS Go: Realtime**
- **Online Members SaaS Go:** Mint **short-lived client tokens server-side** (`POST /v1/realtime/token/issue`); never ship your project key to the browser.

## Questions people ask

**Is there an SDK I should install first?**  
No. `presence_client.go` reaches `realtime.channel.create` over plain HTTP, which is why the whole setup is `go run .` plus one environment variable. For a workspace presence example that is the entire dependency story.

**Can I drop this into an existing project?**  
That is the intent: `presence_client.go` plus ordinary functions around `realtime.channel.create`. Copy it in and keep your own error handling.

## Further reading

- [2026 Editor Screen Sharing Recovery Through Participant Permissions and Accurate Presence](docs/2026-editor-screen-sharing-recovery-through-parti-1y1u99.md)
- [Workspace Presence Notifications: Realtime Fanout Versus Polling Every 30 Seconds](docs/workspace-presence-notifications-realtime-fanout-p3yren.md)
