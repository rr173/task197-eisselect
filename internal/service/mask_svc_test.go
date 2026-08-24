package service

import (
	"errors"
	"testing"

	"task197-eisselect/internal/model"
	"task197-eisselect/internal/store"
)

// newAppWithReadyDataset 建一个 ready 态数据集并返回 app 与该数据集 ID。
func newAppWithReadyDataset(t *testing.T) (*App, int64) {
	t.Helper()
	st, err := store.Open("")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	app := &App{Store: st}
	ds, err := app.CreateDataset(model.CreateDatasetRequest{
		Name: "mask-boundary", Temperature: 25, SoC: 80,
		Points: []model.Point{
			{FrequencyHz: 0.1, Real: 100, Imag: -50},
			{FrequencyHz: 1.0, Real: 120, Imag: -80},
			{FrequencyHz: 10.0, Real: 200, Imag: -40},
		},
	})
	if err != nil {
		t.Fatalf("create dataset: %v", err)
	}
	return app, ds.ID
}

// TestCreateMask_RejectsArchivedDataset 验证归档数据集不能再新增频段屏蔽。
// 入口层（service.CreateMask）与持久化层（store.CreateMask）各应拦截。
func TestCreateMask_RejectsArchagedDataset(t *testing.T) {
	app, dsID := newAppWithReadyDataset(t)

	req := model.CreateMaskRequest{
		DatasetID: dsID, FreqLoHz: 0.1, FreqHiHz: 1.0, Reason: "归档后屏蔽",
	}

	// ready 态：创建应成功。
	if _, err := app.CreateMask(req); err != nil {
		t.Fatalf("ready 态创建屏蔽应成功: %v", err)
	}

	// 归档后：入口层应拒绝（ErrStateForbidden）。
	if _, err := app.ArchiveDataset(dsID); err != nil {
		t.Fatalf("归档数据集失败: %v", err)
	}
	_, err := app.CreateMask(req)
	var ae *model.AppError
	if !errors.As(err, &ae) || ae.Code != model.ErrStateForbidden {
		t.Fatalf("归档后创建屏蔽应返回 STATE_FORBIDDEN, got %v", err)
	}

	// 持久化层直连同样应拒绝（防御边界，避免绕过服务层）。
	_, err = app.Store.CreateMask(req)
	if !errors.As(err, &ae) || ae.Code != model.ErrStateForbidden {
		t.Fatalf("持久化层直连归档数据集创建屏蔽应返回 STATE_FORBIDDEN, got %v", err)
	}

	// 归档后查询仍可用：ListMasks / MaskImpact 不受影响。
	if _, err := app.ListMasks(dsID); err != nil {
		t.Fatalf("归档后查询屏蔽应可用, got %v", err)
	}
	if _, err := app.MaskImpact(dsID); err != nil {
		t.Fatalf("归档后查询屏蔽影响应可用, got %v", err)
	}
}
