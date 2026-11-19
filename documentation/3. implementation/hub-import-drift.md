# Hub import drift

What stands between this repository and the hub's copy of the AI module (`projects/hub-steward/code/wakala-api/modules/ai`) before the hub imports this repository in place of the copy. Read on 2026-11-19 with `scripts/hub-copy-diff.sh` (how it works: [hub-copy-diff.md](hub-copy-diff.md)) and by reading the hub's wiring around the module.

## Result

The hub copy holds nothing this repository lacks. The script reports no `Only in hub` line, and the hub's last commit that touched the folder (`98579506`, the second half of the composed and decomposed names) is the last one carried over here. This repository is the union of both sides already, so no hub file or change needed moving.

## Files and behaviour

| Item | Side | Disposition |
|---|---|---|
| Every `*.go` and `*.json` file of the hub copy (65 files, `routes` included) | Both | Identical to the file here once the import paths are rewritten and comments and layout are ignored, bar the four rows below. Nothing to merge. |
| `connection_test` usage kind: `KindConnectionTest` and `UsageKinds` in `models/usage_day.go`, the kind description in `ai.blueprint.json`, the kind list in `ai.operations.json` | Only here | Kept. A working Test connection click counts as one `connection_test` request in the usage breakdown. The hub takes it with the import. |
| `recordConnectionTest`, the token fields of `ProbeResult` and `testRecord`, and the usage write on a working test in `probe.go` | Only here | Kept. Same change as the row above. |
| `mcp` package | Only here | Kept. The standalone module's own tool surface; the hub builds its tools in its HTTP layer and never carried it. |
| `spec/examples` | Only here | Kept. The domain-neutrality fixtures. |
| Test files of the root package and of `routes` (57 files not in the hub copy) | Only here | Kept. They test code that is identical on both sides. |
| `scripts/` and `cmd/ddl` | Only here | Kept. Not part of what the hub imports. |

## Behaviour conflicts

None. No operation behaves differently on the two sides except the `connection_test` kind above, which only adds a value; the hub copy has no competing behaviour for it. Nothing is an owner question.

## Pinned counts

None changed. The route table, the tool list and the blueprint objects are the same size on both sides; the `connection_test` change edits two descriptions and adds one allowed value of the usage kind.

## Hub wiring that is not part of the module

These stay in the hub and are not moved here. They use the module through its exported surface, which this repository already exports unchanged.

| Where in the hub | What it does |
|---|---|
| `internal/api/http/ai_routes.go` | Mounts the module's route table under `/instances/{instanceID}`, resolves the caller's agency role, applies the agency permission check and the agent refusal sentences. |
| `internal/api/http/ai_chat_stamp.go` | Stamps `kind` and `person` onto a chat request and picks the caller for the module's `Mount`. |
| `internal/api/http/ai_manager.go`, `ai_parts.go`, `ai_gateway.go` | Open one manager for each agency through a bounded cache, provision the tables for the agency's table slug, and supply the owner check, the master key and the agency role instructions the module asks its host for. |
| `internal/api/http/ai_base_policy.go` | The guarded HTTP client and prober that refuse internal addresses when an account's address is checked. |
| `internal/api/http/mcp_tools_ai.go`, `mcp_visible.go` | Builds the AI MCP tools from the module's operations and hides the tools a caller's permissions do not cover. |
| `modules/agency/models/permissions_catalog.json` | The permission catalogue entries for the AI actions. |
| `internal/testruns`, `internal/reviewruns`, `internal/agencies` | Callers of the module's usage, role and account methods for test runs, reviews and token budgets. |
| Hub tests under `internal/api/http` that name the AI actions | Gate and sweep tests of the hub's HTTP layer. |

## What the hub needs from this side before it imports

- A tag of this repository, and a tag of `mwanachama-backend-shared`: this repository requires `mwanachama-backend-shared` and its `go.mod` points it at `../mwanachama-backend-shared` with a `replace`, which only resolves beside the other sibling and has to be replaced by the tag before a clone elsewhere builds.
- The hub's own `modules/shared` keeps serving the modules that stay in the hub; the AI module then reads `mwanachama-backend-shared` instead. The hub's console already lists `connection_test` among the usage kinds, so the console needs no change.
