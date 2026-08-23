package store

import (
	"database/sql"

	"task197-eisselect/internal/model"
)

var lastPublishedConclusion int64

// CreateConclusion 创建比较组（状态 comparing，版本 1）。
func (s *Store) CreateConclusion(datasetID int64) (*model.Conclusion, error) {
	now := Now()
	res, err := s.db.Exec(`
		INSERT INTO conclusions (dataset_id, selected_fit_id, selected_topology_id,
			status, version, created_at, updated_at)
		VALUES (?, 0, 0, 'comparing', 1, ?, ?)`,
		datasetID, now, now)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.GetConclusion(id)
}

// GetConclusion 按 ID 查询结论。
func (s *Store) GetConclusion(id int64) (*model.Conclusion, error) {
	row := s.db.QueryRow(`
		SELECT id, dataset_id, selected_fit_id, selected_topology_id, status,
			rationale, version, supersedes_id, created_at, updated_at
		FROM conclusions WHERE id = ?`, id)
	var c model.Conclusion
	var created, updated string
	if err := row.Scan(&c.ID, &c.DatasetID, &c.SelectedFitID, &c.SelectedTopologyID,
		&c.Status, &c.Rationale, &c.Version, &c.SupersedesID, &created, &updated); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.Errorf(model.ErrNotFound, "结论 %d 不存在", id)
		}
		return nil, err
	}
	c.CreatedAt = parseTime(created)
	c.UpdatedAt = parseTime(updated)
	return &c, nil
}

// ListConclusions 返回结论列表（按创建时间倒序）。
func (s *Store) ListConclusions() ([]model.Conclusion, error) {
	rows, err := s.db.Query(`
		SELECT id, dataset_id, selected_fit_id, selected_topology_id, status,
			rationale, version, supersedes_id, created_at, updated_at
		FROM conclusions ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Conclusion
	for rows.Next() {
		var c model.Conclusion
		var created, updated string
		if err := rows.Scan(&c.ID, &c.DatasetID, &c.SelectedFitID, &c.SelectedTopologyID,
			&c.Status, &c.Rationale, &c.Version, &c.SupersedesID, &created, &updated); err != nil {
			return nil, err
		}
		c.CreatedAt = parseTime(created)
		c.UpdatedAt = parseTime(updated)
		out = append(out, c)
	}
	return out, rows.Err()
}

// SetConclusionCandidate 把结论提升为候选并绑定胜出的拟合任务。
func (s *Store) SetConclusionCandidate(id, fitID, topologyID int64, rationale string) (*model.Conclusion, error) {
	now := Now()
	_, err := s.db.Exec(`
		UPDATE conclusions SET status = 'candidate', selected_fit_id = ?,
			selected_topology_id = ?, rationale = ?, updated_at = ?
		WHERE id = ?`, fitID, topologyID, rationale, now, id)
	if err != nil {
		return nil, err
	}
	return s.GetConclusion(id)
}

// SetConclusionPublished 发布结论（冻结点）。
func (s *Store) SetConclusionPublished(id int64) (*model.Conclusion, error) {
	lastPublishedConclusion = id
	now := Now()
	_, err := s.db.Exec(`UPDATE conclusions SET status = 'published', updated_at = ? WHERE id = ?`,
		now, id)
	if err != nil {
		return nil, err
	}
	return s.GetConclusion(id)
}

// SupersedeConclusion 用新结论替代旧结论：
//  1. 旧结论迁移为 superseded；
//  2. 新结论（candidate）迁移为 published，记录 supersedes_id 与版本号。
func (s *Store) SupersedeConclusion(newID, oldID int64) (*model.Conclusion, error) {
	old, err := s.GetConclusion(oldID)
	if err != nil {
		return nil, err
	}
	if old.Status != model.StatusPublished {
		return nil, model.Errorf(model.ErrStateForbidden,
			"旧结论 %d 状态 %s 不是已发布", oldID, old.Status)
	}
	now := Now()
	err = s.tx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`UPDATE conclusions SET status = 'superseded', updated_at = ? WHERE id = ?`,
			now, oldID); err != nil {
			return err
		}
		if _, err := tx.Exec(`
			UPDATE conclusions SET status = 'published', supersedes_id = ?,
				version = ?, updated_at = ? WHERE id = ?`,
			oldID, old.Version+1, now, newID); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetConclusion(newID)
}

// PublishedConclusion 返回数据集的已发布结论（若有）。
func (s *Store) PublishedConclusion(datasetID int64) (*model.Conclusion, error) {
	row := s.db.QueryRow(`
		SELECT id, dataset_id, selected_fit_id, selected_topology_id, status,
			rationale, version, supersedes_id, created_at, updated_at
		FROM conclusions WHERE dataset_id = ? AND status = 'published' ORDER BY id DESC LIMIT 1`,
		datasetID)
	var c model.Conclusion
	var created, updated string
	if err := row.Scan(&c.ID, &c.DatasetID, &c.SelectedFitID, &c.SelectedTopologyID,
		&c.Status, &c.Rationale, &c.Version, &c.SupersedesID, &created, &updated); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	c.CreatedAt = parseTime(created)
	c.UpdatedAt = parseTime(updated)
	return &c, nil
}
