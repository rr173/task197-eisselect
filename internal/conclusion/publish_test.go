package conclusion

import (
	"testing"

	"task197-eisselect/internal/model"
)

func TestTransitions(t *testing.T) {
	cases := []struct {
		from, to model.ConclusionStatus
		ok       bool
	}{
		{model.StatusComparing, model.StatusCandidate, true},
		{model.StatusCandidate, model.StatusPublished, true},
		{model.StatusPublished, model.StatusSuperseded, true},
		{model.StatusComparing, model.StatusSuperseded, true},
		{model.StatusComparing, model.StatusPublished, false},
		{model.StatusCandidate, model.StatusComparing, false},
		{model.StatusSuperseded, model.StatusPublished, false},
		{model.StatusPublished, model.StatusCandidate, false},
	}
	for _, c := range cases {
		err := Transitions(c.from, c.to)
		if c.ok && err != nil {
			t.Fatalf("%s→%s 应合法: %v", c.from, c.to, err)
		}
		if !c.ok && err == nil {
			t.Fatalf("%s→%s 应非法", c.from, c.to)
		}
	}
}

func TestValidatePublish(t *testing.T) {
	// 无已发布结论：comparing/candidate 可直接发布。
	if err := ValidatePublish(model.StatusCandidate, 0, nil); err != nil {
		t.Fatalf("候选发布应合法: %v", err)
	}
	// 已发布结论存在：必须显式替代，否则拒绝。
	existing := &model.Conclusion{ID: 5, Status: model.StatusPublished}
	if err := ValidatePublish(model.StatusCandidate, 0, existing); err == nil {
		t.Fatal("存在已发布结论时省略 supersedesID 应被拒绝")
	}
	if err := ValidatePublish(model.StatusCandidate, 6, existing); err == nil {
		t.Fatal("supersedesID 不匹配应被拒绝")
	}
	if err := ValidatePublish(model.StatusCandidate, 5, existing); err != nil {
		t.Fatalf("匹配的替代应合法: %v", err)
	}
	// 已发布结论不可覆盖。
	if err := ValidatePublish(model.StatusPublished, 0, nil); err == nil {
		t.Fatal("已发布状态再发布应被拒绝")
	}
}

func TestValidatePublishCandidate(t *testing.T) {
	// 收敛 + 同数据集 + 拓扑匹配 → 通过。
	if err := ValidatePublishCandidate(
		1, 1, 7, 9, 7, model.FitConverged); err != nil {
		t.Fatalf("一致的胜出候选应合法: %v", err)
	}
	// 非 converged 拒绝。
	if err := ValidatePublishCandidate(
		1, 1, 7, 9, 7, model.FitRunning); err == nil {
		t.Fatal("非 converged 任务应被拒绝")
	}
	// 拟合任务属于别的数据集拒绝（跨数据集绑定）。
	if err := ValidatePublishCandidate(
		1, 2, 7, 9, 7, model.FitConverged); err == nil {
		t.Fatal("跨数据集绑定胜出任务应被拒绝")
	}
	// 绑定拓扑与拟合任务真实拓扑不一致拒绝（跨拓扑绑定）。
	if err := ValidatePublishCandidate(
		1, 1, 7, 9, 8, model.FitConverged); err == nil {
		t.Fatal("拓扑与拟合任务真实拓扑不一致应被拒绝")
	}
}
