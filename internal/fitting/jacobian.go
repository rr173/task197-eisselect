package fitting

import "task197-eisselect/internal/topology"

// jacobian 计算目标残差向量对自由参数的数值雅可比矩阵。
// 行数 = 2×未屏蔽点数，列数 = 完整参数向量长度；
// 固定参数列保持 0（求解时会被 freeIndexes 跳过）。
//
// 使用前向差分：J[k][i] = (r_k(x + h·e_i) - r_k(x)) / h。
func jacobian(obj *Objective, compiled *topology.Compiled, x []float64, h float64) [][]float64 {
	r0 := obj.Residuals(x)
	J := make([][]float64, len(r0))
	for k := range J {
		J[k] = make([]float64, len(x))
	}
	for i := range x {
		if compiled.Fixed[i] {
			continue
		}
		xp := clone(x)
		xp[i] += h
		rp := obj.Residuals(xp)
		for k := range r0 {
			J[k][i] = (rp[k] - r0[k]) / h
		}
	}
	return J
}

// jacobianCentral 是中心差分版本的雅可比，供高精度场景调用。
func jacobianCentral(obj *Objective, compiled *topology.Compiled, x []float64, h float64) [][]float64 {
	r0 := obj.Residuals(x)
	_ = r0
	J := make([][]float64, 0)
	// 中心差分需要对每个参数做两次求值，代价更高；
	// 默认路径使用前向差分，本函数保留以供数值实验。
	nActive := obj.ActiveCount()
	for k := 0; k < 2*nActive; k++ {
		J = append(J, make([]float64, len(x)))
	}
	for i := range x {
		if compiled.Fixed[i] {
			continue
		}
		xp := clone(x)
		xp[i] += h
		xm := clone(x)
		xm[i] -= h
		rp := obj.Residuals(xp)
		rm := obj.Residuals(xm)
		for k := 0; k < len(rp); k++ {
			J[k][i] = (rp[k] - rm[k]) / (2 * h)
		}
	}
	return J
}
