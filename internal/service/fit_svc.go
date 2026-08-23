package service

import (
	"task197-eisselect/internal/diagnose"
	"task197-eisselect/internal/fitting"
	"task197-eisselect/internal/model"
	"task197-eisselect/internal/topology"
)

// CreateFit 创建拟合任务。
//
// 幂等：同一 (dataset, topology) 已存在活动任务时返回既有任务。
// 前置校验：数据集可拟合、拓扑可运行、数据集+拓扑存在。
func (a *App) CreateFit(req model.CreateFitRequest) (*model.FitTask, error) {
	if req.DatasetID <= 0 || req.TopologyID <= 0 {
		return nil, model.NewError(model.ErrInvalidInput, "数据集与拓扑 ID 必须为正")
	}
	ds, err := a.Store.GetDataset(req.DatasetID)
	if err != nil {
		return nil, err
	}
	if ds.Status != model.DatasetReady {
		return nil, model.Errorf(model.ErrStateForbidden,
			"数据集状态 %s 不可拟合（需 ready）", ds.Status)
	}
	top, err := a.Store.GetTopology(req.TopologyID)
	if err != nil {
		return nil, err
	}
	if top.Status != model.TopologyRunnable {
		return nil, model.Errorf(model.ErrStateForbidden,
			"拓扑状态 %s 不可拟合（需 runnable）", top.Status)
	}
	return a.Store.CreateFitTask(req)
}

// RunFit 执行拟合任务（同步）。运行中任务不可重复执行（返回 TASK_BUSY）。
func (a *App) RunFit(taskID int64, opts fitting.LMOptions) (*model.FitTask, error) {
	task, err := a.Store.GetFitTask(taskID)
	if err != nil {
		return nil, err
	}
	switch task.Status {
	case model.FitQueued, model.FitRunning:
		// 允许从恢复后的 queued 继续执行。
	case model.FitConverged:
		return task, nil
	case model.FitBoundaryConflict, model.FitFailed:
		return nil, model.Errorf(model.ErrStateForbidden,
			"任务状态 %s 不可重新执行，请新建任务", task.Status)
	default:
		return nil, model.Errorf(model.ErrStateForbidden, "任务状态 %s 不可执行", task.Status)
	}

	compiled, points, masks, err := a.fitContext(task)
	if err != nil {
		_ = a.Store.UpdateProgress(task.ID, model.FitFailed, 0, 0, "", err.Error())
		return a.Store.GetFitTask(taskID)
	}

	_, err = fitting.RunTask(task, compiled, points, masks, opts, a.Store)
	if err != nil {
		return nil, err
	}
	return a.Store.GetFitTask(taskID)
}

// fitContext 组装拟合上下文：编译拓扑、读取谱点与激活屏蔽。
func (a *App) fitContext(task *model.FitTask) (*topology.Compiled, []model.Point, []model.BandMask, error) {
	top, err := a.Store.GetTopology(task.TopologyID)
	if err != nil {
		return nil, nil, nil, err
	}
	nodes, err := a.Store.GetNodes(task.TopologyID)
	if err != nil {
		return nil, nil, nil, err
	}
	compiled, err := topology.Compile(top, nodes)
	if err != nil {
		return nil, nil, nil, err
	}
	points, err := a.Store.GetPoints(task.DatasetID)
	if err != nil {
		return nil, nil, nil, err
	}
	masks, err := a.Store.ListMasks(task.DatasetID)
	if err != nil {
		return nil, nil, nil, err
	}
	return compiled, points, masks, nil
}

// AnalyzeResidual 对收敛任务做残差诊断，并把诊断结果持久化。
func (a *App) AnalyzeResidual(taskID int64) (*model.ResidualAnalysis, error) {
	task, err := a.Store.GetFitTask(taskID)
	if err != nil {
		return nil, err
	}
	if task.Status != model.FitConverged {
		return nil, model.Errorf(model.ErrStateForbidden,
			"只有 converged 任务可做残差诊断，当前 %s", task.Status)
	}
	compiled, points, masks, err := a.fitContext(task)
	if err != nil {
		return nil, err
	}
	// 从持久化参数 JSON 恢复参数向量。
	snap, err := topology.DecodeParams(task.ParamsJSON)
	if err != nil {
		return nil, err
	}
	obj := &fitting.Objective{
		Compiled: compiled,
		Points:   fitting.BuildDataPoints(points, masks),
	}
	res := diagnose.Analyze(obj, snap.Values, compiled.FreeParamCount())

	analysis := model.ResidualAnalysis{
		TaskID:            task.ID,
		DatasetID:         task.DatasetID,
		TopologyID:        task.TopologyID,
		Kind:              res.Kind,
		ChiSquared:        res.ChiSquared,
		ReducedChi2:       res.ReducedChi2,
		WeightedRMS:       res.WeightedRMS,
		RSquared:          res.RSquared,
		DegreesOfFreedom:  res.DegreesOfFreedom,
		WorstBandLo:       res.WorstBandLo,
		WorstBandHi:       res.WorstBandHi,
		WorstBandBias:     res.WorstBandBias,
		Summary:           res.Summary,
	}
	id, err := a.Store.SaveResidual(analysis)
	if err != nil {
		return nil, err
	}
	// 残差向量落库。
	if err := a.Store.SetResidualJSON(taskID, fitting.EncodeResidualJSON(obj.Residuals(snap.Values))); err != nil {
		return nil, err
	}
	return a.Store.GetResidual(id)
}

// GetResidual 查询残差诊断。
func (a *App) GetResidual(id int64) (*model.ResidualAnalysis, error) {
	return a.Store.GetResidual(id)
}

// ListResiduals 列出任务的全部残差诊断。
func (a *App) ListResiduals(taskID int64) ([]model.ResidualAnalysis, error) {
	return a.Store.ListResidualsByTask(taskID)
}

// CancelFit 取消排队任务。
func (a *App) CancelFit(taskID int64) (*model.FitTask, error) {
	return a.Store.CancelFitTask(taskID)
}

// GetFitIterations 查询任务迭代快照。
func (a *App) GetFitIterations(taskID int64) ([]model.FitIteration, error) {
	if _, err := a.Store.GetFitTask(taskID); err != nil {
		return nil, err
	}
	return a.Store.GetIterations(taskID)
}
