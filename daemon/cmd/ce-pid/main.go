// ce-pid: Hotspot CE Pi daemon. Skeleton: serves the health endpoint while the MQTT reader,
// configuration writer, history, display and web app are built (see docs/estudo.md).
package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"runtime"
	"time"
)

var version = "dev"

func main() {
	addr := flag.String("listen", ":8080", "HTTP listen address")
	flag.Parse()
	start := time.Now()
	http.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"name": "ce-pid", "version": version, "arch": runtime.GOARCH,
			"uptime_s": int(time.Since(start).Seconds()),
		})
	})
	log.Printf("ce-pid %s listening on %s", version, *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}
