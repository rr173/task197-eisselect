package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"task197-eisselect/internal/httpapi"
	"task197-eisselect/internal/model"
	"task197-eisselect/internal/service"
	"task197-eisselect/internal/store"
)

func TestBug03_ConcurrentDatasetUploadsConvergeToOneRecord(t *testing.T) {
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
	payload, _ := json.Marshal(model.CreateDatasetRequest{
		Name: "same-spectrum", Temperature: 25, SoC: 80,
		Points: []model.Point{{FrequencyHz: 1, Real: 10, Imag: -1}, {FrequencyHz: 2, Real: 11, Imag: -2}},
	})
	const workers = 20
	ids := make(chan int64, workers)
	errs := make(chan string, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodPost, "/api/datasets", bytes.NewReader(payload))
			resp := httptest.NewRecorder()
			h.ServeHTTP(resp, req)
			if resp.Code != http.StatusCreated && resp.Code != http.StatusOK {
				errs <- resp.Body.String()
				return
			}
			var ds model.Dataset
			if err := json.NewDecoder(resp.Body).Decode(&ds); err != nil {
				errs <- err.Error()
				return
			}
			ids <- ds.ID
		}()
	}
	wg.Wait()
	close(ids)
	close(errs)
	for msg := range errs {
		t.Fatalf("concurrent upload failed: %s", msg)
	}
	var first int64
	count := 0
	for id := range ids {
		if count == 0 {
			first = id
		} else if id != first {
			t.Fatalf("uploads converged to different dataset IDs: first=%d current=%d", first, id)
		}
		count++
	}
	if count != workers {
		t.Fatalf("successful uploads=%d, want %d", count, workers)
	}
	list, err := app.ListDatasets()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("stored datasets=%d, want 1", len(list))
	}
}
