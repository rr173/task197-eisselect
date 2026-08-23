package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"task197-eisselect/internal/service"
	"task197-eisselect/internal/store"
)

func TestHandlerHealthAndVersionRoutes(t *testing.T) {
	st, err := store.Open("")
	if err != nil {
		t.Fatalf("open test store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	app, err := service.NewApp(st)
	if err != nil {
		t.Fatalf("create app: %v", err)
	}
	handler := New(app).Handler()

	for _, tc := range []struct {
		path string
		want int
	}{
		{path: "/api/health", want: http.StatusOK},
		{path: "/api/version", want: http.StatusOK},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		resp := httptest.NewRecorder()
		handler.ServeHTTP(resp, req)
		if resp.Code != tc.want {
			t.Fatalf("GET %s status = %d, want %d", tc.path, resp.Code, tc.want)
		}
		if got := resp.Header().Get("Content-Type"); got == "" {
			t.Fatalf("GET %s missing content type", tc.path)
		}
	}
}
