package fitting

import (
	"math"
	"math/rand"

	"task197-eisselect/internal/model"
	"task197-eisselect/internal/topology"
)

// SynthParams 描述合成谱的物理参数。
type SynthParams struct {
	Rs   float64 // 溶液电阻 Ω
	Rct  float64 // 电荷转移电阻 Ω
	Cdl  float64 // 双电层电容 F
	CPEY0 float64 // CPE 导纳系数
	CPEN  float64 // CPE 指数
}

// SynthesizeSpectrum 按 R-(R||Q) 模型合成对数均匀采样的阻抗谱。
// 频率范围 [fLo, fHi]，每十倍频 pointsPerDecade 个点。
// 若 noiseStd > 0，对实部与虚部叠加高斯噪声（相对模长比例）。
//
// 该函数用于 --smoke-test 构造可复现的样例数据，确保拟合流程
// 有确定的输入与可断言的收敛结果。
func SynthesizeSpectrum(p SynthParams, fLo, fHi float64, pointsPerDecade int,
	noiseStd float64, seed int64) []model.Point {
	rng := rand.New(rand.NewSource(seed))
	n := int(math.Ceil(math.Log10(fHi/fLo) * float64(pointsPerDecade)))
	if n < 4 {
		n = 4
	}
	points := make([]model.Point, 0, n)
	for i := 0; i < n; i++ {
		f := fLo * math.Pow(10, float64(i)/float64(pointsPerDecade))
		zc := synthImpedance(p, f)
		re, im := real(zc), imag(zc)
		if noiseStd > 0 {
			mag := math.Hypot(re, im)
			re += rng.NormFloat64() * noiseStd * mag
			im += rng.NormFloat64() * noiseStd * mag
		}
		points = append(points, model.Point{
			FrequencyHz: roundFreq(f),
			Real:        re,
			Imag:        im,
		})
	}
	return points
}

// synthImpedance 计算 R-(R||Q) 电路的复阻抗：
//
//	Z = Rs + 1/( 1/Rct + Y0·(jω)^n )
func synthImpedance(p SynthParams, freq float64) complex128 {
	omega := 2 * math.Pi * freq
	jw := complex(0, omega)
	yCPE := complex(p.CPEY0, 0) * complexPow(jw, p.CPEN)
	yRct := complex(1/p.Rct, 0)
	zBranch := complex(1, 0) / (yRct + yCPE)
	return complex(p.Rs, 0) + zBranch
}

// complexPow 计算 z^n，n ∈ [0,1]。
func complexPow(z complex128, n float64) complex128 {
	r := math.Hypot(real(z), imag(z))
	th := math.Atan2(imag(z), real(z))
	rp := math.Pow(r, n)
	return complex(rp*math.Cos(n*th), rp*math.Sin(n*th))
}

// roundFreq 把频率圆整到 6 位有效数字，保持谱点干净可读。
func roundFreq(f float64) float64 {
	if f <= 0 {
		return f
	}
	exp := math.Floor(math.Log10(f))
	scale := math.Pow(10, exp-5)
	return math.Round(f/scale) * scale
}

// ReferenceSynth 返回 smoke 测试使用的默认合成参数。
func ReferenceSynth() SynthParams {
	return SynthParams{
		Rs:    55.0,
		Rct:   220.0,
		Cdl:   0,
		CPEY0: 1.2e-3,
		CPEN:  0.82,
	}
}

// DefaultSpectrumLo / Hi / PerDecade 是合成谱的默认采样范围。
const (
	DefaultSpectrumLo = 0.1
	DefaultSpectrumHi = 100000.0
	DefaultPerDecade  = 8
)

// EvaluateSynthTopology 用合成谱真值构造一个拓扑，供对照检查。
// 返回拓扑与真值参数向量（按节点顺序）。
func EvaluateSynthTopology() (*topology.Compiled, []float64) {
	p := ReferenceSynth()
	top := &model.Topology{ID: 1, Name: "R-RQ", Status: model.TopologyRunnable}
	nodes := []model.ElementNode{
		{Order: 0, Kind: model.ElementResistor, Params: []model.ElementParam{
			{Name: topology.ParamR, Initial: p.Rs, Lo: 1, Hi: 1000, Fixed: false},
		}},
		{Order: 1, Kind: model.ElementParallel, Parallel: []model.CircuitElement{
			{Order: 0, Kind: model.ElementResistor, Params: []model.ElementParam{
				{Name: topology.ParamR, Initial: p.Rct, Lo: 10, Hi: 2000, Fixed: false},
			}},
			{Order: 1, Kind: model.ElementCPE, Params: []model.ElementParam{
				{Name: topology.ParamY0, Initial: p.CPEY0, Lo: 1e-6, Hi: 1, Fixed: false},
				{Name: topology.ParamN, Initial: p.CPEN, Lo: 0.1, Hi: 1.0, Fixed: false},
			}},
		}},
	}
	c, err := topology.Compile(top, nodes)
	if err != nil {
		return nil, nil
	}
	return c, c.Initial
}
