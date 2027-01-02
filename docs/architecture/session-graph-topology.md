# Session graph topology (confirmed vs observed)

The session graph (`SessionGraphWidget`) distinguishes link confidence for operators reviewing pivot chains.

## Link kinds

| Style | Meaning |
|-------|---------|
| **Green solid** | Direct check-in to a listener (confirmed). Edge label = listener name. |
| **Purple solid** | Pivot parent and child are both in the graph; `PivotParent` matches teamserver state (confirmed). |
| **Yellow dashed** | **Observed**: child has `PivotParent` set but parent node not loaded yet, **or** parent advertises `PivotLinks` before the child session exists (placeholder node). |
| **Red dash-dot** | Pivot disconnect reported by the agent (`GraphPivotNodeDisconnect`); child node grayed. |

No in-client legend — operators read link styles in the [v0.3 technical article](https://mugenframework.github.io/docs/v0.3/technical-article#session-graph-links).

## Edge labels

Each link shows a short text pill at the midpoint:

| Link | Label pattern |
|------|----------------|
| Direct | `<listener> [<protocol>]` (e.g. `frieren [HTTPS]`; protocol from `ListenerProtocol` wire field or listener table) |
| Pivot confirmed | `pivot · confirmed` |
| Pivot observed | `pivot · observed → <parent>` or `pivot · pending · <child>` |
| Pivot lost | `pivot · lost` (after agent disconnect event) |

Labels use a dark pill background so they stay readable on the graph.

## Wire fields

| Field | Source |
|-------|--------|
| `PivotParent` | Child → parent agent ID (teamserver `Agent.Pivots.Parent`) |
| `PivotLinks` | Comma-separated child IDs parent has linked (`Agent.Pivots.Links`) |

Client stores child IDs on `Util::SessionItem::PivotChildLinks`. `RefreshTopology()` reconciles placeholders when sessions arrive or parents appear.

## UI behaviour

- Previously, a missing pivot parent logged an error and left orphan nodes. Now the child hangs under **Main** with an observed edge until the parent session is present, then upgrades to a purple pivot edge.
- **ObservedAgent** placeholder nodes show a pending child ID when the teamserver knows a link but the child has not checked in (or is hidden from the table).

Implementation: `client/src/UserInterface/Widgets/SessionGraph.cc` (`EdgeTopology`, `RefreshTopology`).