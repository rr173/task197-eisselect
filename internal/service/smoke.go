package service

import (
	"fmt"
	"path/filepath"
	"sync"

	"task197-eisselect/internal/fitting"
	"task197-eisselect/internal/model"
	"task197-eisselect/internal/store"
	"task197-eisselect/internal/topology"
)

// SmokeResult 是 --smoke-test 的汇总输出。
type SmokeResult struct {
	DatasetID       int64    `json:"dataset_id"`
	Fit1ID          int64    `json:"fit_rc_id"`
	Fit2ID          int64    `json:"fit_rcq_id"`
	MaskID          int64    `json:"mask_id"`
	ConclusionID    int64    `json:"conclusion_id"`
	PublishedStatus string   `json:"published_status"`
	RecoveredFit    int64    `json:"recovered_fit_id"`
	Steps           []string `json:"steps"`
}

// RunSmokeTest 执行端到端自检，覆盖需求要求的完整闭环：
//
//  1. 合成带噪声的阻抗谱（R-(R||Q) 真值），上传为数据集；
//  2. 登记两个候选拓扑：R-RC（单时间常数）与 R-RQ（带 CPE）；
//  3. 对两个拓扑分别创建并运行拟合任务（同一数据集并行拟合不同拓扑）；
//  4. 对两个任务做残差诊断，识别 R-RC 的系统偏差；
//  5. 屏蔽高频异常频段，重跑 R-RC 得到更稳健拟合；
//  6. 创建比较组、计算得分、发布结论；
//  7. 关闭数据库并重新打开，验证持久化与重启恢复（任务迭代快照仍在）。
//
// dbPath 为持久化数据库路径（重启恢复验证用）；dir 为可写临时目录。
func RunSmokeTest(dbPath, dir string) (*SmokeResult, error) {
	res := &SmokeResult{}
	step := func(s string) { res.Steps = append(res.Steps, s) }

	if dbPath == "" {
		dbPath = filepath.Join(dir, "smoke.db")
	}
	st, err := store.Open(dbPath)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}
	app := &App{Store: st, publishGuards: make(map[int64]*sync.Mutex)}

	// ---- 第 1 步：数据集 ----
	points := fitting.SynthesizeSpectrum(fitting.ReferenceSynth(),
		fitting.DefaultSpectrumLo, fitting.DefaultSpectrumHi,
		fitting.DefaultPerDecade, 0.02, 42)
	dsReq := model.CreateDatasetRequest{
		Name: "smoke-电芯A-25C-80SOC", Temperature: 25, SoC: 80, Points: points,
	}
	ds, err := app.CreateDataset(dsReq)
	if err != nil {
		return nil, fmt.Errorf("创建数据集失败: %w", err)
	}
	// 幂等：重复上传返回同一数据集。
	ds2, err := app.CreateDataset(dsReq)
	if err != nil {
		return nil, fmt.Errorf("幂等上传失败: %w", err)
	}
	if ds2.ID != ds.ID {
		return nil, fmt.Errorf("幂等校验失败：哈希 %s 未去重", ds.Hash)
	}
	res.DatasetID = ds.ID
	step(fmt.Sprintf("创建数据集 #%d（%d 点，哈希 %s，幂等通过）", ds.ID, ds.PointCount, ds.Hash[:12]))

	// ---- 第 2 步：登记拓扑 ----
	topReq := topology.DefaultTopologies()
	topRC, _, err := app.CreateTopology(topReq[0])
	if err != nil {
		return nil, fmt.Errorf("创建 R-RC 拓扑失败: %w", err)
	}
	topRCQ, _, err := app.CreateTopology(topReq[1])
	if err != nil {
		return nil, fmt.Errorf("创建 R-RQ 拓扑失败: %w", err)
	}
	step(fmt.Sprintf("登记拓扑 #%d(R-RC) 与 #%d(R-RQ)", topRC.ID, topRCQ.ID))

	// ---- 第 3 步：并行拟合两个拓扑 ----
	fit1, err := app.CreateFit(model.CreateFitRequest{DatasetID: ds.ID, TopologyID: topRC.ID})
	if err != nil {
		return nil, fmt.Errorf("创建拟合任务1失败: %w", err)
	}
	fit2, err := app.CreateFit(model.CreateFitRequest{DatasetID: ds.ID, TopologyID: topRCQ.ID})
	if err != nil {
		return nil, fmt.Errorf("创建拟合任务2失败: %w", err)
	}
	// 幂等：同一 (dataset, topology) 重复创建返回既有任务。
	fit1dup, err := app.CreateFit(model.CreateFitRequest{DatasetID: ds.ID, TopologyID: topRC.ID})
	if err != nil {
		return nil, fmt.Errorf("拟合任务幂等失败: %w", err)
	}
	if fit1dup.ID != fit1.ID {
		return nil, fmt.Errorf("拟合任务幂等校验失败")
	}
	opts := fitting.DefaultOptions()
	opts.MaxIter = 80
	fit1, err = app.RunFit(fit1.ID, opts)
	if err != nil {
		return nil, fmt.Errorf("运行拟合任务1失败: %w", err)
	}
	fit2, err = app.RunFit(fit2.ID, opts)
	if err != nil {
		return nil, fmt.Errorf("运行拟合任务2失败: %w", err)
	}
	res.Fit1ID, res.Fit2ID = fit1.ID, fit2.ID
	if fit1.Status != model.FitConverged || fit2.Status != model.FitConverged {
		return nil, fmt.Errorf("拟合未收敛：t1=%s(%s) t2=%s(%s) params1=%s params2=%s",
			fit1.Status, fit1.Message, fit2.Status, fit2.Message, fit1.ParamsJSON, fit2.ParamsJSON)
	}
	step(fmt.Sprintf("两个拓扑均收敛（t1 obj=%.4e, t2 obj=%.4e）", fit1.Objective, fit2.Objective))

	// ---- 第 4 步：残差诊断 ----
	an1, err := app.AnalyzeResidual(fit1.ID)
	if err != nil {
		return nil, fmt.Errorf("残差诊断1失败: %w", err)
	}
	an2, err := app.AnalyzeResidual(fit2.ID)
	if err != nil {
		return nil, fmt.Errorf("残差诊断2失败: %w", err)
	}
	step(fmt.Sprintf("残差诊断：R-RC R²=%.4f 类别=%s；R-RQ R²=%.4f 类别=%s",
		an1.RSquared, an1.Kind, an2.RSquared, an2.Kind))

	// ---- 第 5 步：屏蔽异常频段并重跑 ----
	mask, err := app.CreateMask(model.CreateMaskRequest{
		DatasetID: ds.ID,
		FreqLoHz:  0.1, FreqHiHz: 1.0,
		Reason: "smoke: 高频异常（残余噪声主导）",
	})
	if err != nil {
		return nil, fmt.Errorf("创建屏蔽失败: %w", err)
	}
	res.MaskID = mask.ID
	// 登记一个修订版拓扑（R-RC 复刻）以演示"屏蔽后重跑候选模型"。
	topRC2, _, err := app.CreateTopology(topReq[0])
	if err != nil {
		return nil, fmt.Errorf("登记修订拓扑失败: %w", err)
	}
	fit1b, err := app.CreateFit(model.CreateFitRequest{DatasetID: ds.ID, TopologyID: topRC2.ID})
	if err != nil {
		return nil, fmt.Errorf("创建重跑任务失败: %w", err)
	}
	fit1b, err = app.RunFit(fit1b.ID, opts)
	if err != nil {
		return nil, fmt.Errorf("重跑拟合失败: %w", err)
	}
	if fit1b.Status != model.FitConverged {
		return nil, fmt.Errorf("屏蔽后重跑未收敛: %s", fit1b.Status)
	}
	an1b, err := app.AnalyzeResidual(fit1b.ID)
	if err != nil {
		return nil, fmt.Errorf("重跑残差诊断失败: %w", err)
	}
	improve := 100 * (fit1.Objective - fit1b.Objective) / fit1.Objective
	if fit1.Objective == 0 {
		improve = 0
	}
	step(fmt.Sprintf("屏蔽异常频段后重跑 R-RC：objective %.4e → %.4e（改善 %.1f%%），类别=%s",
		fit1.Objective, fit1b.Objective, improve, an1b.Kind))

	// ---- 第 6 步：比较与发布 ----
	concl, ranked, err := app.CreateConclusion(model.CreateConclusionRequest{
		DatasetID: ds.ID,
		Candidates: []model.ConclusionCandidate{
			{FitID: fit1b.ID, TopologyID: topRC2.ID},
			{FitID: fit2.ID, TopologyID: topRCQ.ID},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("创建比较组失败: %w", err)
	}
	best := ranked[0]
	concl, err = app.PublishConclusion(concl.ID, best.FitID, best.TopologyID,
		fmt.Sprintf("综合得分 %.4f 胜出", best.TotalScore), 0)
	if err != nil {
		return nil, fmt.Errorf("发布结论失败: %w", err)
	}
	res.ConclusionID = concl.ID
	res.PublishedStatus = string(concl.Status)
	if concl.Status != model.StatusPublished {
		return nil, fmt.Errorf("结论未发布: %s", concl.Status)
	}
	step(fmt.Sprintf("发布结论 #%d：选中拓扑 #%d（得分 %.4f）", concl.ID, best.TopologyID, best.TotalScore))

	// ---- 第 7 步：持久化与重启恢复 ----
	// 关闭当前数据库，重新打开后校验数据集、任务与迭代快照仍在。
	recoveredFit, iterCount, err := verifyRecovery(dbPath, app, ds.ID, fit2.ID)
	if err != nil {
		return nil, err
	}
	res.RecoveredFit = recoveredFit
	step(fmt.Sprintf("关闭并重开数据库：数据集 #%d、任务 #%d 迭代快照（%d 条）恢复成功",
		ds.ID, recoveredFit, iterCount))

	return res, nil
}

// verifyRecovery 关闭当前数据库，重新打开后校验：
//  1. 数据集仍在；
//  2. 拟合任务仍在，迭代快照可读（断点续传语义）。
//
// 返回恢复后的拟合任务 ID 与迭代快照数量。
func verifyRecovery(dbPath string, app *App, datasetID, fitID int64) (int64, int, error) {
	if err := app.Store.Close(); err != nil {
		return 0, 0, fmt.Errorf("关闭数据库失败: %w", err)
	}
	st, err := store.Open(dbPath)
	if err != nil {
		return 0, 0, fmt.Errorf("重开数据库失败: %w", err)
	}
	defer st.Close()
	if _, err := st.GetDataset(datasetID); err != nil {
		return 0, 0, fmt.Errorf("重启后数据集丢失: %w", err)
	}
	task, err := st.GetFitTask(fitID)
	if err != nil {
		return 0, 0, fmt.Errorf("重启后拟合任务丢失: %w", err)
	}
	its, err := st.GetIterations(fitID)
	if err != nil {
		return 0, 0, fmt.Errorf("重启后迭代快照读取失败: %w", err)
	}
	if len(its) == 0 {
		return 0, 0, fmt.Errorf("重启后迭代快照为空（断点续传失效）")
	}
	return task.ID, len(its), nil
}

// SmokeDBPath 返回默认 smoke 数据库路径。
func SmokeDBPath(dir string) string {
	return filepath.Join(dir, "smoke.db")
}
