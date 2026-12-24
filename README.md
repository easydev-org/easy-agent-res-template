# easy-agent-res-template

Template for a **resource service** for [easy-agent-core](https://github.com/easydev-org/easy-agent-core).

A resource service talks only to **NATS (ARP v1)** and the **public file API**; it never
touches the core DB and never sees agent identities. It declares a manifest, handles typed
methods with strict argument validation, enforces the role carried by each `resource_id`
(remembered from provisioning), may emit events, and can ship an iframe UI bundle.

## Layout

```
cmd/example-res/main.go            entrypoint: NATS connection + arp.Server + admin HTTP
resources/example/backend.go       Backend interface + in-memory Fake (swap for the real API)
resources/example/service.go       arp.Service: resource type, roles, methods, provision
resources/example/service_test.go  rsdktest-free tests (arp local server) for roles/paths
resources/example/ui/index.html    card bundle (loaded in an iframe via manifest ui.base)
resources/example/ui/host-demo.html generic host slot demo
docs/RESOURCE_GUIDE.md             how to write a resource service (checklist)
```

## Quick start

```sh
# get easy-agent-core next to this repo (replace directive in go.mod)
git clone https://github.com/easydev-org/easy-agent-core ../easy-agent-core

# dev: core with embedded NATS on :4222
# (see easy-agent-core README) then:
go build -o example-res ./cmd/example-res
./example-res -nats nats://127.0.0.1:4222 -poll 2s -seed "demo/item:main:main"
```

The admin HTTP is for dev only (`/healthz`, `/v1/seed`, `/v1/mutate`, `/ui/`).
Grant the resource in the core with a role (`watcher` / `developer` / `maintainer`):

```sh
curl -X POST :8080/v1/grants -d '{"agent_id":"a1","resource_type":"example.item","resource_id":"example.item/demo/item#a1","role":"developer","scope":"item:write"}'
```

The provider remembers `resource_id → role` from the provision message sent when the grant is
created; every Invoke only needs `resource_type + resource_id + method + args`.

## Conventions

- Role is **carried by resource_id**; provider stores `resource_id → role`, no agent ids.
- Roles are hierarchical: `maintainer` (30) > `developer` (20) > `watcher` (10).
- Child resources (e.g. a created item/branch) are returned as `*_resource_id`;
  the core auto-grants them to the caller and provisions the role.
- Events carry **only `resource_id` + payload**; core routes them to Agents holding a grant
  for that resource id (or a scoped `#...` binding / parent maintainer grant).
- Strict typed args via `arp.TypedMethod[T]` with `validate:"..."` tags; invalid input
  returns `invalid_args` with per-field `violations` before the handler runs.
- `run_*` long-running methods poll internally and return `Result` when done.
