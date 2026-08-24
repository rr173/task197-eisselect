package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"task197-eisselect/internal/fitting"
	"task197-eisselect/internal/model"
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

// TestBug03_ConcurrentDatasetUploadsConvergeToOneRecord 验证：并发上传完全
// 相同的阻抗谱时，所有请求都应成功（HTTP 2xx）且收敛到同一条数据集，
// 而非因哈希唯一约束冲突而部分失败。
//
// 修复前，service.App.CreateDataset / store.Store.CreateDataset /
// httpapi.handleCreateDataset 各自维护一个包级可变变量（lastDataset、
// lastDatasetHash、lastDatasetResponse）且无同步，并发写入触发 DATA RACE；
// 同时竞速失败方在唯一约束上拿到 ErrConflict 而非既有记录，无法收敛。
// 该测试在 -race 下运行可直接复现原始堆栈。
func TestBug03_ConcurrentDatasetUploadsConvergeToOneRecord(t *testing.T) {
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

	// 一份确定性的阻抗谱（带噪声但 seed 固定，所有请求复用同一份）。
	points := fitting.SynthesizeSpectrum(fitting.ReferenceSynth(),
		fitting.DefaultSpectrumLo, fitting.DefaultSpectrumHi,
		fitting.DefaultPerDecade, 0.02, 42)
	reqBody := model.CreateDatasetRequest{
		Name: "bug03-电芯A-25C-80SOC", Temperature: 25, SoC: 80, Points: points,
	}
	body, err := json.Marshal(reqBody)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	const goroutines = 32
	var wg sync.WaitGroup
	wg.Add(goroutines)
	results := make([]struct {
		status  int
		dataset model.Dataset
		err     error
	}, goroutines)

	for i := 0; i < goroutines; i++ {
		go func(idx int) {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodPost, "/api/datasets", bytes.NewReader(body))
			resp := httptest.NewRecorder()
			handler.ServeHTTP(resp, req)
			r := &results[idx]
			r.status = resp.Code
			if resp.Code != http.StatusCreated && resp.Code != http.StatusOK {
				r.err = decodeErr(resp)
				return
			}
			_ = json.Unmarshal(resp.Body.Bytes(), &r.dataset)
		}(i)
	}
	wg.Wait()

	// 收集首个成功记录作为收敛基准。
	var wantID int64
	for i := range results {
		if results[i].status/100 == 2 {
			wantID = results[i].dataset.ID
			break
		}
	}
	if wantID == 0 {
		t.Fatalf("无成功响应，首个结果: status=%d err=%v", results[0].status, results[0].err)
	}

	for i, r := range results {
		if r.status/100 != 2 {
			t.Errorf("goroutine %d: status=%d, want 2xx（并发幂等应全部成功）err=%v",
				i, r.status, r.err)
			continue
		}
		if r.dataset.ID != wantID {
			t.Errorf("goroutine %d: dataset ID=%d, want %d（未收敛到同一记录）",
				i, r.dataset.ID, wantID)
		}
		if r.dataset.Hash == "" {
			t.Errorf("goroutine %d: 响应缺失 hash", i)
		}
	}

	// 并发结束后，库中该哈希应只有一条数据集。
	list, err := app.ListDatasets()
	if err != nil {
		t.Fatalf("list datasets: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("并发上传后数据集记录数=%d, want 1", len(list))
	}
}

// decodeErr 从非 2xx 响应体解析错误信息，仅用于失败断言展示。
func decodeErr(resp *httptest.ResponseRecorder) error {
	var m map[string]any
	_ = json.Unmarshal(resp.Body.Bytes(), &m)
	if msg, ok := m["message"].(string); ok {
		return errString(msg)
	}
	return errString(resp.Body.String())
}

type errString string

func (e errString) Error() string { return string(e) }
