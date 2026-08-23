package topology

import (
	"encoding/json"
	"fmt"
	"strings"

	"task197-eisselect/internal/model"
)

// KindName 返回元件种类的人类可读名称。
func KindName(k model.ElementKind) string {
	switch k {
	case model.ElementResistor:
		return "电阻 R"
	case model.ElementCapacitor:
		return "电容 C"
	case model.ElementCPE:
		return "常相位角元件 Q(CPE)"
	case model.ElementWarburg:
		return "Warburg 扩散元件 W"
	case model.ElementParallel:
		return "并联组"
	default:
		return string(k)
	}
}

// Describe 生成电路的紧凑文本表示，例如 "R-(R||C)" 风格。
// 串联节点用 '-' 连接；并联组用 "(...||...)" 括起。
func Describe(nodes []model.ElementNode) string {
	parts := make([]string, 0, len(nodes))
	for _, nd := range nodes {
		if nd.Kind == model.ElementParallel {
			var inner []string
			for _, el := range nd.Parallel {
				inner = append(inner, elementShort(el))
			}
			parts = append(parts, "("+strings.Join(inner, "||")+")")
		} else {
			el := model.CircuitElement{Order: nd.Order, Kind: nd.Kind, Params: nd.Params}
			parts = append(parts, elementShort(el))
		}
	}
	return strings.Join(parts, "-")
}

// elementShort 生成单个元件的短记法，如 "R(50)"、"(R||C)"。
func elementShort(el model.CircuitElement) string {
	switch el.Kind {
	case model.ElementCPE:
		var y0, n float64
		for _, p := range el.Params {
			switch p.Name {
			case ParamY0:
				y0 = p.Initial
			case ParamN:
				n = p.Initial
			}
		}
		return fmt.Sprintf("Q(%.4g,%.3g)", y0, n)
	case model.ElementResistor:
		if len(el.Params) == 1 {
			return fmt.Sprintf("R(%.4g)", el.Params[0].Initial)
		}
		return string(el.Kind)
	default:
		return string(el.Kind)
	}
}

// ParamsSnapshot 是参数的可序列化快照，用于拟合迭代记录。
type ParamsSnapshot struct {
	Names  []string  `json:"names"`
	Values []float64 `json:"values"`
}

// EncodeParams 把参数名与值编码为 JSON 字符串。
func EncodeParams(names []string, values []float64) (string, error) {
	b, err := json.Marshal(ParamsSnapshot{Names: names, Values: values})
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// DecodeParams 从 JSON 字符串还原参数名与值。
func DecodeParams(s string) (ParamsSnapshot, error) {
	var ps ParamsSnapshot
	if s == "" {
		return ps, nil
	}
	if err := json.Unmarshal([]byte(s), &ps); err != nil {
		return ps, err
	}
	return ps, nil
}

// DefaultTopologies 返回两个内置参考拓扑，用于自检与演示：
//  1. R-(R||C)：单时间常数电路（Randles 简化）
//  2. R-(R||Q)：带常相位角元件的界面模型
//
// 内置拓扑可直接登记，保证 --smoke-test 有可用的候选模型。
func DefaultTopologies() []model.CreateTopologyRequest {
	return []model.CreateTopologyRequest{
		{
			Name:        "R-RC",
			Description: "单时间常数模型：溶液电阻串联 R||C 界面支路",
			Nodes: []model.NodeRequest{
				{Kind: model.ElementResistor, Params: []model.ElementParam{
					{Name: ParamR, Initial: 50, Lo: 1, Hi: 500, Fixed: false},
				}},
				{Kind: model.ElementParallel, Parallel: []model.ElementRequest{
					{Kind: model.ElementResistor, Params: []model.ElementParam{
						{Name: ParamR, Initial: 200, Lo: 10, Hi: 2000, Fixed: false},
					}},
					{Kind: model.ElementCapacitor, Params: []model.ElementParam{
						{Name: ParamC, Initial: 1e-4, Lo: 1e-6, Hi: 1e-1, Fixed: false},
					}},
				}},
			},
		},
		{
			Name:        "R-RQ",
			Description: "带常相位角元件的界面模型：溶液电阻串联 R||Q 支路，拟合中频半圆压扁",
			Nodes: []model.NodeRequest{
				{Kind: model.ElementResistor, Params: []model.ElementParam{
					{Name: ParamR, Initial: 50, Lo: 1, Hi: 500, Fixed: false},
				}},
				{Kind: model.ElementParallel, Parallel: []model.ElementRequest{
					{Kind: model.ElementResistor, Params: []model.ElementParam{
						{Name: ParamR, Initial: 200, Lo: 10, Hi: 2000, Fixed: false},
					}},
					{Kind: model.ElementCPE, Params: []model.ElementParam{
						{Name: ParamY0, Initial: 1e-3, Lo: 1e-6, Hi: 1e1, Fixed: false},
						{Name: ParamN, Initial: 0.8, Lo: 0.1, Hi: 1.0, Fixed: false},
					}},
				}},
			},
		},
	}
}
