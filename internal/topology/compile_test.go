package topology

import (
	"math"
	"testing"

	"task197-eisselect/internal/model"
)

func TestCompileRRC(t *testing.T) {
	top := &model.Topology{ID: 1, Name: "R-RC"}
	nodes := []model.ElementNode{
		{Order: 0, Kind: model.ElementResistor, Params: []model.ElementParam{
			{Name: ParamR, Initial: 50, Lo: 1, Hi: 500}}},
		{Order: 1, Kind: model.ElementParallel, Parallel: []model.CircuitElement{
			{Order: 0, Kind: model.ElementResistor, Params: []model.ElementParam{
				{Name: ParamR, Initial: 200, Lo: 10, Hi: 2000}}},
			{Order: 1, Kind: model.ElementCapacitor, Params: []model.ElementParam{
				{Name: ParamC, Initial: 1e-4, Lo: 1e-6, Hi: 1e-1}}},
		}},
	}
	c, err := Compile(top, nodes)
	if err != nil {
		t.Fatalf("Compile 失败: %v", err)
	}
	if c.FreeParamCount() != 3 {
		t.Fatalf("自由参数数应为 3，实际 %d", c.FreeParamCount())
	}
	// 高频极限：Z → R1 = 50
	z := c.Evaluate(1e6, c.Initial)
	if math.Abs(z.Re-50) > 1e-6 {
		t.Fatalf("高频实部应≈50，实际 %v", z.Re)
	}
	// 低频极限：Z → R1 + R2 = 250
	zl := c.Evaluate(1e-6, c.Initial)
	if math.Abs(zl.Re-250) > 1e-3 {
		t.Fatalf("低频实部应≈250，实际 %v", zl.Re)
	}
}

func TestCompileRejectsBoundaryReversed(t *testing.T) {
	top := &model.Topology{ID: 1, Name: "bad"}
	nodes := []model.ElementNode{
		{Order: 0, Kind: model.ElementResistor, Params: []model.ElementParam{
			{Name: ParamR, Initial: 50, Lo: 500, Hi: 1}}}, // 边界反转
	}
	_, err := Compile(top, nodes)
	if err == nil {
		t.Fatal("期望边界反转被拒绝")
	}
}

func TestCompileAllowsSameNameAcrossElements(t *testing.T) {
	top := &model.Topology{ID: 1, Name: "multi-R"}
	nodes := []model.ElementNode{
		{Order: 0, Kind: model.ElementResistor, Params: []model.ElementParam{
			{Name: ParamR, Initial: 10, Lo: 1, Hi: 100}}},
		{Order: 1, Kind: model.ElementResistor, Params: []model.ElementParam{
			{Name: ParamR, Initial: 20, Lo: 1, Hi: 100}}},
	}
	c, err := Compile(top, nodes)
	if err != nil {
		t.Fatalf("Compile 失败: %v", err)
	}
	if len(c.Names) != 2 {
		t.Fatalf("参数名应自动去重编号，实际 %v", c.Names)
	}
	if c.Names[0] != "R" || c.Names[1] != "R_2" {
		t.Fatalf("参数名编号错误: %v", c.Names)
	}
}

func TestElementImpedance(t *testing.T) {
	// C 元件：Z = -j/(ωC)，f=1kHz C=1e-6 → ω=2π×1e3，Z = -j/0.00628 ≈ -j159
	z, err := ElementImpedance(model.ElementCapacitor, []float64{1e-6}, 2*math.Pi*1e3)
	if err != nil {
		t.Fatalf("C 阻抗失败: %v", err)
	}
	if math.Abs(z.Im+159.15) > 1 {
		t.Fatalf("C 阻抗虚部应≈-159.15，实际 %v", z.Im)
	}
	// R 元件
	zr, err := ElementImpedance(model.ElementResistor, []float64{100}, 1)
	if err != nil {
		t.Fatalf("R 阻抗失败: %v", err)
	}
	if zr.Re != 100 {
		t.Fatalf("R 阻抗实部应 100，实际 %v", zr.Re)
	}
}
