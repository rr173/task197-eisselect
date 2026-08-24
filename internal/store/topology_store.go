package store

import (
	"database/sql"
	"encoding/json"

	"task197-eisselect/internal/model"
)

// CreateTopology 创建拓扑（节点序列整体序列化，单事务）。
func (s *Store) CreateTopology(req model.CreateTopologyRequest) (*model.Topology, []model.ElementNode, error) {
	now := Now()
	nodes := buildNodes(req.Nodes)
	nodesJSON, err := json.Marshal(nodes)
	if err != nil {
		return nil, nil, err
	}
	paramCount := countParams(nodes)

	var top model.Topology
	err = s.tx(func(tx *sql.Tx) error {
		res, err := tx.Exec(`
			INSERT INTO topologies (name, description, status, element_count, param_count, nodes_json, created_at, updated_at)
			VALUES (?, ?, 'runnable', ?, ?, ?, ?, ?)`,
			req.Name, req.Description, len(nodes), paramCount, string(nodesJSON), now, now)
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		top = model.Topology{
			ID: id, Name: req.Name, Description: req.Description,
			Status: model.TopologyRunnable, ElementCount: len(nodes),
			ParamCount: paramCount, CreatedAt: now, UpdatedAt: now,
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	nodes, err = s.GetNodes(top.ID)
	if err != nil {
		return nil, nil, err
	}
	return &top, nodes, nil
}

// GetTopology 按 ID 查询拓扑。
func (s *Store) GetTopology(id int64) (*model.Topology, error) {
	row := s.db.QueryRow(`
		SELECT id, name, description, status, element_count, param_count, created_at, updated_at
		FROM topologies WHERE id = ?`, id)
	var top model.Topology
	var created, updated string
	if err := row.Scan(&top.ID, &top.Name, &top.Description, &top.Status,
		&top.ElementCount, &top.ParamCount, &created, &updated); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.Errorf(model.ErrNotFound, "拓扑 %d 不存在", id)
		}
		return nil, err
	}
	top.CreatedAt = parseTime(created)
	top.UpdatedAt = parseTime(updated)
	return &top, nil
}

// ListTopologies 返回拓扑列表（按创建时间倒序）。
func (s *Store) ListTopologies() ([]model.Topology, error) {
	rows, err := s.db.Query(`
		SELECT id, name, description, status, element_count, param_count, created_at, updated_at
		FROM topologies ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Topology
	for rows.Next() {
		var top model.Topology
		var created, updated string
		if err := rows.Scan(&top.ID, &top.Name, &top.Description, &top.Status,
			&top.ElementCount, &top.ParamCount, &created, &updated); err != nil {
			return nil, err
		}
		top.CreatedAt = parseTime(created)
		top.UpdatedAt = parseTime(updated)
		out = append(out, top)
	}
	return out, rows.Err()
}

// GetNodes 查询拓扑的节点序列（按顺序）。
func (s *Store) GetNodes(topologyID int64) ([]model.ElementNode, error) {
	var nodesJSON string
	err := s.db.QueryRow(`SELECT nodes_json FROM topologies WHERE id = ?`, topologyID).Scan(&nodesJSON)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, model.Errorf(model.ErrNotFound, "拓扑 %d 不存在", topologyID)
		}
		return nil, err
	}
	var nodes []model.ElementNode
	if nodesJSON == "" {
		return nil, nil
	}
	if err := json.Unmarshal([]byte(nodesJSON), &nodes); err != nil {
		return nil, err
	}
	return nodes, nil
}

// UpdateTopology 更新拓扑描述与节点定义（覆盖式，单事务）。
//
// 引用保护：拓扑被 queued/running 拟合任务引用时拒绝修改节点定义，
// 否则活动任务后续编译得到的模型会与保存的拓扑不一致。
// 已停用拓扑同样不可修改（终态）。
func (s *Store) UpdateTopology(id int64, req model.UpdateTopologyRequest) (*model.Topology, []model.ElementNode, error) {
	top, err := s.GetTopology(id)
	if err != nil {
		return nil, nil, err
	}
	if top.Status == model.TopologyDisabled {
		return nil, nil, model.Errorf(model.ErrStateForbidden, "已停用拓扑不可修改")
	}
	if active, err := s.HasActiveFit(id); err != nil {
		return nil, nil, err
	} else if active {
		return nil, nil, model.Errorf(model.ErrConflict,
			"拓扑被活动拟合任务引用，不可修改节点定义")
	}
	now := Now()
	nodes := buildNodes(req.Nodes)
	nodesJSON, err := json.Marshal(nodes)
	if err != nil {
		return nil, nil, err
	}
	paramCount := countParams(nodes)
	_, err = s.db.Exec(`
		UPDATE topologies SET description = ?, element_count = ?, param_count = ?,
			nodes_json = ?, updated_at = ? WHERE id = ?`,
		req.Description, len(nodes), paramCount, string(nodesJSON), now, id)
	if err != nil {
		return nil, nil, err
	}
	top.Description = req.Description
	top.ElementCount = len(nodes)
	top.ParamCount = paramCount
	top.UpdatedAt = now
	return top, nodes, nil
}

// SetTopologyStatus 迁移拓扑状态。
func (s *Store) SetTopologyStatus(id int64, status model.TopologyStatus) (*model.Topology, error) {
	now := Now()
	res, err := s.db.Exec(`UPDATE topologies SET status = ?, updated_at = ? WHERE id = ?`,
		status, now, id)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, model.Errorf(model.ErrNotFound, "拓扑 %d 不存在", id)
	}
	return s.GetTopology(id)
}

// buildNodes 把登记请求转换为带序号与 ID 的节点。
func buildNodes(reqs []model.NodeRequest) []model.ElementNode {
	nodes := make([]model.ElementNode, 0, len(reqs))
	for i, r := range reqs {
		nd := model.ElementNode{Order: i, Kind: r.Kind, Params: r.Params}
		if r.Kind == model.ElementParallel {
			nd.Parallel = make([]model.CircuitElement, 0, len(r.Parallel))
			for j, er := range r.Parallel {
				nd.Parallel = append(nd.Parallel, model.CircuitElement{
					Order: j, Kind: er.Kind, Params: er.Params,
				})
			}
		}
		nodes = append(nodes, nd)
	}
	return nodes
}

// countParams 统计节点序列的参数总数。
func countParams(nodes []model.ElementNode) int {
	n := 0
	for _, nd := range nodes {
		if nd.Kind == model.ElementParallel {
			for _, el := range nd.Parallel {
				n += len(el.Params)
			}
		} else {
			n += len(nd.Params)
		}
	}
	return n
}
