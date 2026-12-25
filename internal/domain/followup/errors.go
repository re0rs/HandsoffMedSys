package followup

import "errors"

var (
	// ErrFollowUpNotFound 复诊提醒不存在
	ErrFollowUpNotFound = errors.New("follow up not found")

	// ErrInvalidStatusTransition 无效的状态转换
	ErrInvalidStatusTransition = errors.New("invalid status transition")

	// ErrFollowUpAlreadyCancelled 复诊提醒已取消
	ErrFollowUpAlreadyCancelled = errors.New("follow up is already cancelled")

	// ErrFollowUpAlreadyCompleted 复诊提醒已完成
	ErrFollowUpAlreadyCompleted = errors.New("follow up is already completed")

	// ErrInvalidFollowUpDate 无效的复诊日期
	ErrInvalidFollowUpDate = errors.New("invalid follow up date")

	// ErrDuplicateFollowUp 重复的复诊提醒
	ErrDuplicateFollowUp = errors.New("duplicate follow up exists for this record")
)
