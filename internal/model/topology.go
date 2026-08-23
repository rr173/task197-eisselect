package model

import "time"

// TopologyStatus 描述等效电路拓扑的生命周期。
//
// 状态机：draft(草稿) → runnable(可运行) → failed(拟合失败) / disabled(已停用)
// 拓扑被拟合任务引用后不得直接修改元件定义，只能通过新版本登记。
type TopologyStatus string

const (
	TopologyDraft     TopologyStatus = "draft"
	TopologyRunnable  TopologyStatus = "runnable"
	TopologyFailed    TopologyStatus = "failed"
	TopologyDisabled  TopologyStatus = "disabled"
)

// Topology 是一个候选等效电路。电路由一串串联元件组成，
// 元件种类支持 R（电阻）、C（电容）、Q（常相位角元件 CPE）、
// W（Warburg 扩散阻抗）。
type Topology struct {
	ID           int64          `json:"id"`
	Name         string         `json:"name"`
	Description  string         `json:"description"`
	Status       TopologyStatus `json:"status"`
	ElementCount int            `json:"element_count"`
	ParamCount   int            `json:"param_count"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

// ElementKind 枚举电路节点类型。
type ElementKind string

const (
	ElementResistor  ElementKind = "R" // 纯电阻：Z = R
	ElementCapacitor ElementKind = "C" // 理想电容：Z = 1/(jωC)
	ElementCPE       ElementKind = "Q" // 常相位角元件：Z = 1/(Y0·(jω)^n)
	ElementWarburg   ElementKind = "W" // Warburg 扩散：Z = σ/√ω·(1-j)
	ElementParallel  ElementKind = "P" // 并联组节点（组内元件共享电压）
)

// ElementParam 描述电路元件的一个可调参数及其物理边界。
// 边界在拟合时作为箱约束作用于参数，边界反转（lo > hi）属于非法输入。
type ElementParam struct {
	Name    string  `json:"name"`
	Initial float64 `json:"initial"`
	Lo      float64 `json:"lo"`
	Hi      float64 `json:"hi"`
	Fixed   bool    `json:"fixed"`
}

// CircuitElement 是并联组内的一个支路元件。
// Params 顺序即参数向量中的元素顺序；所有元件的非固定参数
// 串联起来构成拟合参数向量。
type CircuitElement struct {
	ID         int64          `json:"id"`
	TopologyID int64          `json:"topology_id"`
	Order      int            `json:"order"`
	Kind       ElementKind    `json:"kind"`
	Params     []ElementParam `json:"params"`
}

// ElementNode 是拓扑中的一个节点：可以是单元件节点，
// 也可以是并联组节点（Kind = ElementParallel，Parallel 为组内支路）。
// 全部节点按 Order 串联构成电路。
type ElementNode struct {
	ID         int64             `json:"id"`
	TopologyID int64             `json:"topology_id"`
	Order      int               `json:"order"`
	Kind       ElementKind       `json:"kind"`
	Params     []ElementParam    `json:"params"`
	Parallel   []CircuitElement  `json:"parallel,omitempty"`
}

// CreateTopologyRequest 是登记拓扑的入参。
type CreateTopologyRequest struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Nodes       []NodeRequest   `json:"nodes"`
}

// NodeRequest 是单个节点的登记描述：单元件或并联组。
type NodeRequest struct {
	Kind     ElementKind     `json:"kind"`
	Params   []ElementParam  `json:"params"`
	Parallel []ElementRequest `json:"parallel,omitempty"`
}

// ElementRequest 是并联组内单个支路元件的登记描述。
type ElementRequest struct {
	Kind   ElementKind    `json:"kind"`
	Params []ElementParam `json:"params"`
}

// UpdateTopologyRequest 允许调整拓扑的描述与节点定义。
// 已经处于 failed 状态的拓扑可以修订后重新激活；已停用拓扑不可再改。
type UpdateTopologyRequest struct {
	Description string        `json:"description"`
	Nodes       []NodeRequest `json:"nodes"`
}
