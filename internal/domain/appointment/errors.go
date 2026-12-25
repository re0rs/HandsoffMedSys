package appointment

import "errors"

var (
	// ErrAppointmentNotFound 预约不存在
	ErrAppointmentNotFound = errors.New("appointment not found")

	// ErrInvalidStatusTransition 无效的状态转换
	ErrInvalidStatusTransition = errors.New("invalid status transition")

	// ErrTimeSlotUnavailable 时间段不可用
	ErrTimeSlotUnavailable = errors.New("time slot is not available")

	// ErrDuplicateAppointment 重复预约
	ErrDuplicateAppointment = errors.New("duplicate appointment exists")

	// ErrPastAppointmentDate 预约日期已过
	ErrPastAppointmentDate = errors.New("appointment date is in the past")

	// ErrAppointmentAlreadyCancelled 预约已取消
	ErrAppointmentAlreadyCancelled = errors.New("appointment is already cancelled")
)
