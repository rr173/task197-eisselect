package fitting

import (
	"encoding/json"
	"time"

	"task197-eisselect/internal/model"
	"task197-eisselect/internal/topology"
)

// IterationSink 是任务执行器向持久化层写迭代快照与进度回调的接口。
// 由 service 层用 store 实现，避免 fitting 包反向依赖 store。
type IterationSink interface {
	// SaveIteration 持久化一次迭代快照（重启恢复的游标依据）。
	SaveIteration(taskID int64, iter model.FitIteration) error
	// UpdateProgress 更新任务进度与状态。
	UpdateProgress(taskID int64, status model.FitTaskStatus, iterNo int,
		objective float64, paramsJSON, message string) error
}

// RunTask 执行一次完整拟合任务：
//  1. 校验任务可运行（状态为 queued/running）；
//  2. 构建目标函数（应用屏蔽）；
//  3. 运行 LM 求解，每步写迭代快照；
//  4. 依据结果把任务迁移到 converged / boundary_conflict / failed。
//
// 返回最终 LMResult 与诊断用的参数 JSON。
func RunTask(task *model.FitTask, compiled *topology.Compiled, points []model.Point,
	masks []model.BandMask, opts LMOptions, sink IterationSink) (*LMResult, error) {

	if task.Status != model.FitQueued && task.Status != model.FitRunning {
		return nil, model.Errorf(model.ErrStateForbidden,
			"任务状态 %s 不允许执行", task.Status)
	}
	if err := sink.UpdateProgress(task.ID, model.FitRunning, 0, 0, "", "开始执行"); err != nil {
		return nil, err
	}

	obj := &Objective{
		Compiled: compiled,
		Points:   BuildDataPoints(points, masks),
	}
	if obj.ActiveCount() < 2 {
		_ = sink.UpdateProgress(task.ID, model.FitFailed, 0, 0, "", "有效数据点不足 2 个")
		return nil, model.NewError(model.ErrInvalidInput, "有效数据点不足，无法拟合")
	}

	res := Solve(obj, compiled, compiled.Initial, opts)

	paramsJSON, err := topology.EncodeParams(compiled.Names, res.Params)
	if err != nil {
		return nil, err
	}

	// 持久化每次迭代快照。
	for _, step := range res.History {
		stepJSON, err := topology.EncodeParams(compiled.Names, step.Params)
		if err != nil {
			return nil, err
		}
		it := model.FitIteration{
			TaskID:     task.ID,
			IterNo:     step.IterNo,
			Objective:  step.Objective,
			ParamsJSON: stepJSON,
			StepNorm:   step.StepNorm,
			CreatedAt:  time.Now().UTC(),
		}
		if err := sink.SaveIteration(task.ID, it); err != nil {
			return nil, err
		}
	}

	switch {
	case res.BoundaryHit:
		_ = sink.UpdateProgress(task.ID, model.FitBoundaryConflict, res.Iterations,
			res.Objective, paramsJSON, res.Message)
	case res.Converged:
		_ = sink.UpdateProgress(task.ID, model.FitConverged, res.Iterations,
			res.Objective, paramsJSON, res.Message)
	default:
		_ = sink.UpdateProgress(task.ID, model.FitFailed, res.Iterations,
			res.Objective, paramsJSON, res.Message)
	}
	return &res, nil
}

// EncodeResidualJSON 编码残差向量为 JSON（诊断模块消费）。
func EncodeResidualJSON(residuals []float64) string {
	b, err := json.Marshal(residuals)
	if err != nil {
		return "[]"
	}
	return string(b)
}
