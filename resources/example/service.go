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
	svc := arp.New(ServiceID, "0.0.1")
	svc.Description = "Example resource service (template)."
	svc.Descriptions = arp.L("Example resource service (template).", "示例资源服务（模板）。")
	svc.Resource(arp.ResourceType{Type: ItemType, Stateful: true,
		Description:  "An example item. Resource id: example.item/<name> (or example.item/<name>#<scope> per-agent role binding).",
		Descriptions: arp.L("An example item. Resource id: example.item/<name> (or example.item/<name>#<scope> per-agent role binding).", "示例条目。资源 ID：example.item/<name>（或 example.item/<name>#<scope> 按 agent 绑定角色）。")})
	svc.Roles(ItemType, map[string]arp.Role{
		"maintainer": {Level: 30, Description: "full control: write, delete, watch all events",
			Descriptions: arp.L("full control: write, delete, watch all events", "完全控制：写入、删除、订阅所有事件")},
		"developer": {Level: 20, Description: "covers watcher; read/write own items, watch own-object events",
			Descriptions: arp.L("covers watcher; read/write own items, watch own-object events", "包含 watcher 权限；读写自己的条目、订阅本对象事件")},
		"watcher": {Level: 10, Description: "read-only; watches item changes",
			Descriptions: arp.L("read-only; watches item changes", "只读；订阅条目变更事件")},
	})
	svc.WithUI(ItemType, arp.UI{Base: "/res-ui/" + ServiceID + "/0.0.1/", Version: "0.0.1", Detail: "example/item-panel", Height: 220})

	svc.Messages(map[string]arp.L10n{
		"example.event_not_allowed": arp.L("event not allowed for role %s", "角色 %s 不允许订阅该事件"),
	})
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
	Text string `json:"text" validate:"required,minlen=1,maxlen=4000,desc=item text,desc_zh=条目文本"`
}
type WatchAddArgs struct {
	Events []string `json:"events" validate:"required,minitems=1"`
}
type WatchRemoveArgs struct {
	Events []string `json:"events" validate:"required,minitems=1"`
}

func (s *Service) register() {
	svc := s.svc

	arp.TypedMethod(svc, ItemType, arp.Method{MethodID: "get-item", Effect: "read", RequiredScope: "item:read", RequiredRole: "watcher",
		TimeoutMS: 5000, Description: "Get this item.",
		Descriptions: arp.L("Get this item.", "获取此条目。"),
		UI:           &arp.UI{Card: "example/item-card", Height: 140}},
		func(ctx *arp.Ctx, a GetArgs) (any, *arp.Error) {
			it, err := s.be.GetItem(itemID(ctx.Resource))
			if err != nil {
				return nil, arp.NewError(arp.ErrNotFound, err.Error(), map[string]any{"resource_id": ctx.Resource})
			}
			return map[string]any{"item": it, "role": ctx.Role}, nil
		})

	arp.TypedMethod(svc, ItemType, arp.Method{MethodID: "put-item", Effect: "write", RequiredScope: "item:write", RequiredRole: "developer",
		TimeoutMS: 5000, Description: "Write this item's text (developer own item / maintainer).",
		Descriptions: arp.L("Write this item's text (developer own item / maintainer).", "写入此条目的文本（developer 写自己的条目 / maintainer 可写任意）。")},
		func(ctx *arp.Ctx, a PutArgs) (any, *arp.Error) {
			it, err := s.be.PutItem(itemID(ctx.Resource), a.Text)
			if err != nil {
				return nil, arp.NewError(arp.ErrInternal, err.Error(), nil)
			}
			return map[string]any{"item": it}, nil
		})

	arp.TypedMethod(svc, ItemType, arp.Method{MethodID: "list-items", Effect: "read", RequiredScope: "item:read", RequiredRole: "watcher",
		Description:  "List items (maintainer); developer sees the current item only.",
		Descriptions: arp.L("List items (maintainer); developer sees the current item only.", "列出条目（maintainer）；developer 只能看到当前条目。")},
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
	arp.TypedMethod(svc, ItemType, arp.Method{MethodID: "watch-add", Effect: "write", RequiredScope: "item:read", RequiredRole: "watcher",
		Description:  "Subscribe this resource to event types (role whitelist).",
		Descriptions: arp.L("Subscribe this resource to event types (role whitelist).", "订阅此资源的事件类型（按角色白名单）。")},
		func(ctx *arp.Ctx, a WatchAddArgs) (any, *arp.Error) {
			allow := map[string]map[string]bool{
				"watcher":    {"item_updated": true},
				"developer":  {"item_updated": true, "own_item_changed": true},
				"maintainer": {"item_updated": true, "own_item_changed": true, "item_deleted": true},
			}
			w := allow[ctx.Role]
			for _, ev := range a.Events {
				if w == nil || !w[ev] {
					return nil, arp.NewError(arp.ErrForbidden, ctx.T("example.event_not_allowed", ctx.Role),
						map[string]any{"reason": "event_not_allowed_for_role", "event": ev})
				}
			}
			return map[string]any{"events": a.Events, "role": ctx.Role}, nil
		})

	arp.TypedMethod(svc, ItemType, arp.Method{MethodID: "watch-list", Effect: "read", RequiredScope: "item:read", RequiredRole: "watcher",
		Description:  "List subscriptions of this resource.",
		Descriptions: arp.L("List subscriptions of this resource.", "列出此资源的订阅。")},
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
