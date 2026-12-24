# Writing a resource service (checklist)

1. **Pick a service id + resource types** (e.g. `example-res`, `example.item`).
   Manifest: `arp.New(serviceID, interfaceVersion)` → `Resource(...)` → `Roles(...)`.
2. **Resource id carries the role.** Convention: `<type>/<instance>` and, when one instance is
   shared by several Agents with different roles, per-agent bindings `<type>/<instance>#<scope>`.
   The provider never sees agent ids; it stores `resource_id → role` via `RoleStore`
   (filled automatically from `provision` messages, removed on `deprovision`).
3. **Methods**: declare `RequiredRole`, `RequiredScope`, `Effect`, `TimeoutMS`, `UI`.
   Use `arp.TypedMethod[T]` with a Go struct + `validate:"required,min=1,max=...,enum=a|b"` tags;
   the schema is generated and used both in the manifest and for strict validation.
4. **Roles** (example): `watcher` read-only + event subscription; `developer` covers watcher
   plus write own objects; `maintainer` everything except destructive rules you want to forbid.
   A role check failure returns `forbidden{details:{denied_by:"resource", required_role, actual_role}}`.
5. **Provisioning**: register `arp.Provision(svc, rt, fn)` (and `Deprovision`) to validate the
   resource exists and record any provider-side state. No agent identity is sent.
6. **Child resources**: return `{ "<x>_resource_id": "type/owner/name/..." }` from a create
   method; the core grants it to the caller and sends provision with the role.
7. **Events**: publish `Event{resource_type, resource_id, event_type, payload}` from your
   poller (`SetNotifier` + `srv.NotifyEvent`); no target agents. Per-agent subscriptions are
   stored by `resource_id` (`watch_add/watch_remove/watch_list`, role-whitelisted).
   If no webhooks: poll with ETag/If-None-Match; baseline first, emit only diffs.
8. **UI**: manifest `ui.base="/res-ui/<service>/<version>/"`, `ui.card` / `ui.detail` per
   method/type; serve the bundle at that path (`host-demo.html` shows the iframe slot:
   `card-data` postMessage, `card-height`, `card-ready`). No UI is required — host falls back
   to a JSON card.
9. **Tests**: build the same `arp.Service`, wrap in `arp.NewLocalServer(svc, Options{RoleStore: rs}, nil)`,
   call `Dispatch(Caller{}, callID, rt, rid, method, args, key, deadline)`; assert roles,
   validation violations, idempotency, and provision/branch-resource flows.
10. **Files**: shared public file service (`arp.FileClient`): upload → `file_code`, download
    by code; never put large bytes in messages (inline limit 256KB).
