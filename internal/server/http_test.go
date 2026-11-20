package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// ai-generated: verifies that pprof is exposed only on a loopback stats listener.
func TestStatsPprofLoopbackOnly(t *testing.T) {
	tests := []struct {
		listen string
		pprof  int
	}{
		{"127.0.0.1:9464", http.StatusOK},
		{"[::1]:9464", http.StatusOK},
		{"0.0.0.0:9464", http.StatusNotFound},
		{"[::]:9464", http.StatusNotFound},
		{"bad", http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.listen, func(t *testing.T) {
			stats := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"ok":true}`))
			})
			handler := statsHTTPHandler(stats, tt.listen)

			statsRec := httptest.NewRecorder()
			handler.ServeHTTP(statsRec, httptest.NewRequest(http.MethodGet, "/stats", http.NoBody))
			if statsRec.Code != http.StatusOK || statsRec.Body.String() != `{"ok":true}` {
				t.Fatalf("stats response changed: code=%d body=%q", statsRec.Code, statsRec.Body.String())
			}

			paths := []string{"/debug/pprof/"}
			if tt.pprof == http.StatusOK {
				paths = append(paths, "/debug/pprof/heap", "/debug/pprof/goroutine?debug=1")
			}
			for _, path := range paths {
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, http.NoBody))
				if rec.Code != tt.pprof {
					t.Errorf("GET %s: code=%d, want %d", path, rec.Code, tt.pprof)
				}
			}
		})
	}
}
