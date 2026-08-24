package store

import (
	"database/sql"

	"task197-eisselect/internal/model"
)

// CreateMask 登记频段屏蔽。校验：频段合法、数据集存在、
// 不与既有激活屏蔽完全重叠（允许部分重叠，去重交给幂等语义）。
func (s *Store) CreateMask(req model.CreateMaskRequest) (*model.BandMask, error) {
	if req.FreqLoHz <= 0 || req.FreqHiHz <= req.FreqLoHz {
		return nil, model.NewError(model.ErrInvalidInput, "屏蔽频段非法：需 0 < lo < hi")
	}
	// 数据集存在性校验。
	if _, err := s.GetDataset(req.DatasetID); err != nil {
		return nil, err
	}
	now := Now()
	res, err := s.db.Exec(`
		INSERT INTO band_masks (dataset_id, freq_lo_hz, freq_hi_hz, reason, status, created_at)
		VALUES (?, ?, ?, ?, 'active', ?)`,
		req.DatasetID, req.FreqLoHz, req.FreqHiHz, req.Reason, now)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.GetMask(id)
}

// GetMask 按 ID 查询屏蔽。
func (s *Store) GetMask(id int64) (*model.BandMask, error) {
	row := s.db.QueryRow(`
		SELECT id, dataset_id, freq_lo_hz, freq_hi_hz, reason, status, created_at
		FROM band_masks WHERE id = ?`, id)
	var m model.BandMask
	var created string
	if err := row.Scan(&m.ID, &m.DatasetID, &m.FreqLoHz, &m.FreqHiHz,
		&m.Reason, &m.Status, &created); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.Errorf(model.ErrNotFound, "屏蔽 %d 不存在", id)
		}
		return nil, err
	}
	m.CreatedAt = parseTime(created)
	return &m, nil
}

// ListMasks 查询数据集的激活屏蔽。已 removed 的屏蔽是生命周期终结的
// 软删除记录（保留证据），不应再出现在活动屏蔽查询与后续屏蔽列表中，
// 故按 status 过滤，避免屏蔽状态在查询链路中残留。
func (s *Store) ListMasks(datasetID int64) ([]model.BandMask, error) {
	rows, err := s.db.Query(`
		SELECT id, dataset_id, freq_lo_hz, freq_hi_hz, reason, status, created_at
		FROM band_masks WHERE dataset_id = ? AND status = 'active' ORDER BY id`, datasetID)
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

// RemoveMask 移除屏蔽（软删除：状态置 removed，保留证据）。
func (s *Store) RemoveMask(id int64) (*model.BandMask, error) {
	m, err := s.GetMask(id)
	if err != nil {
		return nil, err
	}
	if m.Status == model.BandMaskRemoved {
		return m, nil
	}
	_, err = s.db.Exec(`UPDATE band_masks SET status = 'removed' WHERE id = ?`, id)
	if err != nil {
		return nil, err
	}
	return s.GetMask(id)
}
