package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"example.com/devtools-dns/dns"
)

type releaseRequest struct {
	ZoneID  string `json:"zone_id"`
	Content string `json:"content"`
}

func main() {
	client, err := dns.NewClient(nil)
	if err != nil {
		log.Fatal(err)
	}
	http.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK); w.Write([]byte("ok\n")) })
	http.HandleFunc("/release", releaseHandler(client))
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("dns admin listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

func releaseHandler(client *dns.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			http.Error(w, "method must be PUT", http.StatusMethodNotAllowed)
			return
		}
		if os.Getenv("ALLOW_DNS_WRITES") != "1" {
			http.Error(w, "DNS writes are disabled; set ALLOW_DNS_WRITES=1 to enable", http.StatusForbidden)
			return
		}
		var input releaseRequest
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.ZoneID == "" || input.Content == "" {
			http.Error(w, "zone_id and content are required", http.StatusBadRequest)
			return
		}
		result, err := client.RecordUpsert(context.Background(), dns.Record{ZoneID: input.ZoneID, RecordType: "TXT", Name: "_release", Content: input.Content, TTL: 300, Metadata: map[string]string{"event": "release"}})
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(result)
	}
}
