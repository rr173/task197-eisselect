package spectrum

import "math"

// Complex 是复数阻抗的极简实现。使用 float64 实部/虚部表示，
// 提供电化学阻抗谱计算所需的加减乘除与极坐标转换。
type Complex struct {
	Re float64
	Im float64
}

// C 构造一个复数。
func C(re, im float64) Complex { return Complex{Re: re, Im: im} }

// Add 返回 z + o。
func (z Complex) Add(o Complex) Complex {
	return Complex{Re: z.Re + o.Re, Im: z.Im + o.Im}
}

// Sub 返回 z - o。
func (z Complex) Sub(o Complex) Complex {
	return Complex{Re: z.Re - o.Re, Im: z.Im - o.Im}
}

// Mul 返回 z * o（复数乘法）。
func (z Complex) Mul(o Complex) Complex {
	return Complex{
		Re: z.Re*o.Re - z.Im*o.Im,
		Im: z.Re*o.Im + z.Im*o.Re,
	}
}

// Div 返回 z / o。除数为零时返回 Inf 分量（调用方负责校验边界）。
func (z Complex) Div(o Complex) Complex {
	den := o.Re*o.Re + o.Im*o.Im
	if den == 0 {
		return Complex{Re: math.Inf(1), Im: math.Inf(1)}
	}
	return Complex{
		Re: (z.Re*o.Re + z.Im*o.Im) / den,
		Im: (z.Im*o.Re - z.Re*o.Im) / den,
	}
}

// Conj 返回共轭复数。
func (z Complex) Conj() Complex { return Complex{Re: z.Re, Im: -z.Im} }

// Abs 返回模长。
func (z Complex) Abs() float64 { return math.Hypot(z.Re, z.Im) }

// Phase 返回辐角（弧度）。
func (z Complex) Phase() float64 { return math.Atan2(z.Im, z.Re) }

// J 返回虚数单位乘以实数 x：j*x。
func J(x float64) Complex { return Complex{Re: 0, Im: x} }

// ExpJ 返回 e^{jθ} = cosθ + j·sinθ。
func ExpJ(theta float64) Complex {
	return Complex{Re: math.Cos(theta), Im: math.Sin(theta)}
}

// PowJ 计算 (j·x)^n，其中 n 为实数指数（用于常相位角元件）。
func PowJ(x, n float64) Complex {
	r := math.Pow(x, n)
	return Complex{
		Re: r * math.Cos(n*math.Pi/2),
		Im: r * math.Sin(n*math.Pi/2),
	}
}
