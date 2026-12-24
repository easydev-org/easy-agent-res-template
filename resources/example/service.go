package example

import (
	"context"
	"strings"

	"github.com/easydev-org/easy-agent-core/arp"
)

const (
	ServiceID = "example-res"
	ItemType  = "example.item"
)

// Service wires the ARP manifest/methods to a Backend.
type Service struct {
	be  Backend
	svc *arp.Service
}

func New(be Backend) *Service {
	if be == nil {
		be = NewFake()
	}
	s := &Service{be: be}
	svc := arp.New(ServiceID, "1.0.0")
	svc.Description = "Example resource service (template)."
	svc.Resource(arp.ResourceType{Type: ItemType, Stateful: true,
		Description: "An example item. Resource id: example.item/<name> (or example.item/<name>#<scope> per-agent role binding)."})
	svc.Roles(ItemType, map[string]arp.Role{
		"maintainer": {Level: 30, Description: "full control: write, delete, watch all events"},
		"developer":  {Level: 20, Description: "covers watcher; read/write own items, watch own-object events"},
		"watcher":    {Level: 10, Description: "read-only; watches item changes"},
	})
	svc.WithUI(ItemType, arp.UI{Base: "/res-ui/" + ServiceID + "/1.0.0/", Version: "1.0.0", Detail: "example/item-panel", Height: 220})

	s.svc = svc
	s.register()
	return s
}

func (s *Service) ARP() *arp.Service { return s.svc }

func itemID(rid string) string {
	rest := strings.TrimPrefix(rid, ItemType+"/")
	if i := strings.Index(rest, "#"); i >= 0 {
		rest = rest[:i]
	}
	return rest
}

// Args types: schema generated from validate tags.
type EmptyArgs struct{}
type GetArgs struct{}
type PutArgs struct {
	Text string `json:"text" validate:"required,minlen=1,maxlen=4000,desc=item text"`
}
type WatchAddArgs struct {
	Events []string `json:"events" validate:"required,minitems=1"`
}
type WatchRemoveArgs struct {
	Events []string `json:"events" validate:"required,minitems=1"`
}

func (s *Service) register() {
	svc := s.svc

	arp.TypedMethod(svc, ItemType, arp.Method{MethodID: "get_item", Effect: "read", RequiredScope: "item:read", RequiredRole: "watcher",
		TimeoutMS: 5000, Description: "Get this item.", UI: &arp.UI{Card: "example/item-card", Height: 140}},
		func(ctx *arp.Ctx, a GetArgs) (any, *arp.Error) {
			it, err := s.be.GetItem(itemID(ctx.Resource))
			if err != nil {
				return nil, arp.NewError(arp.ErrNotFound, err.Error(), map[string]any{"resource_id": ctx.Resource})
			}
			return map[string]any{"item": it, "role": ctx.Role}, nil
		})

	arp.TypedMethod(svc, ItemType, arp.Method{MethodID: "put_item", Effect: "write", RequiredScope: "item:write", RequiredRole: "developer",
		TimeoutMS: 5000, Description: "Write this item's text (developer own item / maintainer)."},
		func(ctx *arp.Ctx, a PutArgs) (any, *arp.Error) {
			it, err := s.be.PutItem(itemID(ctx.Resource), a.Text)
			if err != nil {
				return nil, arp.NewError(arp.ErrInternal, err.Error(), nil)
			}
			return map[string]any{"item": it}, nil
		})

	arp.TypedMethod(svc, ItemType, arp.Method{MethodID: "list_items", Effect: "read", RequiredScope: "item:read", RequiredRole: "watcher",
		Description: "List items (maintainer); developer sees the current item only."},
		func(ctx *arp.Ctx, a EmptyArgs) (any, *arp.Error) {
			if ctx.Role != "maintainer" {
				it, err := s.be.GetItem(itemID(ctx.Resource))
				if err != nil {
					return nil, arp.NewError(arp.ErrNotFound, err.Error(), nil)
				}
				return map[string]any{"items": []Item{it}}, nil
			}
			items, err := s.be.ListItems()
			if err != nil {
				return nil, arp.NewError(arp.ErrInternal, err.Error(), nil)
			}
			return map[string]any{"items": items}, nil
		})

	// Subscriptions are stored per resource_id; role whitelist enforced.
	arp.TypedMethod(svc, ItemType, arp.Method{MethodID: "watch_add", Effect: "write", RequiredScope: "item:read", RequiredRole: "watcher",
		Description: "Subscribe this resource to event types (role whitelist)."},
		func(ctx *arp.Ctx, a WatchAddArgs) (any, *arp.Error) {
			allow := map[string]map[string]bool{
				"watcher":    {"item_updated": true},
				"developer":  {"item_updated": true, "own_item_changed": true},
				"maintainer": {"item_updated": true, "own_item_changed": true, "item_deleted": true},
			}
			w := allow[ctx.Role]
			for _, ev := range a.Events {
				if w == nil || !w[ev] {
					return nil, arp.NewError(arp.ErrForbidden, "event not allowed for role "+ctx.Role,
						map[string]any{"reason": "event_not_allowed_for_role", "event": ev})
				}
			}
			return map[string]any{"events": a.Events, "role": ctx.Role}, nil
		})

	arp.TypedMethod(svc, ItemType, arp.Method{MethodID: "watch_list", Effect: "read", RequiredScope: "item:read", RequiredRole: "watcher",
		Description: "List subscriptions of this resource."},
		func(ctx *arp.Ctx, a EmptyArgs) (any, *arp.Error) {
			return map[string]any{"events": []string{}}, nil
		})

	// Provisioning: validate the resource exists; the SDK remembers resource_id → role.
	arp.Provision(svc, ItemType, func(ctx *arp.Ctx, a arp.ProvisionArgs) (arp.ProvisionResult, *arp.Error) {
		return arp.ProvisionResult{OK: true, ResourceID: a.ResourceID,
			Details: map[string]any{"item": itemID(a.ResourceID), "role": a.Role}}, nil
	})
	arp.Deprovision(svc, ItemType, func(ctx *arp.Ctx, a arp.ProvisionArgs) *arp.Error { return nil })
}

// EmitItemUpdated shows how to push an event: no target agents are set; the core
// routes by resource_id grants. Wire it into your poller/websocket callback.
func EmitItemUpdated(ctx context.Context, srv *arp.Server, resourceID, rev string) error {
	return srv.NotifyEvent(ctx, ItemType, resourceID, "item_updated", map[string]any{"resource_id": resourceID, "rev": rev})
}
