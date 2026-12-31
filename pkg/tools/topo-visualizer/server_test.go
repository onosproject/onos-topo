// SPDX-FileCopyrightText: 2026-present Open Networking Foundation <info@opennetworking.org>
//
// SPDX-License-Identifier: Apache-2.0

package visualizer

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewHTTPServerTimeoutsAndRoutes(t *testing.T) {
	srv := NewServer(nil).newHTTPServer(":5152")
	if srv.Addr != ":5152" {
		t.Fatalf("expected Addr :5152, got %q", srv.Addr)
	}
	if srv.ReadHeaderTimeout != readHeaderTimeout {
		t.Fatalf("expected ReadHeaderTimeout %v, got %v", readHeaderTimeout, srv.ReadHeaderTimeout)
	}
	if srv.IdleTimeout != idleTimeout {
		t.Fatalf("expected IdleTimeout %v, got %v", idleTimeout, srv.IdleTimeout)
	}
	// /watch upgrades to a long-lived WebSocket, so ReadTimeout/WriteTimeout must remain unset.
	if srv.ReadTimeout != 0 || srv.WriteTimeout != 0 {
		t.Fatalf("expected ReadTimeout/WriteTimeout 0 for WebSocket compatibility, got %v/%v", srv.ReadTimeout, srv.WriteTimeout)
	}
	mux, ok := srv.Handler.(*http.ServeMux)
	if !ok {
		t.Fatalf("expected dedicated *http.ServeMux handler, got %T", srv.Handler)
	}
	if mux == http.DefaultServeMux {
		t.Fatal("expected dedicated ServeMux instead of http.DefaultServeMux")
	}
	for _, route := range []string{"/", "/watch"} {
		req := httptest.NewRequest(http.MethodGet, route, nil)
		_, pattern := mux.Handler(req)
		if pattern != route {
			t.Fatalf("expected route %q registered, got pattern %q", route, pattern)
		}
	}
}
