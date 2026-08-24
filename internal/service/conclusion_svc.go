package service

import (
	"task197-eisselect/internal/conclusion"
	"task197-eisselect/internal/diagnose"
	"task197-eisselect/internal/model"
	"task197-eisselect/internal/topology"
)

// CreateConclusion 创建比较组。候选拟合任务必须是同一数据集的
// converged 任务，且候选数至少为 2（比较才有意义）。
func (a *App) CreateConclusion(req model.CreateConclusionRequest) (*model.Conclusion, []model.ConclusionScore, error) {
	if len(req.Candidates) < 2 {
		return nil, nil, model.NewError(model.ErrInvalidInput, "至少需要 2 个候选拟合任务")
	}
	// 校验候选全部收敛且属于同一数据集。
	scores := make([]diagnose.ScoreParams, 0, len(req.Candidates))
	for _, cand := range req.Candidates {
		task, err := a.Store.GetFitTask(cand.FitID)
		if err != nil {
			return nil, nil, err
		}
		if task.Status != model.FitConverged {
			return nil, nil, model.Errorf(model.ErrStateForbidden,
				"候选任务 %d 状态 %s 非 converged", cand.FitID, task.Status)
		}
		if task.DatasetID != req.DatasetID {
			return nil, nil, model.Errorf(model.ErrConflict,
				"候选任务 %d 属于数据集 %d，与比较组数据集 %d 不一致",
				cand.FitID, task.DatasetID, req.DatasetID)
		}
		// 取该任务的残差诊断。
		analyses, err := a.Store.ListResidualsByTask(cand.FitID)
		if err != nil {
			return nil, nil, err
		}
		var r2, rchi2, rms float64
		paramCount := 0
		if len(analyses) > 0 {
			r2 = analyses[0].RSquared
			rchi2 = analyses[0].ReducedChi2
			rms = analyses[0].WeightedRMS
		}
		top, err := a.Store.GetTopology(task.TopologyID)
		if err != nil {
			return nil, nil, err
		}
		paramCount = top.ParamCount
		scores = append(scores, diagnose.ScoreParams{
			FitID:        task.ID,
			TopologyID:   task.TopologyID,
			TopologyName: top.Name,
			RSquared:     r2,
			ReducedChi2:  rchi2,
			WeightedRMS:  rms,
			ParamCount:   paramCount,
		})
	}
	ranked := diagnose.CompareScores(scores)
	concl, err := a.Store.CreateConclusion(req.DatasetID)
	if err != nil {
		return nil, nil, err
	}
	return concl, ranked, nil
}

// PublishConclusion 发布结论。
//
// 语义：若数据集已有已发布结论，必须显式替代（supersede），
// 不允许直接覆盖（ErrAlreadyPublished / ErrStateForbidden）。
//
// 并发安全：同一数据集上并发发布两个候选结论时，按数据集加锁
// 串行化"检查是否有已发布结论 → 发布"的临界区，保证只有一个发布
// 能成功，另一个在看到前者写入的已发布结论后以冲突失败。
// 存储层 SetConclusionPublished 的条件更新作为第二道防线。
func (a *App) PublishConclusion(id, selectedFitID, selectedTopologyID int64,
	rationale string, supersedesID int64) (*model.Conclusion, error) {
	c, err := a.Store.GetConclusion(id)
	if err != nil {
		return nil, err
	}
	// 按数据集串行化发布：同一数据集的并发发布在此互斥。
	unlock := a.lockDataset(c.DatasetID)
	defer unlock()

	existing, err := a.Store.PublishedConclusion(c.DatasetID)
	if err != nil {
		return nil, err
	}
	if err := conclusion.ValidatePublish(c.Status, supersedesID, existing); err != nil {
		return nil, err
	}

	// 绑定胜出候选（若入参未指定则要求已绑定）。
	if selectedFitID > 0 {
		c, err = a.Store.SetConclusionCandidate(id, selectedFitID, selectedTopologyID, rationale)
		if err != nil {
			return nil, err
		}
	}
	if c.SelectedFitID == 0 {
		return nil, model.NewError(model.ErrInvalidInput, "结论未绑定胜出拟合任务")
	}

	if existing != nil {
		// 替代已发布结论：旧结论 → superseded，新结论 → published。
		return a.Store.SupersedeConclusion(id, existing.ID)
	}
	return a.Store.SetConclusionPublished(id)
}

// ListConclusions 列出全部结论。
func (a *App) ListConclusions() ([]model.Conclusion, error) {
	return a.Store.ListConclusions()
}

// GetConclusion 查询结论。
func (a *App) GetConclusion(id int64) (*model.Conclusion, error) {
	return a.Store.GetConclusion(id)
}

// ConclusionRank 返回结论绑定拟合任务的电路描述（展示用）。
func (a *App) ConclusionRank(id int64) (string, error) {
	c, err := a.Store.GetConclusion(id)
	if err != nil {
		return "", err
	}
	if _, err := a.Store.GetTopology(c.SelectedTopologyID); err != nil {
		return "", err
	}
	nodes, err := a.Store.GetNodes(c.SelectedTopologyID)
	if err != nil {
		return "", err
	}
	return topology.Describe(nodes), nil
}
