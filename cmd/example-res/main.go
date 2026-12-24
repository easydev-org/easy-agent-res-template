// example-res is the template resource service: connects to NATS (ARP v1),
// publishes its manifest and serves typed methods. Dev backend is in-memory.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/easydev-org/easy-agent-core/arp"
	"github.com/easydev-org/easy-agent-res-template/resources/example"
	"github.com/nats-io/nats.go"
)

func main() {
	var (
		addr    = flag.String("addr", ":8092", "admin/debug HTTP address")
		natsURL = flag.String("nats", "nats://127.0.0.1:4222", "NATS URL")
		poll    = flag.Duration("poll", 2*time.Second, "poller interval (template: no-op example)")
		uiDir   = flag.String("ui-dir", "", "optional dir serving the UI bundle at /res-ui/example-res/1.0.0/")
	)
	flag.Parse()
	_ = poll
	svc := example.New(example.NewFake())
	nc, err := nats.Connect(*natsURL, nats.Name("arp:"+example.ServiceID))
	if err != nil {
		slog.Error("nats connect", "err", err)
		os.Exit(1)
	}
	srv := arp.NewServer(svc.ARP(), arp.Options{NATSConn: nc})
	go func() {
		mux := http.NewServeMux()
		mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "service": example.ServiceID})
		})
		if *uiDir != "" {
			fs := http.FileServer(http.Dir(*uiDir))
			mux.Handle("/res-ui/"+example.ServiceID+"/1.0.0/", http.StripPrefix("/res-ui/"+example.ServiceID+"/1.0.0/", fs))
		}
		slog.Info("admin listening", "addr", *addr)
		_ = http.ListenAndServe(*addr, mux)
	}()
	slog.Info("example-res starting", "nats", *natsURL)
	if err := srv.Run(context.Background()); err != nil {
		slog.Error("arp run", "err", err)
		os.Exit(1)
	}
}
