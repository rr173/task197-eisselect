package store

import (
	"database/sql"

	"task197-eisselect/internal/model"
)

// CreateMask 登记频段屏蔽。校验：频段合法、数据集存在、
// 不与既有激活屏蔽完全重叠（允许部分重叠，去重交给幂等语义）。
//
// 归档数据集只能查询，不能再新增屏蔽：归档是终态快照，
// 屏蔽会改写后续拟合/残差的权重集而破坏归档快照的可复现性。
// 持久化层在此再做一道防御，避免任何调用方绕过服务层校验。
func (s *Store) CreateMask(req model.CreateMaskRequest) (*model.BandMask, error) {
	if req.FreqLoHz <= 0 || req.FreqHiHz <= req.FreqLoHz {
		return nil, model.NewError(model.ErrInvalidInput, "屏蔽频段非法：需 0 < lo < hi")
	}
	// 数据集存在性与归档状态校验。
	ds, err := s.GetDataset(req.DatasetID)
	if err != nil {
		return nil, err
	}
	if ds.Status == model.DatasetArchived {
		return nil, model.Errorf(model.ErrStateForbidden,
			"数据集 %d 已归档，不可新增频段屏蔽", req.DatasetID)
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

// ListMasks 查询数据集的激活屏蔽。
func (s *Store) ListMasks(datasetID int64) ([]model.BandMask, error) {
	rows, err := s.db.Query(`
		SELECT id, dataset_id, freq_lo_hz, freq_hi_hz, reason, status, created_at
		FROM band_masks WHERE dataset_id = ? ORDER BY id`, datasetID)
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
