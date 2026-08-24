package service

import (
	"testing"

	"task197-eisselect/internal/fitting"
	"task197-eisselect/internal/model"
	"task197-eisselect/internal/store"
	"task197-eisselect/internal/topology"
)

// TestUpdateTopologyBlockedByActiveFit 验证：拓扑被 queued 拟合任务引用时，
// 修改节点定义被拒绝（ErrConflict），否则任务后续使用的编译模型会与保存的拓扑不一致。
func TestUpdateTopologyBlockedByActiveFit(t *testing.T) {
	app := newTestApp(t)

	top, _, err := app.CreateTopology(topology.DefaultTopologies()[0])
	if err != nil {
		t.Fatalf("登记拓扑失败: %v", err)
	}
	ds := createReadyDataset(t, app)

	// 创建（排队中、尚未运行）的拟合任务 —— 即活动引用。
	if _, err := app.CreateFit(model.CreateFitRequest{
		DatasetID: ds.ID, TopologyID: top.ID,
	}); err != nil {
		t.Fatalf("创建拟合任务失败: %v", err)
	}

	// 修改节点定义（即使只是同形状的边界调整）必须被拒绝。
	upd := model.UpdateTopologyRequest{
		Description: "修订版",
		Nodes:       topology.DefaultTopologies()[0].Nodes,
	}
	if _, _, err := app.UpdateTopology(top.ID, upd); !isConflict(t, err) {
		t.Fatalf("期望 ErrConflict，实际 %v", err)
	}

	// 取消（排队）任务后，引用解除，更新应放行。
	if _, err := app.CancelFit(latestFitID(t, app, top.ID)); err != nil {
		t.Fatalf("取消拟合任务失败: %v", err)
	}
	if _, _, err := app.UpdateTopology(top.ID, upd); err != nil {
		t.Fatalf("取消后更新应放行，实际 %v", err)
	}
}

// TestUpdateTopologyBlockedWhileRunning 验证运行中任务同样保护拓扑。
// 直接置为 running（绕过同步 RunFit 的耗时拟合）以隔离引用保护逻辑。
func TestUpdateTopologyBlockedWhileRunning(t *testing.T) {
	app := newTestApp(t)

	top, _, err := app.CreateTopology(topology.DefaultTopologies()[0])
	if err != nil {
		t.Fatalf("登记拓扑失败: %v", err)
	}
	ds := createReadyDataset(t, app)

	if _, err := app.CreateFit(model.CreateFitRequest{
		DatasetID: ds.ID, TopologyID: top.ID,
	}); err != nil {
		t.Fatalf("创建拟合任务失败: %v", err)
	}
	// 直接把任务置为 running，模拟运行中（不经拟合，隔离保护逻辑）。
	if err := app.Store.UpdateProgress(
		latestFitID(t, app, top.ID), model.FitRunning, 1, 0.5, "", "running"); err != nil {
		t.Fatalf("置 running 失败: %v", err)
	}

	_, _, err = app.UpdateTopology(top.ID, model.UpdateTopologyRequest{
		Description: "running 时改",
		Nodes:       topology.DefaultTopologies()[0].Nodes,
	})
	if !isConflict(t, err) {
		t.Fatalf("期望 running 时 ErrConflict，实际 %v", err)
	}
}

// TestUpdateTopologyAllowedAfterConverged 验证：已收敛（非活动）任务不阻止更新。
func TestUpdateTopologyAllowedAfterConverged(t *testing.T) {
	app := newTestApp(t)

	top, _, err := app.CreateTopology(topology.DefaultTopologies()[0])
	if err != nil {
		t.Fatalf("登记拓扑失败: %v", err)
	}
	ds := createReadyDataset(t, app)

	fit, err := app.CreateFit(model.CreateFitRequest{
		DatasetID: ds.ID, TopologyID: top.ID,
	})
	if err != nil {
		t.Fatalf("创建拟合任务失败: %v", err)
	}
	opts := fitting.DefaultOptions()
	opts.MaxIter = 60
	if _, err := app.RunFit(fit.ID, opts); err != nil {
		t.Fatalf("运行拟合失败: %v", err)
	}
	// 收敛后任务不再是活动引用，更新应放行。
	if _, _, err := app.UpdateTopology(top.ID, model.UpdateTopologyRequest{
		Description: "收敛后修订",
		Nodes:       topology.DefaultTopologies()[0].Nodes,
	}); err != nil {
		t.Fatalf("收敛后更新应放行，实际 %v", err)
	}
}

// TestDisableTopologyBlockedByActiveFit 验证：拓扑被活动任务引用时不可停用，
// 停用会留下一个引用了不可用拓扑的悬空任务。
func TestDisableTopologyBlockedByActiveFit(t *testing.T) {
	app := newTestApp(t)

	top, _, err := app.CreateTopology(topology.DefaultTopologies()[0])
	if err != nil {
		t.Fatalf("登记拓扑失败: %v", err)
	}
	ds := createReadyDataset(t, app)

	if _, err := app.CreateFit(model.CreateFitRequest{
		DatasetID: ds.ID, TopologyID: top.ID,
	}); err != nil {
		t.Fatalf("创建拟合任务失败: %v", err)
	}

	if _, err := app.DisableTopology(top.ID); !isConflict(t, err) {
		t.Fatalf("期望停用被 ErrConflict 拒绝，实际 %v", err)
	}

	// 取消任务后停用应放行。
	if _, err := app.CancelFit(latestFitID(t, app, top.ID)); err != nil {
		t.Fatalf("取消拟合任务失败: %v", err)
	}
	if _, err := app.DisableTopology(top.ID); err != nil {
		t.Fatalf("取消后停用应放行，实际 %v", err)
	}
}

// isConflict 断言 err 的错误码为 ErrConflict。
func isConflict(t *testing.T, err error) bool {
	t.Helper()
	if err == nil {
		t.Fatalf("期望错误，实际 nil")
	}
	return model.AsAppError(err).Code == model.ErrConflict
}

// newTestApp 构造内存数据库 + 服务根对象。
func newTestApp(t *testing.T) *App {
	t.Helper()
	st, err := store.Open("")
	if err != nil {
		t.Fatalf("打开内存数据库失败: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	app, err := NewApp(st)
	if err != nil {
		t.Fatalf("构造 App 失败: %v", err)
	}
	return app
}

// createReadyDataset 登记并 ready 一个数据集，供拟合任务引用。
func createReadyDataset(t *testing.T, app *App) *model.Dataset {
	t.Helper()
	pts := fitting.SynthesizeSpectrum(fitting.ReferenceSynth(),
		fitting.DefaultSpectrumLo, fitting.DefaultSpectrumHi,
		fitting.DefaultPerDecade, 0.02, 7)
	ds, err := app.CreateDataset(model.CreateDatasetRequest{
		Name: "topo-protect", Temperature: 25, SoC: 80, Points: pts,
	})
	if err != nil {
		t.Fatalf("创建数据集失败: %v", err)
	}
	return ds
}

// latestFitID 返回引用 topologyID 的最新活动拟合任务 ID。
func latestFitID(t *testing.T, app *App, topologyID int64) int64 {
	t.Helper()
	tasks, err := app.Store.ListActiveFitTasks(topologyID)
	if err != nil {
		t.Fatalf("查询活动任务失败: %v", err)
	}
	if len(tasks) == 0 {
		t.Fatalf("拓扑 %d 无活动拟合任务", topologyID)
	}
	// ListActiveFitTasks 按 id 升序，取最后一个。
	return tasks[len(tasks)-1].ID
}
