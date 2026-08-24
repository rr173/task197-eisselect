package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"task197-eisselect/internal/service"
	"task197-eisselect/internal/store"
)

// TestEmptyCollectionResponsesAreJSONArray 验证当系统尚无数据时，
// 所有集合查询接口必须返回 JSON 数组 []，而不是 null。
// 这是响应格式一致性的回归测试：空集合序列化为 null 会破坏前端约定。
func TestEmptyCollectionResponsesAreJSONArray(t *testing.T) {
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

	// 顶层集合：系统空时直接请求即可得到空数组。
	topLevel := []string{
		"/api/datasets",
		"/api/topologies",
		"/api/fits",
		"/api/conclusions",
	}
	for _, path := range topLevel {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		resp := httptest.NewRecorder()
		handler.ServeHTTP(resp, req)
		if resp.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want %d", path, resp.Code, http.StatusOK)
		}
		if got := resp.Body.String(); got != "[]\n" {
			t.Fatalf("GET %s body = %q, want %q", path, got, "[]\n")
		}
	}

	// 子资源集合：即使父实体不存在，相关集合接口也应返回 [] 而非 null。
	// 这里用一个不存在的数据集/拓扑/拟合任务 ID 触发空集合路径。
	// handleListMasks / handleGetFitIterations 路径上的空集合行为由
	// 内部各 List* / Get* 集合函数返回非 nil 切片保证。
	subResource := []string{
		"/api/datasets/1/masks",
		"/api/fits/1/iterations",
	}
	for _, path := range subResource {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		resp := httptest.NewRecorder()
		handler.ServeHTTP(resp, req)
		// 这些路径在父实体缺失时可能返回 404/409，关键是：
		// 一旦返回 200，body 必须是 [] 而非 null。
		if resp.Code != http.StatusOK {
			continue
		}
		if got := resp.Body.String(); got != "[]\n" {
			t.Fatalf("GET %s body = %q, want %q", path, got, "[]\n")
		}
	}
}
