package store

import (
	"database/sql"
	"time"

	"task197-eisselect/internal/model"
)

// CreateDataset 创建数据集并写入谱点（单事务）。
// 哈希唯一约束保证重复上传返回 ErrDuplicateHash（幂等拦截）。
func (s *Store) CreateDataset(req model.CreateDatasetRequest, hash string) (*model.Dataset, error) {
	now := Now()
	var ds model.Dataset
	err := s.tx(func(tx *sql.Tx) error {
		res, err := tx.Exec(`
			INSERT INTO datasets (name, temperature, soc, status, hash, point_count, created_at, updated_at)
			VALUES (?, ?, ?, 'ready', ?, ?, ?, ?)`,
			req.Name, req.Temperature, req.SoC, hash, len(req.Points), now, now)
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		for _, p := range req.Points {
			if _, err := tx.Exec(`
				INSERT INTO spectrum_points (dataset_id, frequency_hz, real_ohm, imag_ohm)
				VALUES (?, ?, ?, ?)`, id, p.FrequencyHz, p.Real, p.Imag); err != nil {
				return err
			}
		}
		ds = model.Dataset{
			ID: id, Name: req.Name, Temperature: req.Temperature,
			SoC: req.SoC, Status: model.DatasetReady, Hash: hash,
			PointCount: len(req.Points), CreatedAt: now, UpdatedAt: now,
		}
		return nil
	})
	if err != nil {
		return nil, mapSQLiteErr(err, "数据集哈希重复，拒绝重复上传")
	}
	return &ds, nil
}

// GetDataset 按 ID 查询数据集。
func (s *Store) GetDataset(id int64) (*model.Dataset, error) {
	row := s.db.QueryRow(`
		SELECT id, name, temperature, soc, status, hash, point_count, created_at, updated_at
		FROM datasets WHERE id = ?`, id)
	var ds model.Dataset
	var created, updated string
	if err := row.Scan(&ds.ID, &ds.Name, &ds.Temperature, &ds.SoC, &ds.Status,
		&ds.Hash, &ds.PointCount, &created, &updated); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.Errorf(model.ErrNotFound, "数据集 %d 不存在", id)
		}
		return nil, err
	}
	ds.CreatedAt = parseTime(created)
	ds.UpdatedAt = parseTime(updated)
	return &ds, nil
}

// ListDatasets 返回数据集列表（按创建时间倒序）。
// 始终返回非 nil 切片，使空结果序列化为 JSON 数组 [] 而非 null。
func (s *Store) ListDatasets() ([]model.Dataset, error) {
	rows, err := s.db.Query(`
		SELECT id, name, temperature, soc, status, hash, point_count, created_at, updated_at
		FROM datasets ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.Dataset, 0)
	for rows.Next() {
		var ds model.Dataset
		var created, updated string
		if err := rows.Scan(&ds.ID, &ds.Name, &ds.Temperature, &ds.SoC, &ds.Status,
			&ds.Hash, &ds.PointCount, &created, &updated); err != nil {
			return nil, err
		}
		ds.CreatedAt = parseTime(created)
		ds.UpdatedAt = parseTime(updated)
		out = append(out, ds)
	}
	return out, rows.Err()
}

// GetPoints 查询数据集全部谱点（按频率升序）。
// 始终返回非 nil 切片，使空结果序列化为 JSON 数组 [] 而非 null。
func (s *Store) GetPoints(datasetID int64) ([]model.Point, error) {
	rows, err := s.db.Query(`
		SELECT frequency_hz, real_ohm, imag_ohm FROM spectrum_points
		WHERE dataset_id = ? ORDER BY frequency_hz`, datasetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.Point, 0)
	for rows.Next() {
		var p model.Point
		if err := rows.Scan(&p.FrequencyHz, &p.Real, &p.Imag); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// SetDatasetStatus 迁移数据集状态。返回迁移后的实体。
func (s *Store) SetDatasetStatus(id int64, status model.DatasetStatus) (*model.Dataset, error) {
	now := Now()
	res, err := s.db.Exec(`UPDATE datasets SET status = ?, updated_at = ? WHERE id = ?`,
		status, now, id)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, model.Errorf(model.ErrNotFound, "数据集 %d 不存在", id)
	}
	return s.GetDataset(id)
}

// FindByHash 按内容哈希查询数据集，用于幂等检查。
func (s *Store) FindByHash(hash string) (*model.Dataset, error) {
	row := s.db.QueryRow(`
		SELECT id, name, temperature, soc, status, hash, point_count, created_at, updated_at
		FROM datasets WHERE hash = ?`, hash)
	var ds model.Dataset
	var created, updated string
	if err := row.Scan(&ds.ID, &ds.Name, &ds.Temperature, &ds.SoC, &ds.Status,
		&ds.Hash, &ds.PointCount, &created, &updated); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	ds.CreatedAt = parseTime(created)
	ds.UpdatedAt = parseTime(updated)
	return &ds, nil
}

// parseTime 解析 SQLite 存储的 UTC 时间字符串。
func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}
	}
	return t
}
