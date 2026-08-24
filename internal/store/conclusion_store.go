package store

import (
	"database/sql"

	"task197-eisselect/internal/model"
)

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
//
// 采用原子 CAS：仅当结论仍处于可发布状态（candidate/comparing）时
// 才迁移为 published，否则返回 ErrAlreadyPublished。
// 这是在单写者串行化的数据库访问之外的第二道防线——即便服务层的
// 数据集级互斥锁在极端情况下未覆盖某条路径，数据库层的条件更新
// 仍能保证同一结论不会被并发重复发布。
func (s *Store) SetConclusionPublished(id int64) (*model.Conclusion, error) {
	now := Now()
	res, err := s.db.Exec(`
		UPDATE conclusions SET status = 'published', updated_at = ?
		WHERE id = ? AND status IN ('candidate', 'comparing')`,
		now, id)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		// 行不存在，或已不是可发布状态（已被并发发布/替代）。
		cur, gerr := s.GetConclusion(id)
		if gerr != nil {
			return nil, gerr
		}
		return nil, model.Errorf(model.ErrAlreadyPublished,
			"结论 %d 状态 %s 不可发布（已发布或已被替代）", id, cur.Status)
	}
	return s.GetConclusion(id)
}

// SupersedeConclusion 用新结论替代旧结论：
//  1. 旧结论迁移为 superseded；
//  2. 新结论（candidate）迁移为 published，记录 supersedes_id 与版本号。
//
// 新结论的 published 迁移采用条件更新（仅当仍为 candidate/comparing），
// 防止新结论在并发发布中已被提升为 published 后又被重复写入。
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
		res, err := tx.Exec(`
			UPDATE conclusions SET status = 'published', supersedes_id = ?,
				version = ?, updated_at = ?
			WHERE id = ? AND status IN ('candidate', 'comparing')`,
			oldID, old.Version+1, now, newID)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			// 新结论已不再是可发布状态（被并发发布或替代），整体回滚，
			// 旧结论不会被误降为 superseded。
			return model.Errorf(model.ErrAlreadyPublished,
				"新结论 %d 已不可发布（状态被并发修改）", newID)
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
