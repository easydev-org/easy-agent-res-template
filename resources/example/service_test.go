package example

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/easydev-org/easy-agent-core/arp"
)

func TestRolesAndValidation(t *testing.T) {
	svc := New(NewFake())
	rs := arp.NewMemoryRoleStore()
	ridW := ItemType + "/demo#w"
	ridD := ItemType + "/demo#d"
	ridM := ItemType + "/demo#m"
	rs.Set(ItemType, ridW, "watcher")
	rs.Set(ItemType, ridD, "developer")
	rs.Set(ItemType, ridM, "maintainer")
	srv := arp.NewLocalServer(svc.ARP(), arp.Options{RoleStore: rs}, nil)
	n := 0
	call := func(rid, method string, args any) arp.ResultPayload {
		raw, _ := json.Marshal(args)
		n++
		id := fmt.Sprintf("call_%s_%s_%d", rid, method, n)
		return srv.Dispatch(arp.Caller{}, id, ItemType, rid, method, raw, id, 3000)
	}
	// watcher: get ok, put forbidden
	if rp := call(ridW, "get_item", map[string]any{}); rp.OK {
		t.Fatal("item does not exist yet; expected error")
	}
	if rp := call(ridW, "put_item", map[string]any{"text": "x"}); rp.OK || rp.Error == nil || rp.Error.Code != arp.ErrForbidden {
		t.Fatalf("watcher put must be forbidden: %+v", rp.Error)
	}
	// developer: put ok, list gets only current item
	if rp := call(ridD, "put_item", map[string]any{"text": "hello"}); !rp.OK {
		t.Fatalf("developer put failed: %+v", rp.Error)
	}
	if rp := call(ridD, "get_item", map[string]any{}); !rp.OK {
		t.Fatalf("developer get failed: %+v", rp.Error)
	}
	// invalid args: missing text -> violations with path
	if rp := call(ridD, "put_item", map[string]any{"text": 123}); rp.OK || rp.Error == nil || rp.Error.Code != arp.ErrInvalidArgs {
		t.Fatalf("expected invalid_args, got %+v", rp.Error)
	}
	// role whitelist for watches
	if rp := call(ridW, "watch_add", map[string]any{"events": []string{"item_deleted"}}); rp.OK || rp.Error == nil || rp.Error.Code != arp.ErrForbidden {
		t.Fatalf("watcher cannot watch item_deleted: %+v", rp.Error)
	}
	if rp := call(ridW, "watch_add", map[string]any{"events": []string{"item_updated"}}); !rp.OK {
		t.Fatalf("watcher can watch item_updated: %+v", rp.Error)
	}
}
