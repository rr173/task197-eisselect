package fitting

import (
	"math"

	"task197-eisselect/internal/topology"
)

// LMResult 是 Levenberg-Marquardt 迭代的输出。
type LMResult struct {
	Params       []float64
	Objective    float64
	Iterations   int
	Converged    bool
	BoundaryHit  bool // 参数被边界钳制且梯度仍指向边界外 → 边界冲突
	Message      string
	History      []LMStep // 迭代历史（供快照持久化）
}

// LMStep 记录单次迭代快照。
type LMStep struct {
	IterNo    int
	Objective float64
	Params    []float64
	StepNorm  float64
}

// LMOptions 控制迭代终止条件。
type LMOptions struct {
	MaxIter     int
	FTol        float64 // 目标函数相对下降阈值
	XTol        float64 // 参数步长阈值
	LambdaInit  float64
	LambdaMin   float64
	LambdaMax   float64
	GradTol     float64 // 梯度范数阈值
	StepH       float64 // 数值雅可比差分步长
}

// DefaultOptions 返回默认迭代参数。
func DefaultOptions() LMOptions {
	return LMOptions{
		MaxIter:    100,
		FTol:       1e-9,
		XTol:       1e-10,
		LambdaInit: 1e-3,
		LambdaMin:  1e-12,
		LambdaMax:  1e12,
		GradTol:    1e-8,
		StepH:      1e-6,
	}
}

// Solve 运行带箱约束的 Levenberg-Marquardt 拟合。
//
// 算法要点：
//  1. 每步先用数值雅可比构造法方程 (JᵀJ + λI)·δ = -Jᵀr；
//  2. 尝试步：候选点钳制到边界后计算目标；
//  3. 目标下降则接受步并减小 λ，否则增大 λ 重试；
//  4. 连续多步被钳制且梯度指向边界外 → 判定 BoundaryHit；
//  5. 迭代历史写入 Result.History，供上层持久化为迭代快照。
func Solve(obj *Objective, compiled *topology.Compiled, x0 []float64, opts LMOptions) LMResult {
	x := compiled.Project(x0)
	fCur := obj.Value(x)
	lambda := opts.LambdaInit
	res := LMResult{Params: clone(x), Objective: fCur}

	// 记录初始快照。
	res.History = append(res.History, LMStep{
		IterNo: 0, Objective: fCur, Params: clone(x), StepNorm: 0,
	})

	free := compiled.FreeParamCount()
	if free == 0 {
		res.Message = "没有可调参数，跳过优化"
		res.Converged = true
		return res
	}

	prev := fCur
	for iter := 1; iter <= opts.MaxIter; iter++ {
		grad := obj.Gradient(x, opts.StepH)
		if norm(grad) < opts.GradTol {
			res.Converged = true
			res.Message = "梯度范数低于阈值，收敛"
			break
		}

		J := jacobian(obj, compiled, x, opts.StepH)
		// 法方程（仅自由参数维度）。
		idx := freeIndexes(compiled)
		n := len(idx)
		jtj := mat(n, n)
		jtr := make([]float64, n)
		r := obj.Residuals(x)
		for a := 0; a < n; a++ {
			for b := 0; b < n; b++ {
				var s float64
				for k := range r {
					s += J[k][idx[a]] * J[k][idx[b]]
				}
				jtj[a][b] = s
			}
			var s float64
			for k := range r {
				s += J[k][idx[a]] * r[k]
			}
			jtr[a] = s
		}

		accepted := false
		for {
			// (JᵀJ + λI)δ = -Jᵀr
			A := mat(n, n)
			for a := 0; a < n; a++ {
				for b := 0; b < n; b++ {
					A[a][b] = jtj[a][b]
				}
				A[a][a] += lambda
			}
			delta, ok := solveLinear(A, jtr, n)
			if !ok {
				lambda = growLambda(lambda, opts)
				if lambda >= opts.LambdaMax {
					res.Message = "法方程不可解且 λ 达到上限"
					break
				}
				continue
			}

			xTry := clone(x)
			for a := 0; a < n; a++ {
				xTry[idx[a]] -= delta[a]
			}
			xTry = compiled.Project(xTry)
			fTry := obj.Value(xTry)

			if fTry < fCur {
				// 接受步。
				x = xTry
				prev = fCur
				fCur = fTry
				lambda = math.Max(lambda*0.5, opts.LambdaMin)
				accepted = true
				break
			}
			lambda = growLambda(lambda, opts)
			if lambda >= opts.LambdaMax {
				break
			}
		}

		res.History = append(res.History, LMStep{
			IterNo:    iter,
			Objective: fCur,
			Params:    clone(x),
			StepNorm:  math.Abs(prev - fCur),
		})

		if !accepted {
			// λ 饱和无法下降：若参数贴边界且梯度指向边界外 → 边界冲突；
			// 否则视为数值收敛（在数值精度内不再改善）。
			if atBoundary(grad, x, compiled, idx) {
				res.BoundaryHit = true
				res.Message = "参数贴边界且梯度指向边界外，判定边界冲突"
			} else {
				res.Converged = true
				res.Message = "λ 饱和停止（近似收敛）"
			}
			break
		}
		if math.Abs(prev-fCur) <= opts.FTol*(math.Abs(fCur)+1e-12) {
			if atBoundary(grad, x, compiled, idx) {
				res.BoundaryHit = true
				res.Message = "收敛停滞且参数贴边界，判定边界冲突"
			} else {
				res.Converged = true
				res.Message = "目标函数相对下降低于阈值，收敛"
			}
			break
		}
		prev = fCur
	}

	res.Params = x
	res.Objective = fCur
	res.Iterations = len(res.History) - 1
	if !res.Converged && !res.BoundaryHit && res.Message == "" {
		res.Message = "达到最大迭代次数"
	}
	return res
}

// atBoundary 检查是否有自由参数被钳制在边界上且梯度指向边界外。
// 梯度指向边界外：沿边界外方向目标函数增大（即最优解越过边界）。
func atBoundary(grad, x []float64, compiled *topology.Compiled, idx []int) bool {
	const tol = 1e-9
	for _, vi := range idx {
		if math.Abs(x[vi]-compiled.Lo[vi]) <= tol*(math.Abs(compiled.Lo[vi])+1) {
			if grad[vi] > 1e-12 { // 增大 x 会增大目标 → 下界冲突
				return true
			}
		}
		if math.Abs(x[vi]-compiled.Hi[vi]) <= tol*(math.Abs(compiled.Hi[vi])+1) {
			if grad[vi] < -1e-12 { // 减小 x 会增大目标 → 上界冲突
				return true
			}
		}
	}
	return false
}

// freeIndexes 返回自由参数在完整参数向量中的下标。
func freeIndexes(compiled *topology.Compiled) []int {
	var idx []int
	for i, f := range compiled.Fixed {
		if !f {
			idx = append(idx, i)
		}
	}
	return idx
}

func growLambda(lambda float64, opts LMOptions) float64 {
	return math.Min(lambda*10, opts.LambdaMax)
}

func norm(v []float64) float64 {
	s := 0.0
	for _, x := range v {
		s += x * x
	}
	return math.Sqrt(s)
}

func mat(n, m int) [][]float64 {
	out := make([][]float64, n)
	for i := range out {
		out[i] = make([]float64, m)
	}
	return out
}

// solveLinear 用高斯消元解线性方程组 A·x = b，返回解与可解性。
func solveLinear(A [][]float64, b []float64, n int) ([]float64, bool) {
	// 增广矩阵。
	M := mat(n, n+1)
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			M[i][j] = A[i][j]
		}
		M[i][n] = b[i]
	}
	const eps = 1e-14
	for col := 0; col < n; col++ {
		// 选主元。
		pivot := col
		for r := col + 1; r < n; r++ {
			if math.Abs(M[r][col]) > math.Abs(M[pivot][col]) {
				pivot = r
			}
		}
		if math.Abs(M[pivot][col]) < eps {
			return nil, false
		}
		M[col], M[pivot] = M[pivot], M[col]
		// 归一化。
		d := M[col][col]
		for j := col; j <= n; j++ {
			M[col][j] /= d
		}
		// 消去其它行。
		for r := 0; r < n; r++ {
			if r == col {
				continue
			}
			f := M[r][col]
			if math.Abs(f) < eps {
				continue
			}
			for j := col; j <= n; j++ {
				M[r][j] -= f * M[col][j]
			}
		}
	}
	x := make([]float64, n)
	for i := 0; i < n; i++ {
		x[i] = M[i][n]
	}
	return x, true
}
