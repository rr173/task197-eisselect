// Package conclusion 管理模型选择结论的状态机与发布不可变语义。
//
// 状态机：comparing(待比较) → candidate(候选) → published(已发布) → superseded(已替代)
// 已发布结论不可修改；新的发布动作必须显式替代旧结论并记录历史引用。
package conclusion

import (
	"task197-eisselect/internal/model"
)

// Transitions 校验结论状态迁移。合法迁移：
//
//	comparing → candidate
//	candidate → published
//	published → superseded
//	comparing → superseded（放弃比较组）
//
// 其余迁移返回 ErrStateForbidden。
func Transitions(from, to model.ConclusionStatus) error {
	ok := false
	switch from {
	case model.StatusComparing:
		ok = to == model.StatusCandidate || to == model.StatusSuperseded
	case model.StatusCandidate:
		ok = to == model.StatusPublished
	case model.StatusPublished:
		ok = to == model.StatusSuperseded
	}
	if !ok {
		return model.Errorf(model.ErrStateForbidden,
			"结论状态不允许从 %s 迁移到 %s", from, to)
	}
	return nil
}

// ValidatePublish 校验发布动作（纯函数，无共享状态，可在并发调用下安全使用）：
//   - 状态必须为 candidate（或 comparing 需要先提升）；
//   - 若存在已发布结论，必须显式提供被替代的结论 ID；
//   - 被替代结论必须是已发布状态。
//
// 校验只是必要条件；是否真正能发布（同一数据集并发发布只允许一个胜出者）
// 由服务层按数据集加锁 + 存储层的原子迁移共同保证，见
// service.PublishConclusion 与 store.SetConclusionPublished。
func ValidatePublish(current model.ConclusionStatus, supersedesID int64,
	existing *model.Conclusion) error {
	switch current {
	case model.StatusCandidate, model.StatusComparing:
		// 允许发布，但需要处理替代关系。
	default:
		return model.Errorf(model.ErrAlreadyPublished,
			"状态 %s 不允许发布（已发布结论不可覆盖）", current)
	}
	if existing != nil {
		if existing.Status != model.StatusPublished {
			return model.Errorf(model.ErrStateForbidden,
				"被替代结论 %d 状态 %s 不是已发布", existing.ID, existing.Status)
		}
		if supersedesID != existing.ID {
			return model.Errorf(model.ErrConflict,
				"被替代结论 ID 不匹配：期望 %d 实际 %d", existing.ID, supersedesID)
		}
	}
	return nil
}

// NextVersion 返回替代旧结论后的新版本号（旧版本 + 1）。
func NextVersion(oldVersion int) int {
	return oldVersion + 1
}
