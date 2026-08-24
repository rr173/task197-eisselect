package store

import (
	"database/sql"

	"task197-eisselect/internal/model"
)

// SaveResidual 持久化残差诊断结果。
func (s *Store) SaveResidual(a model.ResidualAnalysis) (int64, error) {
	now := Now()
	res, err := s.db.Exec(`
		INSERT INTO residual_analyses (task_id, dataset_id, topology_id, kind,
			chi_squared, reduced_chi2, weighted_rms, r_squared, dof,
			worst_band_lo, worst_band_hi, worst_band_bias, summary, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.TaskID, a.DatasetID, a.TopologyID, a.Kind,
		NormalizeObjective(a.ChiSquared), NormalizeObjective(a.ReducedChi2),
		NormalizeObjective(a.WeightedRMS), NormalizeObjective(a.RSquared),
		a.DegreesOfFreedom, a.WorstBandLo, a.WorstBandHi, a.WorstBandBias,
		a.Summary, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// GetResidual 按 ID 查询残差诊断。
func (s *Store) GetResidual(id int64) (*model.ResidualAnalysis, error) {
	row := s.db.QueryRow(`
		SELECT id, task_id, dataset_id, topology_id, kind,
			chi_squared, reduced_chi2, weighted_rms, r_squared, dof,
			worst_band_lo, worst_band_hi, worst_band_bias, summary, created_at
		FROM residual_analyses WHERE id = ?`, id)
	var a model.ResidualAnalysis
	var created string
	if err := row.Scan(&a.ID, &a.TaskID, &a.DatasetID, &a.TopologyID, &a.Kind,
		&a.ChiSquared, &a.ReducedChi2, &a.WeightedRMS, &a.RSquared, &a.DegreesOfFreedom,
		&a.WorstBandLo, &a.WorstBandHi, &a.WorstBandBias, &a.Summary, &created); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.Errorf(model.ErrNotFound, "残差诊断 %d 不存在", id)
		}
		return nil, err
	}
	a.CreatedAt = parseTime(created)
	return &a, nil
}

// ListResidualsByTask 查询任务的残差诊断（按创建时间倒序）。
// 始终返回非 nil 切片，使空结果序列化为 JSON 数组 [] 而非 null。
func (s *Store) ListResidualsByTask(taskID int64) ([]model.ResidualAnalysis, error) {
	rows, err := s.db.Query(`
		SELECT id, task_id, dataset_id, topology_id, kind,
			chi_squared, reduced_chi2, weighted_rms, r_squared, dof,
			worst_band_lo, worst_band_hi, worst_band_bias, summary, created_at
		FROM residual_analyses WHERE task_id = ? ORDER BY id DESC`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.ResidualAnalysis, 0)
	for rows.Next() {
		var a model.ResidualAnalysis
		var created string
		if err := rows.Scan(&a.ID, &a.TaskID, &a.DatasetID, &a.TopologyID, &a.Kind,
			&a.ChiSquared, &a.ReducedChi2, &a.WeightedRMS, &a.RSquared, &a.DegreesOfFreedom,
			&a.WorstBandLo, &a.WorstBandHi, &a.WorstBandBias, &a.Summary, &created); err != nil {
			return nil, err
		}
		a.CreatedAt = parseTime(created)
		out = append(out, a)
	}
	return out, rows.Err()
}

// Stats 汇总系统统计。
func (s *Store) Stats() (model.Stats, error) {
	var st model.Stats
	count := func(q string) (int, error) {
		var n int
		if err := s.db.QueryRow(q).Scan(&n); err != nil {
			return 0, err
		}
		return n, nil
	}
	var err error
	if st.Datasets, err = count(`SELECT COUNT(*) FROM datasets`); err != nil {
		return st, err
	}
	if st.Points, err = count(`SELECT COUNT(*) FROM spectrum_points`); err != nil {
		return st, err
	}
	if st.Topologies, err = count(`SELECT COUNT(*) FROM topologies`); err != nil {
		return st, err
	}
	if st.FitTasks, err = count(`SELECT COUNT(*) FROM fit_tasks`); err != nil {
		return st, err
	}
	if st.Converged, err = count(`SELECT COUNT(*) FROM fit_tasks WHERE status = 'converged'`); err != nil {
		return st, err
	}
	if st.Masks, err = count(`SELECT COUNT(*) FROM band_masks WHERE status = 'active'`); err != nil {
		return st, err
	}
	if st.Conclusions, err = count(`SELECT COUNT(*) FROM conclusions`); err != nil {
		return st, err
	}
	if st.Published, err = count(`SELECT COUNT(*) FROM conclusions WHERE status = 'published'`); err != nil {
		return st, err
	}
	return st, nil
}
