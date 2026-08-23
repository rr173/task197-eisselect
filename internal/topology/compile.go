// Package topology 负责等效电路拓扑的解析、元件阻抗计算与参数向量管理。
//
// 电路模型：一串串联节点，每个节点是单元件（R/C/Q/W）或并联组（P）。
// 并联组内支路共享电压，组阻抗 = 1 / Σ(1/Zi)。典型模型：
//   - R-(R||C)：溶液电阻 + 界面 R||C（单时间常数 Randles 简化）
//   - R-Q(R||C)：溶液电阻 + 界面 CPE 并联电荷转移支路
//
// 元件阻抗：
//   - R:  Z = R
//   - C:  Z = 1/(jωC)
//   - Q:  Z = 1/(Y0·(jω)^n)（常相位角元件）
//   - W:  Z = σ/√ω·(1-j)（Warburg 扩散）
package topology

import (
	"fmt"
	"math"
	"sort"

	"task197-eisselect/internal/model"
	"task197-eisselect/internal/spectrum"
)

// 参数名常量，便于诊断与文档引用。
const (
	ParamR     = "R"
	ParamC     = "C"
	ParamY0    = "Y0"
	ParamN     = "n"
	ParamSigma = "sigma"
)

// ParamIndex 记录参数在参数向量中的索引。
type ParamIndex struct {
	NodeOrder    int // 所属节点
	ElementIdx   int // 并联组内支路下标（单元件节点为 0）
	ParamIdx     int // 支路内参数下标
	VectorIdx    int // 参数向量下标
	Name         string
}

// Compiled 是把 Topology 展开为可直接拟合的形态：
// 参数向量初始值、上下界、固定掩码与节点到参数的映射。
type Compiled struct {
	Topology *model.Topology
	Nodes    []model.ElementNode
	Names    []string
	Initial  []float64
	Lo       []float64
	Hi       []float64
	Fixed    []bool
	Indices  []ParamIndex
}

// Compile 把拓扑实体编译为拟合参数描述。
// 校验项：节点种类合法、同一支路内参数名唯一、边界非反转、
// 初始值在边界内、每个支路的参数数量与种类匹配。
// 不同支路的同名参数（如两个 R 元件）合法，参数向量名自动加序号。
func Compile(top *model.Topology, nodes []model.ElementNode) (*Compiled, error) {
	c := &Compiled{Topology: top, Nodes: nodes}
	for _, nd := range nodes {
		if nd.Kind == model.ElementParallel {
			if len(nd.Parallel) < 2 {
				return nil, model.Errorf(model.ErrInvalidInput,
					"并联组节点 %d 至少需要 2 个支路", nd.Order)
			}
			for _, el := range nd.Parallel {
				if err := validateElement(nd.Order, el); err != nil {
					return nil, err
				}
			}
		} else {
			el := model.CircuitElement{Order: nd.Order, Kind: nd.Kind, Params: nd.Params}
			if err := validateElement(nd.Order, el); err != nil {
				return nil, err
			}
		}
	}
	// 构造参数向量；跨支路同名参数追加 "_<出现次数>" 序号。
	nameCount := map[string]int{}
	appendParams := func(nodeOrder, elemIdx int, params []model.ElementParam) {
		for pi, p := range params {
			idx := len(c.Names)
			name := p.Name
			if n, exists := nameCount[p.Name]; exists {
				name = fmt.Sprintf("%s_%d", p.Name, n+1)
			}
			nameCount[p.Name]++
			c.Names = append(c.Names, name)
			c.Initial = append(c.Initial, p.Initial)
			c.Lo = append(c.Lo, p.Lo)
			c.Hi = append(c.Hi, p.Hi)
			c.Fixed = append(c.Fixed, p.Fixed)
			c.Indices = append(c.Indices, ParamIndex{
				NodeOrder: nodeOrder, ElementIdx: elemIdx, ParamIdx: pi,
				VectorIdx: idx, Name: p.Name,
			})
		}
	}
	for _, nd := range nodes {
		if nd.Kind == model.ElementParallel {
			for i, el := range nd.Parallel {
				appendParams(nd.Order, i, el.Params)
			}
		} else {
			appendParams(nd.Order, 0, nd.Params)
		}
	}
	if len(c.Names) == 0 {
		return nil, model.NewError(model.ErrInvalidInput, "拓扑没有任何可调参数")
	}
	sort.Slice(c.Nodes, func(i, j int) bool { return c.Nodes[i].Order < c.Nodes[j].Order })
	return c, nil
}

// validateElement 校验单个支路元件。
func validateElement(nodeOrder int, el model.CircuitElement) error {
	need := paramsForKind(el.Kind)
	if len(el.Params) != need {
		return model.Errorf(model.ErrInvalidInput,
			"节点 %d 类型 %s 需要 %d 个参数，实际 %d 个", nodeOrder, el.Kind, need, len(el.Params))
	}
	seen := map[string]int{}
	for _, p := range el.Params {
		if p.Lo > p.Hi {
			return model.Errorf(model.ErrBoundaryReversed,
				"节点 %d 参数 %s 边界反转：lo=%v > hi=%v", nodeOrder, p.Name, p.Lo, p.Hi)
		}
		if !p.Fixed && (p.Initial < p.Lo || p.Initial > p.Hi) {
			return model.Errorf(model.ErrInvalidInput,
				"节点 %d 参数 %s 初始值 %v 不在边界 [%v,%v] 内", nodeOrder, p.Name, p.Initial, p.Lo, p.Hi)
		}
		if _, dup := seen[p.Name]; dup {
			return model.Errorf(model.ErrInvalidInput, "节点 %d 内参数名 %s 重复", nodeOrder, p.Name)
		}
		seen[p.Name]++
	}
	return nil
}

// paramsForKind 返回元件种类要求的参数个数。
func paramsForKind(k model.ElementKind) int {
	switch k {
	case model.ElementResistor, model.ElementCapacitor, model.ElementWarburg:
		return 1
	case model.ElementCPE:
		return 2
	default:
		return 0
	}
}

// FreeParamCount 返回非固定参数数量。
func (c *Compiled) FreeParamCount() int {
	n := 0
	for _, f := range c.Fixed {
		if !f {
			n++
		}
	}
	return n
}

// ElementImpedance 计算支路元件在角频率 omega 下的复阻抗。
// params 按元件声明顺序给出该元件的参数值。
func ElementImpedance(kind model.ElementKind, params []float64, omega float64) (spectrum.Complex, error) {
	switch kind {
	case model.ElementResistor:
		if params[0] < 0 {
			return spectrum.C(0, 0), model.NewError(model.ErrInvalidInput, "电阻参数非法")
		}
		return spectrum.C(params[0], 0), nil
	case model.ElementCapacitor:
		// Z = 1/(jωC) = -j/(ωC)
		if params[0] <= 0 || omega <= 0 {
			return spectrum.C(0, 0), model.NewError(model.ErrInvalidInput, "电容参数非法")
		}
		return spectrum.C(0, -1/(omega*params[0])), nil
	case model.ElementCPE:
		// Z = 1/(Y0·(jω)^n)
		y0, n := params[0], params[1]
		if y0 <= 0 || n < 0 || n > 1 || omega <= 0 {
			return spectrum.C(0, 0), model.NewError(model.ErrInvalidInput, "CPE 参数非法")
		}
		return spectrum.C(1, 0).Div(spectrum.PowJ(omega, n).Mul(spectrum.C(y0, 0))), nil
	case model.ElementWarburg:
		// Z = σ/√ω · (1 - j)
		sig := params[0]
		if sig <= 0 || omega <= 0 {
			return spectrum.C(0, 0), model.NewError(model.ErrInvalidInput, "Warburg 参数非法")
		}
		s := sig / math.Sqrt(omega)
		return spectrum.C(s, -s), nil
	default:
		return spectrum.C(0, 0), model.Errorf(model.ErrInvalidInput, "未知元件种类 %s", kind)
	}
}

// Evaluate 计算整条串联电路在频率 f 下的复阻抗。
// x 为完整参数向量；返回前会把每个参数钳制到边界（箱约束）。
func (c *Compiled) Evaluate(freq float64, x []float64) spectrum.Complex {
	if freq <= 0 {
		return spectrum.C(math.NaN(), math.NaN())
	}
	omega := 2 * math.Pi * freq
	total := spectrum.C(0, 0)
	for _, nd := range c.Nodes {
		z, ok := c.nodeImpedance(nd, x, omega)
		if !ok {
			return spectrum.C(math.NaN(), math.NaN())
		}
		total = total.Add(z)
	}
	return total
}

// nodeImpedance 计算节点阻抗：单元件直接求值，并联组按导纳并联。
func (c *Compiled) nodeImpedance(nd model.ElementNode, x []float64, omega float64) (spectrum.Complex, bool) {
	if nd.Kind == model.ElementParallel {
		// Z = 1 / Σ(1/Zi)
		yTotal := spectrum.C(0, 0)
		for i, el := range nd.Parallel {
			vals := make([]float64, len(el.Params))
			for pi := range el.Params {
				vals[pi] = c.paramValue(nd.Order, i, pi, x)
			}
			z, err := ElementImpedance(el.Kind, vals, omega)
			if err != nil {
				return spectrum.C(0, 0), false
			}
			if z.Abs() == 0 {
				return spectrum.C(0, 0), false
			}
			yTotal = yTotal.Add(spectrum.C(1, 0).Div(z))
		}
		if yTotal.Abs() == 0 {
			return spectrum.C(0, 0), false
		}
		return spectrum.C(1, 0).Div(yTotal), true
	}
	vals := make([]float64, len(nd.Params))
	for pi := range nd.Params {
		vals[pi] = c.paramValue(nd.Order, 0, pi, x)
	}
	z, err := ElementImpedance(nd.Kind, vals, omega)
	if err != nil {
		return spectrum.C(0, 0), false
	}
	return z, true
}

// paramValue 取支路参数的当前值：非固定参数来自向量 x，固定参数用初始值。
// 返回前钳制到边界，保证拟合过程不会越过物理约束。
func (c *Compiled) paramValue(nodeOrder, elemIdx, paramIdx int, x []float64) float64 {
	for _, pi := range c.Indices {
		if pi.NodeOrder == nodeOrder && pi.ElementIdx == elemIdx && pi.ParamIdx == paramIdx {
			if c.Fixed[pi.VectorIdx] {
				return c.Initial[pi.VectorIdx]
			}
			return clamp(x[pi.VectorIdx], c.Lo[pi.VectorIdx], c.Hi[pi.VectorIdx])
		}
	}
	return 0
}

// clamp 把 v 钳制到 [lo, hi]。
func clamp(v, lo, hi float64) float64 {
	return math.Max(lo, math.Min(hi, v))
}

// Project 把任意向量 x 投影回边界内（钳制）。
func (c *Compiled) Project(x []float64) []float64 {
	out := make([]float64, len(x))
	for i := range x {
		out[i] = clamp(x[i], c.Lo[i], c.Hi[i])
	}
	return out
}
