package dns

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestPublishDecisionUsesZoneIDAndUpsert(t *testing.T) {
	os.Setenv("INFRAI_API_KEY", "test-key")
	defer os.Unsetenv("INFRAI_API_KEY")
	var method, path string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true,"data":{"zone_id":"zone-7"},"error":null,"metadata":{}}`))
	}))
	defer server.Close()
	c, err := NewClient(server.Client())
	if err != nil {
		t.Fatal(err)
	}
	c.baseURL = server.URL
	if _, err := c.RecordUpsert(context.Background(), Record{ZoneID: "zone-7", RecordType: "TXT", Name: "_release", Content: "build-42"}); err != nil {
		t.Fatal(err)
	}
	if method != http.MethodPut || path != "/v1/dns/record/upsert" {
		t.Fatalf("got %s %s", method, path)
	}
}
