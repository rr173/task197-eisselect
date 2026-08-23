package httpapi_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"task197-eisselect/internal/httpapi"
	"task197-eisselect/internal/service"
	"task197-eisselect/internal/store"
)

func TestBug02_EmptyCollectionAPIsReturnArrays(t *testing.T) {
	st, err := store.Open("")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	app, err := service.NewApp(st)
	if err != nil {
		t.Fatal(err)
	}
	h := httpapi.New(app).Handler()
	for _, path := range []string{"/api/datasets", "/api/topologies", "/api/fits", "/api/conclusions"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		resp := httptest.NewRecorder()
		h.ServeHTTP(resp, req)
		body, _ := io.ReadAll(resp.Result().Body)
		if resp.Code != http.StatusOK {
			t.Fatalf("GET %s status=%d body=%s", path, resp.Code, body)
		}
		if strings.TrimSpace(string(body)) != "[]" {
			t.Fatalf("GET %s returned %q, want []", path, body)
		}
	}
}
