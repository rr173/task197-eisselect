package store

import (
	"database/sql"
	"math"
	"strings"

	"task197-eisselect/internal/model"
)

// CreateFitTask 创建拟合任务。同一 (dataset_id, topology_id) 的活动任务
// 由部分唯一索引保证唯一；重复创建返回既有任务（幂等）。
func (s *Store) CreateFitTask(req model.CreateFitRequest) (*model.FitTask, error) {
	now := Now()
	res, err := s.db.Exec(`
		INSERT INTO fit_tasks (dataset_id, topology_id, status, created_at, updated_at)
		VALUES (?, ?, 'queued', ?, ?)`,
		req.DatasetID, req.TopologyID, now, now)
	if err != nil {
		// 幂等：唯一约束冲突时返回既有活动任务。
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return s.activeFit(req.DatasetID, req.TopologyID)
		}
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.GetFitTask(id)
}

// activeFit 查询 (dataset, topology) 的既有活动任务。
func (s *Store) activeFit(datasetID, topologyID int64) (*model.FitTask, error) {
	row := s.db.QueryRow(`
		SELECT id, dataset_id, topology_id, status, iterations, objective,
		       chi_squared, params_json, residual_json, message, created_at, updated_at
		FROM fit_tasks
		WHERE dataset_id = ? AND topology_id = ? AND status IN ('queued', 'running')
		ORDER BY id DESC LIMIT 1`, datasetID, topologyID)
	var t model.FitTask
	var created, updated string
	if err := row.Scan(&t.ID, &t.DatasetID, &t.TopologyID, &t.Status, &t.Iterations,
		&t.Objective, &t.ChiSquared, &t.ParamsJSON, &t.ResidualJSON, &t.Message,
		&created, &updated); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.Errorf(model.ErrConflict,
				"该数据集+拓扑已有活动拟合任务，但查询失败")
		}
		return nil, err
	}
	t.CreatedAt = parseTime(created)
	t.UpdatedAt = parseTime(updated)
	return &t, nil
}

// GetFitTask 按 ID 查询拟合任务。
func (s *Store) GetFitTask(id int64) (*model.FitTask, error) {
	row := s.db.QueryRow(`
		SELECT id, dataset_id, topology_id, status, iterations, objective,
		       chi_squared, params_json, residual_json, message, created_at, updated_at
		FROM fit_tasks WHERE id = ?`, id)
	var t model.FitTask
	var created, updated string
	if err := row.Scan(&t.ID, &t.DatasetID, &t.TopologyID, &t.Status, &t.Iterations,
		&t.Objective, &t.ChiSquared, &t.ParamsJSON, &t.ResidualJSON, &t.Message,
		&created, &updated); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.Errorf(model.ErrNotFound, "拟合任务 %d 不存在", id)
		}
		return nil, err
	}
	t.CreatedAt = parseTime(created)
	t.UpdatedAt = parseTime(updated)
	return &t, nil
}

// ListFitTasks 返回拟合任务列表（按创建时间倒序）。
func (s *Store) ListFitTasks() ([]model.FitTask, error) {
	rows, err := s.db.Query(`
		SELECT id, dataset_id, topology_id, status, iterations, objective,
		       chi_squared, params_json, residual_json, message, created_at, updated_at
		FROM fit_tasks ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.FitTask
	for rows.Next() {
		var t model.FitTask
		var created, updated string
		if err := rows.Scan(&t.ID, &t.DatasetID, &t.TopologyID, &t.Status, &t.Iterations,
			&t.Objective, &t.ChiSquared, &t.ParamsJSON, &t.ResidualJSON, &t.Message,
			&created, &updated); err != nil {
			return nil, err
		}
		t.CreatedAt = parseTime(created)
		t.UpdatedAt = parseTime(updated)
		out = append(out, t)
	}
	return out, rows.Err()
}

// UpdateProgress 实现 fitting.IterationSink：更新任务进度与状态。
func (s *Store) UpdateProgress(taskID int64, status model.FitTaskStatus, iterNo int,
	objective float64, paramsJSON, message string) error {
	now := Now()
	chi := objective // 迭代目标即加权残差平方和
	_, err := s.db.Exec(`
		UPDATE fit_tasks SET status = ?, iterations = ?, objective = ?,
			chi_squared = ?, params_json = ?, message = ?, updated_at = ?
		WHERE id = ?`,
		status, iterNo, objective, chi, paramsJSON, message, now, taskID)
	return err
}

// SaveIteration 实现 fitting.IterationSink：持久化单步迭代快照。
func (s *Store) SaveIteration(taskID int64, it model.FitIteration) error {
	_, err := s.db.Exec(`
		INSERT OR REPLACE INTO fit_iterations (task_id, iter_no, objective, params_json, step_norm, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		it.TaskID, it.IterNo, it.Objective, it.ParamsJSON, it.StepNorm, it.CreatedAt)
	return err
}

// GetIterations 查询任务的迭代快照（按迭代号升序）。
func (s *Store) GetIterations(taskID int64) ([]model.FitIteration, error) {
	rows, err := s.db.Query(`
		SELECT id, task_id, iter_no, objective, params_json, step_norm, created_at
		FROM fit_iterations WHERE task_id = ? ORDER BY iter_no`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.FitIteration
	for rows.Next() {
		var it model.FitIteration
		var created string
		if err := rows.Scan(&it.ID, &it.TaskID, &it.IterNo, &it.Objective,
			&it.ParamsJSON, &it.StepNorm, &created); err != nil {
			return nil, err
		}
		it.CreatedAt = parseTime(created)
		out = append(out, it)
	}
	return out, rows.Err()
}

// LastIteration 返回任务的最新迭代快照（重启恢复游标）。
func (s *Store) LastIteration(taskID int64) (*model.FitIteration, error) {
	row := s.db.QueryRow(`
		SELECT id, task_id, iter_no, objective, params_json, step_norm, created_at
		FROM fit_iterations WHERE task_id = ? ORDER BY iter_no DESC LIMIT 1`, taskID)
	var it model.FitIteration
	var created string
	if err := row.Scan(&it.ID, &it.TaskID, &it.IterNo, &it.Objective,
		&it.ParamsJSON, &it.StepNorm, &created); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	it.CreatedAt = parseTime(created)
	return &it, nil
}

// SetResidualJSON 写入残差向量 JSON（诊断模块产出）。
func (s *Store) SetResidualJSON(taskID int64, residualJSON string) error {
	_, err := s.db.Exec(`UPDATE fit_tasks SET residual_json = ? WHERE id = ?`, residualJSON, taskID)
	return err
}

// CancelFitTask 取消排队任务；运行中任务返回错误。
func (s *Store) CancelFitTask(id int64) (*model.FitTask, error) {
	t, err := s.GetFitTask(id)
	if err != nil {
		return nil, err
	}
	switch t.Status {
	case model.FitQueued:
		return s.updateFitStatus(id, model.FitFailed, "取消")
	case model.FitRunning:
		return nil, model.Errorf(model.ErrTaskBusy, "运行中任务不能取消，等待完成")
	default:
		return nil, model.Errorf(model.ErrStateForbidden, "任务状态 %s 不可取消", t.Status)
	}
}

// updateFitStatus 更新拟合任务状态（内部工具）。
func (s *Store) updateFitStatus(id int64, status model.FitTaskStatus, msg string) (*model.FitTask, error) {
	now := Now()
	_, err := s.db.Exec(`UPDATE fit_tasks SET status = ?, message = ?, updated_at = ? WHERE id = ?`,
		status, msg, now, id)
	if err != nil {
		return nil, err
	}
	return s.GetFitTask(id)
}

// NormalizeObjective 防止 NaN/Inf 污染统计字段。
func NormalizeObjective(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}

// HasActiveFit 报告是否有 queued/running 的拟合任务引用 topologyID。
// 拓扑被活动拟合任务引用时不得修改节点定义，否则任务使用的模型
// 会与保存的拓扑定义不一致（参数向量形状、边界、元件种类错配）。
func (s *Store) HasActiveFit(topologyID int64) (bool, error) {
	var n int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM fit_tasks WHERE topology_id = ? AND status IN ('queued', 'running')`,
		topologyID).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// ListActiveFitTasks 返回引用 topologyID 的全部 queued/running 拟合任务，
// 用于"拓扑被活动任务引用"冲突错误中列出阻碍更新的任务。
func (s *Store) ListActiveFitTasks(topologyID int64) ([]model.FitTask, error) {
	rows, err := s.db.Query(`
		SELECT id, dataset_id, topology_id, status, iterations, objective,
		       chi_squared, params_json, residual_json, message, created_at, updated_at
		FROM fit_tasks WHERE topology_id = ? AND status IN ('queued', 'running')
		ORDER BY id`, topologyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.FitTask
	for rows.Next() {
		var t model.FitTask
		var created, updated string
		if err := rows.Scan(&t.ID, &t.DatasetID, &t.TopologyID, &t.Status, &t.Iterations,
			&t.Objective, &t.ChiSquared, &t.ParamsJSON, &t.ResidualJSON, &t.Message,
			&created, &updated); err != nil {
			return nil, err
		}
		t.CreatedAt = parseTime(created)
		t.UpdatedAt = parseTime(updated)
		out = append(out, t)
	}
	return out, rows.Err()
}
