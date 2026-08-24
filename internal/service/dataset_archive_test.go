package service

import (
	"errors"
	"testing"

	"task197-eisselect/internal/model"
	"task197-eisselect/internal/store"
	"task197-eisselect/internal/topology"
)

// newAppWithDatasetAndTopology 建立一个内存库、一个 ready 数据集与一个 runnable 拓扑，
// 供归档状态约束测试复用。
func newAppWithDatasetAndTopology(t *testing.T) (*App, *model.Dataset, *model.Topology) {
	t.Helper()
	st, err := store.Open("")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	// NewApp 会执行重启恢复（running→queued），对本测试无害。
	app, err := NewApp(st)
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	ds, err := app.CreateDataset(model.CreateDatasetRequest{
		Name: "归档约束电芯", Temperature: 25, SoC: 80,
		Points: []model.Point{
			{FrequencyHz: 0.1, Real: 100, Imag: -50},
			{FrequencyHz: 1.0, Real: 120, Imag: -80},
			{FrequencyHz: 10.0, Real: 200, Imag: -40},
		},
	})
	if err != nil {
		t.Fatalf("create dataset: %v", err)
	}
	tops := topology.DefaultTopologies()
	top, _, err := app.CreateTopology(tops[0])
	if err != nil {
		t.Fatalf("create topology: %v", err)
	}
	return app, ds, top
}

// TestArchiveBlockedByActiveFit 归档动作与活动拟合生命周期互斥：
// 只要数据集仍有排队/运行中的拟合任务，归档必须被拒绝；任务结束后归档放行。
func TestArchiveBlockedByActiveFit(t *testing.T) {
	app, ds, top := newAppWithDatasetAndTopology(t)

	// 创建（但不运行）一个排队任务 → 归档应被拒绝。
	fit, err := app.CreateFit(model.CreateFitRequest{DatasetID: ds.ID, TopologyID: top.ID})
	if err != nil {
		t.Fatalf("create fit: %v", err)
	}
	if _, err := app.ArchiveDataset(ds.ID); err == nil {
		t.Fatalf("存在排队拟合任务时归档不应放行")
	} else {
		// 必须是状态冲突类错误码（409），而非 500。
		var ae *model.AppError
		if !errors.As(err, &ae) {
			t.Fatalf("归档拒绝应返回 *model.AppError，实际 %T", err)
		}
		switch ae.Code {
		case model.ErrStateForbidden, model.ErrTaskBusy:
			// 任一 409 类错误码均可接受。
		default:
			t.Fatalf("归档拒绝错误码 %s 应为 STATE_FORBIDDEN 或 TASK_BUSY", ae.Code)
		}
	}

	// 取消排队任务（迁移到 failed，脱离活动生命周期）→ 归档应放行。
	if _, err := app.CancelFit(fit.ID); err != nil {
		t.Fatalf("cancel fit: %v", err)
	}
	archived, err := app.ArchiveDataset(ds.ID)
	if err != nil {
		t.Fatalf("活动拟合结束后归档应放行: %v", err)
	}
	if archived.Status != model.DatasetArchived {
		t.Fatalf("归档后状态应为 archived，实际 %s", archived.Status)
	}
}

// TestArchiveIdempotent 重复归档已归档数据集应幂等返回，不报错。
func TestArchiveIdempotent(t *testing.T) {
	app, ds, top := newAppWithDatasetAndTopology(t)
	fit, err := app.CreateFit(model.CreateFitRequest{DatasetID: ds.ID, TopologyID: top.ID})
	if err != nil {
		t.Fatalf("create fit: %v", err)
	}
	if _, err := app.CancelFit(fit.ID); err != nil {
		t.Fatalf("cancel fit: %v", err)
	}
	first, err := app.ArchiveDataset(ds.ID)
	if err != nil {
		t.Fatalf("首次归档失败: %v", err)
	}
	second, err := app.ArchiveDataset(ds.ID)
	if err != nil {
		t.Fatalf("重复归档应幂等放行，实际报错: %v", err)
	}
	if first.ID != second.ID || second.Status != model.DatasetArchived {
		t.Fatalf("重复归档返回不一致")
	}
}

// TestArchiveAfterRunningFit 直接置入 running 任务验证运行中拦截，
// 再把任务收敛后验证归档放行。绕过实际数值拟合以保持测试快速与确定。
func TestArchiveAfterRunningFit(t *testing.T) {
	app, ds, top := newAppWithDatasetAndTopology(t)
	fit, err := app.CreateFit(model.CreateFitRequest{DatasetID: ds.ID, TopologyID: top.ID})
	if err != nil {
		t.Fatalf("create fit: %v", err)
	}
	// 将任务置为 running，模拟运行中生命周期。
	if err := app.Store.UpdateProgress(fit.ID, model.FitRunning, 1, 1e-3, `{"x":1}`, ""); err != nil {
		t.Fatalf("set running: %v", err)
	}
	if _, err := app.ArchiveDataset(ds.ID); err == nil {
		t.Fatalf("存在运行中拟合任务时归档不应放行")
	}
	// 收敛后脱离活动生命周期 → 归档放行。
	if err := app.Store.UpdateProgress(fit.ID, model.FitConverged, 2, 1e-4, `{"x":1}`, ""); err != nil {
		t.Fatalf("set converged: %v", err)
	}
	if _, err := app.ArchiveDataset(ds.ID); err != nil {
		t.Fatalf("拟合收敛后归档应放行: %v", err)
	}
}
