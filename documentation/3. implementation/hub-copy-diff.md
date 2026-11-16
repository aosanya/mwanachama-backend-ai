# Hub copy diff

`mwanachama-backend-ai` is the custodian of the AI module. The hub (`projects/hub-steward/code/wakala-api/modules/ai`) holds a copy made on 2026-11-04 and changed it afterwards. Every change made in that copy exists here (hub issue ISS-1 of the ai module, the AI half of ISS-105), so the two differ by the import path only, except where this repository is ahead of the hub.

## Command

```
scripts/hub-copy-diff.sh [path-to-hub-modules-ai]
```

The default path is `../projects/hub-steward/code/wakala-api/modules/ai`, relative to this repository's parent folder. The exit code is 1 when the trees differ, 0 when they do not. The script and `scripts/hubdiff` are the ones of `mwanachama-backend-git` (G78), with the module name changed.

## What it does

1. Copies the `*.go` and `*.json` files of this repository and of the hub folder into two temporary folders, leaving out `cmd/`, `documentation/`, `scripts/` and `.git/`.
2. Rewrites the hub's imports: `wakalaserver/modules/shared/` becomes `github.com/aosanya/mwanachama-backend-shared/` and `wakalaserver/modules/ai` becomes `github.com/aosanya/mwanachama-backend-ai`.
3. Runs every Go file on both sides through `scripts/hubdiff`, which parses it, drops all comments and prints it with `gofmt`, so comments and layout do not show as differences.
4. Runs `diff -r backend hub`.

## Result of 2026-11-16

Every difference left is this repository being ahead of the hub:

| Difference | Reason |
|---|---|
| `connection_test` usage kind in `models/usage_day.go`, `ai.blueprint.json`, `ai.operations.json`; `recordConnectionTest` and the token fields of `ProbeResult` and `testRecord` in `probe.go` | A working Test connection click counts as one `connection_test` request in the usage breakdown (commits a5e6342 and b11833d here). The hub has not taken it. |
| Only here: the `mcp` package and `spec/examples` | Part of the standalone module; the hub mounts the module through `routes` and never carried them. |
| Only here: the test files of this repository | The hub copy of 2026-11-04 was made with fewer tests; these test code that is identical in both. |

Nothing is `Only in hub`.

## The hub commits carried over

One commit here per hub commit, each naming the hub hash: 2c47a626, e12d5112, 926cdd4a, e8cbd7c4, 32165ee5, e60180b3, 78ae21df, 0bef42cd, c88bbb0d, 7e621ed3, e0632f17, cd42c031 and 98579506.

- The hub's `cd42c031` test fails until `98579506` uses the helper, so its test file landed with `98579506` here to keep every commit passing.
- The four cover-test commits and `e0632f17` were replayed before `7e621ed3`, because the hub's `gateway_person_limit_test.go` uses helpers from `gateway_cover_test.go`.
- This repository's own `routes/routes_test.go` route list and `spec/examples/research.ai.json` gained the assistant limits and usage routes and the `assistant_limits` fill, since the new role and operations would otherwise fail them.
