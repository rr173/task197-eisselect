package service

import (
	"fmt"
	"strings"

	"task197-eisselect/internal/model"
	"task197-eisselect/internal/topology"
)

// CreateTopology 登记拓扑：编译校验（参数边界、种类、初始值）后入库。
func (a *App) CreateTopology(req model.CreateTopologyRequest) (*model.Topology, []model.ElementNode, error) {
	// 编译校验在创建前执行，保证入库的都是可拟合拓扑。
	top := &model.Topology{Name: req.Name, Status: model.TopologyRunnable}
	nodes := make([]model.ElementNode, 0, len(req.Nodes))
	for i, nr := range req.Nodes {
		nd := model.ElementNode{Order: i, Kind: nr.Kind, Params: nr.Params}
		if nr.Kind == model.ElementParallel {
			nd.Parallel = make([]model.CircuitElement, 0, len(nr.Parallel))
			for j, er := range nr.Parallel {
				nd.Parallel = append(nd.Parallel, model.CircuitElement{
					Order: j, Kind: er.Kind, Params: er.Params,
				})
			}
		}
		nodes = append(nodes, nd)
	}
	if _, err := topology.Compile(top, nodes); err != nil {
		return nil, nil, err
	}
	return a.Store.CreateTopology(req)
}

// GetTopology 查询拓扑。
func (a *App) GetTopology(id int64) (*model.Topology, error) {
	return a.Store.GetTopology(id)
}

// GetTopologyNodes 查询拓扑节点序列。
func (a *App) GetTopologyNodes(id int64) ([]model.ElementNode, error) {
	if _, err := a.Store.GetTopology(id); err != nil {
		return nil, err
	}
	return a.Store.GetNodes(id)
}

// ListTopologies 列出拓扑。
func (a *App) ListTopologies() ([]model.Topology, error) {
	return a.Store.ListTopologies()
}

// UpdateTopology 更新拓扑：编译校验新节点定义后覆盖式写入。
//
// 引用保护：拓扑被 queued/running 拟合任务引用时禁止修改节点定义。
// 否则任务后续 fitContext 重新编译得到的模型（参数向量形状、边界、
// 元件种类）会与任务创建时的拓扑不一致，导致参数向量错配或静默错配。
// 已停用拓扑同样不可修改（终态）。需要修订请登记新拓扑。
func (a *App) UpdateTopology(id int64, req model.UpdateTopologyRequest) (*model.Topology, []model.ElementNode, error) {
	top, err := a.Store.GetTopology(id)
	if err != nil {
		return nil, nil, err
	}
	if top.Status == model.TopologyDisabled {
		return nil, nil, model.Errorf(model.ErrStateForbidden, "已停用拓扑不可修改")
	}
	if active, err := a.Store.HasActiveFit(id); err != nil {
		return nil, nil, err
	} else if active {
		tasks, _ := a.Store.ListActiveFitTasks(id)
		ids := make([]string, 0, len(tasks))
		for _, t := range tasks {
			ids = append(ids, fmt.Sprintf("#%d(%s)", t.ID, t.Status))
		}
		return nil, nil, model.Errorf(model.ErrConflict,
			"拓扑被活动拟合任务引用 %s，不可修改节点定义（请登记新拓扑）", strings.Join(ids, ", "))
	}
	nodes := make([]model.ElementNode, 0, len(req.Nodes))
	for i, nr := range req.Nodes {
		nd := model.ElementNode{Order: i, Kind: nr.Kind, Params: nr.Params}
		if nr.Kind == model.ElementParallel {
			nd.Parallel = make([]model.CircuitElement, 0, len(nr.Parallel))
			for j, er := range nr.Parallel {
				nd.Parallel = append(nd.Parallel, model.CircuitElement{
					Order: j, Kind: er.Kind, Params: er.Params,
				})
			}
		}
		nodes = append(nodes, nd)
	}
	if _, err := topology.Compile(top, nodes); err != nil {
		return nil, nil, err
	}
	return a.Store.UpdateTopology(id, req)
}

// DisableTopology 停用拓扑。停用是终态；拟合失败拓扑可修订后重新激活。
//
// 引用保护：拓扑被 queued/running 拟合任务引用时不可停用，
// 否则活动任务将引用一个已停用的拓扑，处于不一致状态。
func (a *App) DisableTopology(id int64) (*model.Topology, error) {
	top, err := a.Store.GetTopology(id)
	if err != nil {
		return nil, err
	}
	if top.Status == model.TopologyDisabled {
		return top, nil
	}
	if top.Status != model.TopologyRunnable && top.Status != model.TopologyFailed {
		return nil, model.Errorf(model.ErrStateForbidden,
			"拓扑状态 %s 不可停用", top.Status)
	}
	if active, err := a.Store.HasActiveFit(id); err != nil {
		return nil, err
	} else if active {
		tasks, _ := a.Store.ListActiveFitTasks(id)
		ids := make([]string, 0, len(tasks))
		for _, t := range tasks {
			ids = append(ids, fmt.Sprintf("#%d(%s)", t.ID, t.Status))
		}
		return nil, model.Errorf(model.ErrConflict,
			"拓扑被活动拟合任务引用 %s，不可停用", strings.Join(ids, ", "))
	}
	return a.Store.SetTopologyStatus(id, model.TopologyDisabled)
}

// RecoverTopology 把 failed 拓扑恢复为可运行（修订后重新激活）。
func (a *App) RecoverTopology(id int64) (*model.Topology, error) {
	top, err := a.Store.GetTopology(id)
	if err != nil {
		return nil, err
	}
	if top.Status == model.TopologyRunnable {
		return top, nil
	}
	if top.Status != model.TopologyFailed {
		return nil, model.Errorf(model.ErrStateForbidden,
			"只有 failed 拓扑可恢复，当前 %s", top.Status)
	}
	return a.Store.SetTopologyStatus(id, model.TopologyRunnable)
}

// EvaluateImpedance 按给定参数计算拓扑在指定频率下的复阻抗（预览用途）。
func (a *App) EvaluateImpedance(topologyID int64, freqHz float64, values []float64) (float64, float64, error) {
	top, err := a.Store.GetTopology(topologyID)
	if err != nil {
		return 0, 0, err
	}
	nodes, err := a.Store.GetNodes(topologyID)
	if err != nil {
		return 0, 0, err
	}
	compiled, err := topology.Compile(top, nodes)
	if err != nil {
		return 0, 0, err
	}
	if len(values) != len(compiled.Names) {
		return 0, 0, model.Errorf(model.ErrInvalidInput,
			"参数数量不匹配：需要 %d 个，实际 %d 个", len(compiled.Names), len(values))
	}
	z := compiled.Evaluate(freqHz, values)
	return z.Re, z.Im, nil
}
