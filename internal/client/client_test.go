package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientMonitorCRUD(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer aod_test_key" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"Unauthorized"}`))
			return
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/monitors":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "id": 42})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/monitors/42":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"monitor": Monitor{
					ID:                  42,
					FriendlyName:        "Checkout API",
					TargetURL:           "https://api.example.com/health",
					MonitorType:         "http",
					IntervalSec:         60,
					TimeoutMs:           10000,
					HTTPMethod:          "GET",
					ExpectedStatusCodes: "200-299",
					CheckSSLErrors:      true,
					Status:              "up",
				},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/monitors":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"monitors": []Monitor{{ID: 42, FriendlyName: "Checkout API", TargetURL: "https://api.example.com/health", MonitorType: "http", Status: "up", IntervalSec: 60}},
			})
		case r.Method == http.MethodPatch && r.URL.Path == "/api/v1/monitors/42":
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
		case r.Method == http.MethodDelete && r.URL.Path == "/api/v1/monitors/42":
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := New(srv.URL, "aod_test_key")
	ctx := context.Background()

	id, err := c.CreateMonitor(ctx, CreateMonitorRequest{
		FriendlyName: "Checkout API",
		TargetURL:    "https://api.example.com/health",
		MonitorType:  "http",
		IntervalSec:  60,
	})
	if err != nil || id != 42 {
		t.Fatalf("CreateMonitor failed: id=%d err=%v", id, err)
	}

	mon, found, err := c.GetMonitor(ctx, 42)
	if err != nil || !found || mon.FriendlyName != "Checkout API" {
		t.Fatalf("GetMonitor failed: found=%v mon=%+v err=%v", found, mon, err)
	}

	list, err := c.ListMonitors(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("ListMonitors failed: len=%d err=%v", len(list), err)
	}

	newName := "Checkout API v2"
	if err := c.UpdateMonitor(ctx, 42, UpdateMonitorRequest{FriendlyName: &newName}); err != nil {
		t.Fatalf("UpdateMonitor failed: %v", err)
	}

	if err := c.DeleteMonitor(ctx, 42); err != nil {
		t.Fatalf("DeleteMonitor failed: %v", err)
	}

	_, found404, err := c.GetMonitor(ctx, 999)
	if err != nil || found404 {
		t.Fatalf("expected 404 to return found=false, err=nil; got found=%v err=%v", found404, err)
	}
}
