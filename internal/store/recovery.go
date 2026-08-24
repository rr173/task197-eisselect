package store

import (
	"database/sql"
	"errors"
	"strings"

	"task197-eisselect/internal/model"
)

// isUniqueConstraintErr 判断 err 是否为 SQLite 唯一约束冲突。
// 用于幂等路径：并发上传同一哈希时，竞速失败方据此重读既有记录。
func isUniqueConstraintErr(err error) bool {
	if err == nil {
		return false
	}
	var ae *model.AppError
	if errors.As(err, &ae) {
		return ae.Code == model.ErrConflict
	}
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE constraint failed") ||
		strings.Contains(msg, "constraint failed")
}

// mapSQLiteErr 把 SQLite 驱动错误映射为领域错误。
// 唯一约束冲突映射为 CONFLICT（幂等 / 重复），其余透传。
func mapSQLiteErr(err error, conflictMsg string) error {
	if err == nil {
		return nil
	}
	var ae *model.AppError
	if errors.As(err, &ae) {
		return err
	}
	msg := err.Error()
	if strings.Contains(msg, "UNIQUE constraint failed") ||
		strings.Contains(msg, "constraint failed") {
		return model.WrapError(model.ErrConflict, conflictMsg, err)
	}
	return err
}

// recoverySnapshot 是重启恢复所需的全部运行态数据。
type recoverySnapshot struct {
	// ActiveFits 是中断前处于 queued/running 的拟合任务。
	ActiveFits []model.FitTask
	// OpenDatasets 是未归档的数据集。
	OpenDatasets []model.Dataset
	// ActiveMasks 是全部激活屏蔽。
	ActiveMasks []model.BandMask
}

// Recover 加载重启恢复快照：所有活动任务、未归档数据集与激活屏蔽。
// 服务启动时调用一次；恢复语义为：
//   - queued 任务保持 queued（等待调度）；
//   - running 任务回退为 queued 并保留迭代快照（从最后一次迭代续传）。
func (s *Store) Recover() (*recoverySnapshot, error) {
	snap := &recoverySnapshot{}

	// 活动拟合任务。
	rows, err := s.db.Query(`
		SELECT id, dataset_id, topology_id, status, iterations, objective,
		       chi_squared, params_json, residual_json, message, created_at, updated_at
		FROM fit_tasks WHERE status IN ('queued', 'running')`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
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
		snap.ActiveFits = append(snap.ActiveFits, t)
	}

	// 未归档数据集。
	drows, err := s.db.Query(`
		SELECT id, name, temperature, soc, status, hash, point_count, created_at, updated_at
		FROM datasets WHERE status != 'archived'`)
	if err != nil {
		return nil, err
	}
	defer drows.Close()
	for drows.Next() {
		var ds model.Dataset
		var created, updated string
		if err := drows.Scan(&ds.ID, &ds.Name, &ds.Temperature, &ds.SoC, &ds.Status,
			&ds.Hash, &ds.PointCount, &created, &updated); err != nil {
			return nil, err
		}
		ds.CreatedAt = parseTime(created)
		ds.UpdatedAt = parseTime(updated)
		snap.OpenDatasets = append(snap.OpenDatasets, ds)
	}

	// 激活屏蔽。
	masks, err := s.ListMasksAll()
	if err != nil {
		return nil, err
	}
	snap.ActiveMasks = masks
	return snap, nil
}

// RecoverRunningToQueued 把 running 任务回退为 queued（重启恢复）。
func (s *Store) RecoverRunningToQueued() error {
	now := Now()
	_, err := s.db.Exec(`
		UPDATE fit_tasks SET status = 'queued', message = '重启恢复：重新排队', updated_at = ?
		WHERE status = 'running'`, now)
	return err
}

// ListMasksAll 返回全部激活屏蔽。
func (s *Store) ListMasksAll() ([]model.BandMask, error) {
	rows, err := s.db.Query(`
		SELECT id, dataset_id, freq_lo_hz, freq_hi_hz, reason, status, created_at
		FROM band_masks WHERE status = 'active' ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.BandMask
	for rows.Next() {
		var m model.BandMask
		var created string
		if err := rows.Scan(&m.ID, &m.DatasetID, &m.FreqLoHz, &m.FreqHiHz,
			&m.Reason, &m.Status, &created); err != nil {
			return nil, err
		}
		m.CreatedAt = parseTime(created)
		out = append(out, m)
	}
	return out, rows.Err()
}

// IsNotFound 判断错误是否为 NOT_FOUND。
func IsNotFound(err error) bool {
	var ae *model.AppError
	return errors.As(err, &ae) && ae.Code == model.ErrNotFound
}

// noRows 判断是否为无记录。
func noRows(err error) bool { return errors.Is(err, sql.ErrNoRows) }
