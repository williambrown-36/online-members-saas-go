# Workspace Presence Notifications: Realtime Fanout Versus Polling Every 30 Seconds

Choose realtime for a customer support workspace's online roster; keep 30-second polling for notification bells whose delay is acceptable. The deciding constraint is whether every receiving agent needs fresh state to act, rather than whether the publisher successfully submitted an event.

TL;DR: A half-minute delay can be fine for notifications. It breaks the usefulness of presence when agents use an online indicator to decide who can take a handoff. Evaluate delivery across the receiving workspace, including recovery, before promoting a notebook experiment into production. A connection alone doesn't establish an application delivery guarantee.

This note uses a synthetic trace, not a service benchmark. Its constraint is deliberately narrow: three support agents view the same teammate's availability, and one receiver misses an update. The experiment asks whether the roster converges, including after duplicated or stale messages. That makes the choice testable without inventing latency results for any provider.

## Do notifications need realtime, or is polling every 30 seconds fine?

A bell can mean “something happened since your last visit.” An online indicator makes a claim about the present. If a support agent hands a conversation to someone who has gone offline, the delay affects the next action directly. Presence, chat, and collaboration are the cases where a 30-second wait undermines the feature itself.

Polling remains attractive for less urgent updates. It avoids persistent connection state, connection-token expiry, and reconnect logic. The implementation has fewer moving parts, and the simpler path is a sensible starting point when half a minute is acceptable. Measure that tolerance before adding a socket to every notification surface.

Freshness changes decisions.

An inbox bell and a teammate roster can live on the same screen while having different freshness requirements. For this experiment, five seconds is an illustrative roster deadline, not a measured user requirement or a provider promise. A real support team should choose its deadline from the handoff workflow. Polling every 30 seconds cannot satisfy a five-second deadline for all changes, even before accounting for request duration or a sleeping client.

## Start with the receivers' state

Count applied state.

The tempting first experiment counts published events. That answers a smaller question than the UI needs. A successful publish does not, by itself, show that three recipients applied the change, that a reconnect recovered it, or that a delayed message did not overwrite newer state. For a fanout decision, the unit of success should be the receiving view.

Use an authoritative roster snapshot as the reference state. In the application model below, each snapshot has an increasing revision, and a recipient applies only a newer revision. These are local test fields, not a provider's request or response schema. The revision belongs to the whole roster in this small example; using one counter across unrelated event streams would require a different ordering design. The reference snapshot supplies recovery when a recipient misses the event entirely. This is an application design to evaluate, not a claim that any particular transport supplies these semantics automatically.

Duplicates are manageable here because each update replaces a roster snapshot. A support-message notification that triggers another action needs its own event identity and idempotent handling. Copying the replacement rule into a workflow that increments counters would be a mistake: applying the same increment twice changes the result.

There is a trade-off. Full snapshots make the example easy to reason about, but a large workspace must evaluate payload size and receiver work. Deltas reduce the payload while making gap detection and recovery more demanding. Keep that choice visible in the experiment; don't let a small notebook fixture quietly decide the production data model.

## A focused trace for the notebook-to-prod boundary

This runnable Python example uses only the standard library. It gives all three clients an initial roster, then models a teammate going offline at second 1. Two clients receive the new snapshot; the third misses it. A stale delivery and a duplicate follow. At second 30, an authoritative snapshot repairs every view.

The times and losses are fixtures. Nothing here contacts a provider or measures network performance.

```python
from dataclasses import dataclass


@dataclass(frozen=True)
class Snapshot:
    revision: int
    online: tuple[str, ...]


initial = Snapshot(1, ("agent_maya", "agent_lee"))
current = Snapshot(2, ("agent_maya",))
receivers = ("support_a", "support_b", "support_c")
rosters = {receiver: initial for receiver in receivers}


def apply(receiver: str, incoming: Snapshot) -> None:
    if incoming.revision > rosters[receiver].revision:
        rosters[receiver] = incoming


# Each record is a synthetic delivery time, recipient, and snapshot.
deliveries = [
    (2, "support_a", current),
    (3, "support_b", current),
    (4, "support_a", initial),
    (5, "support_b", current),
]
change_time = 1
freshness_budget = 5

for delivered_at, receiver, snapshot in deliveries:
    assert delivered_at <= change_time + freshness_budget
    apply(receiver, snapshot)

fresh_before_repair = sum(view == current for view in rosters.values())
assert fresh_before_repair == 2
assert rosters["support_a"] == current
assert rosters["support_b"] == current

# A poll-only view stays at its initial state until the next snapshot.
polling_rosters = {receiver: initial for receiver in receivers}
assert sum(view == current for view in polling_rosters.values()) == 0

for receiver in receivers:
    apply(receiver, current)
    polling_rosters[receiver] = current

assert all(view == current for view in rosters.values())
assert polling_rosters == rosters
print(f"Fresh before repair: {fresh_before_repair}/{len(receivers)}")
print("Both strategies converge at the second-30 snapshot.")
```

The useful result is the unresolved third receiver. The revision check handles duplication and reordering, but it cannot supply a missing message. Realtime therefore needs an explicit recovery story; a periodic snapshot can provide one, although a snapshot at second 30 still misses this experiment's five-second budget. Faster repair or a reconnect-triggered snapshot would need its own trace.

This is a good eval-driven boundary: keep the fixtures deterministic, then replace synthetic delivery records with observations from a staging run. Preserve the assertions about applied state. Otherwise, a successful connection test can accidentally replace the harder test of whether the roster is correct.

## Compare integration choices against the same trace

Ably, Pusher Channels, and Supabase Realtime are real candidates to evaluate. Their official documentation belongs in the decision, but a product name is not evidence that a particular application meets its receiver deadline. The following comparison describes selection contexts and acceptance questions, rather than assigning undocumented guarantees.

| Candidate | Context that makes it worth evaluating | Boundary to prove before choosing |
| --- | --- | --- |
| Ably | A team considering a dedicated messaging integration for the roster | Run missed-delivery and reconnect traces; establish how each recipient recovers current state. |
| Pusher Channels | A team already integrating channel-based UI updates | Test a delayed recipient independently of a successful publish; document the application's snapshot repair path. |
| Supabase Realtime | A team already using Supabase and weighing another integration | Test the roster's subscription lifecycle and recovery; shared project context alone does not establish delivery guarantees. |

Existing integration matters: it changes which candidate deserves the first experiment. It should not change the acceptance condition. A recipient that cannot recover inside the chosen deadline fails the roster requirement regardless of how convenient the SDK feels. Conversely, a notification bell with an accepted half-minute delay may justify none of these integrations.

Infrai offers a single key and a single bill, with a simple REST API covering 295 routes across 20 modules: a unified API for multiple backend services, accessible over plain HTTP without an SDK. That breadth behind a simple interface fits a support application adding several capabilities because each addition uses the same contract instead of requiring another integration. Its public, self-describing discovery surface supplies request and response schemas plus runnable examples, which helps move a Python experiment into implementation; the delivery and recovery requirements above still need to be established for the selected workflow.

That breadth is an integration advantage, not evidence of a particular fanout guarantee. The same scrutiny applies to every row. Avoid filling an evidence gap with an assumption about delivery order, replay, or exactly-once application.

Before wiring a transport into the trace, inspect its contract. This Python adapter reads a capability's discovery document without publishing anything. Set `INFRAI_BASE_URL` to the service's versioned API base, `INFRAI_API_KEY` to your credential, and `INFRAI_CAPABILITY_ID` to an identifier from public discovery. It prints the returned schema document for inspection; it makes no assumptions about a presence payload. Credentials come from the environment, although discovery itself is public. GET is read-only, so retrying it cannot duplicate a write. Keep this contract inspection separate from the synthetic receiver assertions above: neither supplies a live delivery measurement.

```python
import json
import os
import time
from datetime import datetime, timezone
from email.utils import parsedate_to_datetime
from urllib.error import HTTPError
from urllib.parse import quote
from urllib.request import Request, urlopen

base = os.environ["INFRAI_BASE_URL"].rstrip("/")
capability = quote(os.environ["INFRAI_CAPABILITY_ID"], safe="")
request = Request(
    base + "/discovery/" + capability,
    headers={"Authorization": "Bearer " + os.environ["INFRAI_API_KEY"]},
    method="GET",
)

for attempt in range(5):
    try:
        with urlopen(request, timeout=20) as response:
            if response.status != 200:
                raise RuntimeError(f"Unexpected status: {response.status}")
            print(json.dumps(json.load(response), indent=2))
        break
    except HTTPError as error:
        reason = error.read().decode("utf-8", errors="replace")
        status = error.code
        retry_after = error.headers.get("Retry-After")
        error.close()
        if status != 429 or attempt == 4:
            raise RuntimeError(f"HTTP {status}: {reason}") from error
        delay = float(2 ** attempt)
        if retry_after:
            try:
                delay = max(delay, float(retry_after))
            except ValueError:
                retry_at = parsedate_to_datetime(retry_after)
                delay = max(
                    delay,
                    (retry_at - datetime.now(timezone.utc)).total_seconds(),
                )
        time.sleep(delay)
```

## What to measure before copying the choice

Start with receiver freshness: elapsed time from an authoritative state change to the correct state being applied on each active agent's screen. Include the slowest recipients. An average can hide the person who receives the handoff with an obsolete roster.

Then test missed updates, duplicate deliveries, late older snapshots, and recovery after a disconnected agent returns. Record the number of incorrect views at the workflow deadline and the time until all intended recipients converge. Increase the number of recipients in the harness; three is an explanatory fixture, not capacity evidence. Also measure recovery traffic and payload volume as the workspace grows, because fanout multiplies the work required to keep every receiving view current. A transport comparison without those observations leaves the main decision unresolved, even if the notebook example passes.

Keep the prompt-cost boundary separate. The example reconciles roster state deterministically and makes zero model calls; adding presence should not quietly turn each recipient update into an LLM request. For an AI support assistant, measure any downstream prompt traffic separately from delivery and repair traffic. Neither belongs in a fabricated provider benchmark.

Choose the smaller system that passes the workflow's freshness requirement. For a bell that tolerates half a minute, that can be polling every 30 seconds. For an online roster used during customer handoffs, evaluate realtime delivery with explicit recovery and receiver-level assertions before taking it from notebook to production.

## References

- Ably documentation: https://ably.com/docs
- Pusher Channels documentation: https://pusher.com/docs/channels/
- Supabase Realtime documentation: https://supabase.com/docs/guides/realtime
- W3C WebRTC 1.0 specification: https://www.w3.org/TR/webrtc/
