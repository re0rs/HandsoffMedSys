package appointment

import (
	"time"

	"github.com/google/uuid"
)

// Status 预约状态
type Status string

const (
	StatusPending   Status = "pending"   // 待确认
	StatusConfirmed Status = "confirmed" // 已确认
	StatusCheckedIn Status = "checked_in" // 已签到
	StatusCompleted Status = "completed" // 已完成
	StatusCancelled Status = "cancelled" // 已取消
	StatusNoShow    Status = "no_show"   // 爽约
)

// Type 预约类型
type Type string

const (
	TypeFirstVisit  Type = "first_visit"  // 初诊
	TypeFollowUp    Type = "follow_up"    // 复诊
	TypeRecheck     Type = "recheck"      // 复查
	TypeConsultation Type = "consultation" // 会诊
	TypeEmergency   Type = "emergency"    // 急诊
)

// Appointment 预约实体
type Appointment struct {
	ID              uuid.UUID  `json:"id"`
	PatientID       uuid.UUID  `json:"patient_id"`        // 患者ID
	DoctorID        uuid.UUID  `json:"doctor_id"`         // 医生ID
	DepartmentID    uuid.UUID  `json:"department_id"`     // 科室ID
	Type            Type       `json:"type"`              // 预约类型
	Status          Status     `json:"status"`            // 预约状态
	AppointmentDate time.Time  `json:"appointment_date"`  // 预约日期
	TimeSlot        string     `json:"time_slot"`         // 时间段，如 "09:00-09:30"
	Reason          string     `json:"reason"`            // 就诊原因
	Notes           string     `json:"notes"`             // 备注
	SourceRecordID  *uuid.UUID `json:"source_record_id"`  // 关联的病历ID（复诊时）
	QueueNumber     int        `json:"queue_number"`      // 排队号
	CheckedInAt     *time.Time `json:"checked_in_at"`     // 签到时间
	CompletedAt     *time.Time `json:"completed_at"`      // 完成时间
	CancelledAt     *time.Time `json:"cancelled_at"`      // 取消时间
	CancelReason    string     `json:"cancel_reason"`     // 取消原因
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	// 关联数据（非持久化）
	PatientName    string `json:"patient_name,omitempty"`
	DoctorName     string `json:"doctor_name,omitempty"`
	DepartmentName string `json:"department_name,omitempty"`
}

// NewAppointment 创建新预约
func NewAppointment(patientID, doctorID, departmentID uuid.UUID, appointmentType Type, appointmentDate time.Time, timeSlot, reason string) *Appointment {
	now := time.Now()
	return &Appointment{
		ID:              uuid.New(),
		PatientID:       patientID,
		DoctorID:        doctorID,
		DepartmentID:    departmentID,
		Type:            appointmentType,
		Status:          StatusPending,
		AppointmentDate: appointmentDate,
		TimeSlot:        timeSlot,
		Reason:          reason,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
}

// Confirm 确认预约
func (a *Appointment) Confirm(queueNumber int) error {
	if a.Status != StatusPending {
		return ErrInvalidStatusTransition
	}
	a.Status = StatusConfirmed
	a.QueueNumber = queueNumber
	a.UpdatedAt = time.Now()
	return nil
}

// CheckIn 签到
func (a *Appointment) CheckIn() error {
	if a.Status != StatusConfirmed {
		return ErrInvalidStatusTransition
	}
	now := time.Now()
	a.Status = StatusCheckedIn
	a.CheckedInAt = &now
	a.UpdatedAt = now
	return nil
}

// Complete 完成预约
func (a *Appointment) Complete() error {
	if a.Status != StatusCheckedIn {
		return ErrInvalidStatusTransition
	}
	now := time.Now()
	a.Status = StatusCompleted
	a.CompletedAt = &now
	a.UpdatedAt = now
	return nil
}

// Cancel 取消预约
func (a *Appointment) Cancel(reason string) error {
	if a.Status == StatusCompleted || a.Status == StatusCancelled {
		return ErrInvalidStatusTransition
	}
	now := time.Now()
	a.Status = StatusCancelled
	a.CancelledAt = &now
	a.CancelReason = reason
	a.UpdatedAt = now
	return nil
}

// MarkNoShow 标记爽约
func (a *Appointment) MarkNoShow() error {
	if a.Status != StatusConfirmed {
		return ErrInvalidStatusTransition
	}
	a.Status = StatusNoShow
	a.UpdatedAt = time.Now()
	return nil
}

// IsUpcoming 是否为即将到来的预约
func (a *Appointment) IsUpcoming() bool {
	return a.Status == StatusConfirmed && a.AppointmentDate.After(time.Now())
}

// TimeSlotInfo 时间段信息
type TimeSlotInfo struct {
	Slot      string `json:"slot"`       // 时间段
	Available bool   `json:"available"`  // 是否可用
	Remaining int    `json:"remaining"`  // 剩余名额
}

// DailySchedule 日程安排
type DailySchedule struct {
	Date      time.Time      `json:"date"`
	DoctorID  uuid.UUID      `json:"doctor_id"`
	TimeSlots []TimeSlotInfo `json:"time_slots"`
}
