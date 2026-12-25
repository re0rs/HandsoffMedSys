package followup

import (
	"time"

	"github.com/google/uuid"
)

// Status 复诊提醒状态
type Status string

const (
	StatusPending   Status = "pending"   // 待提醒
	StatusSent      Status = "sent"      // 已发送
	StatusScheduled Status = "scheduled" // 已预约
	StatusCompleted Status = "completed" // 已完成
	StatusCancelled Status = "cancelled" // 已取消
	StatusExpired   Status = "expired"   // 已过期
)

// Priority 优先级
type Priority string

const (
	PriorityLow    Priority = "low"    // 低
	PriorityNormal Priority = "normal" // 普通
	PriorityHigh   Priority = "high"   // 高
	PriorityUrgent Priority = "urgent" // 紧急
)

// ReminderType 提醒类型
type ReminderType string

const (
	ReminderTypeSMS    ReminderType = "sms"     // 短信
	ReminderTypeCall   ReminderType = "call"    // 电话
	ReminderTypeApp    ReminderType = "app"     // APP推送
	ReminderTypeWechat ReminderType = "wechat"  // 微信
)

// FollowUp 复诊提醒实体
type FollowUp struct {
	ID               uuid.UUID    `json:"id"`
	PatientID        uuid.UUID    `json:"patient_id"`         // 患者ID
	DoctorID         uuid.UUID    `json:"doctor_id"`          // 医生ID
	RecordID         uuid.UUID    `json:"record_id"`          // 关联病历ID
	Status           Status       `json:"status"`             // 状态
	Priority         Priority     `json:"priority"`           // 优先级
	FollowUpDate     time.Time    `json:"follow_up_date"`     // 复诊日期
	ReminderDate     time.Time    `json:"reminder_date"`      // 提醒日期
	ReminderType     ReminderType `json:"reminder_type"`      // 提醒方式
	Reason           string       `json:"reason"`             // 复诊原因
	Instructions     string       `json:"instructions"`       // 注意事项
	Notes            string       `json:"notes"`              // 备注
	AppointmentID    *uuid.UUID   `json:"appointment_id"`     // 关联预约ID
	ReminderSentAt   *time.Time   `json:"reminder_sent_at"`   // 提醒发送时间
	ReminderCount    int          `json:"reminder_count"`     // 提醒次数
	PatientConfirmed bool         `json:"patient_confirmed"`  // 患者已确认
	ConfirmedAt      *time.Time   `json:"confirmed_at"`       // 确认时间
	CompletedAt      *time.Time   `json:"completed_at"`       // 完成时间
	CancelledAt      *time.Time   `json:"cancelled_at"`       // 取消时间
	CancelReason     string       `json:"cancel_reason"`      // 取消原因
	CreatedBy        uuid.UUID    `json:"created_by"`         // 创建人
	CreatedAt        time.Time    `json:"created_at"`
	UpdatedAt        time.Time    `json:"updated_at"`

	// 关联数据（非持久化）
	PatientName  string `json:"patient_name,omitempty"`
	PatientPhone string `json:"patient_phone,omitempty"`
	DoctorName   string `json:"doctor_name,omitempty"`
}

// NewFollowUp 创建新复诊提醒
func NewFollowUp(patientID, doctorID, recordID, createdBy uuid.UUID, followUpDate time.Time, reason string) *FollowUp {
	now := time.Now()
	// 默认提前3天提醒
	reminderDate := followUpDate.AddDate(0, 0, -3)
	if reminderDate.Before(now) {
		reminderDate = now.Add(24 * time.Hour) // 如果提醒日期已过，设为明天
	}

	return &FollowUp{
		ID:           uuid.New(),
		PatientID:    patientID,
		DoctorID:     doctorID,
		RecordID:     recordID,
		Status:       StatusPending,
		Priority:     PriorityNormal,
		FollowUpDate: followUpDate,
		ReminderDate: reminderDate,
		ReminderType: ReminderTypeSMS,
		Reason:       reason,
		CreatedBy:    createdBy,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

// SetReminderDate 设置提醒日期
func (f *FollowUp) SetReminderDate(date time.Time) {
	f.ReminderDate = date
	f.UpdatedAt = time.Now()
}

// SetPriority 设置优先级
func (f *FollowUp) SetPriority(priority Priority) {
	f.Priority = priority
	f.UpdatedAt = time.Now()
}

// SetReminderType 设置提醒方式
func (f *FollowUp) SetReminderType(reminderType ReminderType) {
	f.ReminderType = reminderType
	f.UpdatedAt = time.Now()
}

// MarkSent 标记已发送提醒
func (f *FollowUp) MarkSent() error {
	if f.Status != StatusPending {
		return ErrInvalidStatusTransition
	}
	now := time.Now()
	f.Status = StatusSent
	f.ReminderSentAt = &now
	f.ReminderCount++
	f.UpdatedAt = now
	return nil
}

// MarkScheduled 标记已预约
func (f *FollowUp) MarkScheduled(appointmentID uuid.UUID) error {
	if f.Status != StatusPending && f.Status != StatusSent {
		return ErrInvalidStatusTransition
	}
	f.Status = StatusScheduled
	f.AppointmentID = &appointmentID
	f.UpdatedAt = time.Now()
	return nil
}

// PatientConfirm 患者确认
func (f *FollowUp) PatientConfirm() {
	now := time.Now()
	f.PatientConfirmed = true
	f.ConfirmedAt = &now
	f.UpdatedAt = now
}

// Complete 完成复诊提醒
func (f *FollowUp) Complete() error {
	if f.Status != StatusScheduled && f.Status != StatusSent {
		return ErrInvalidStatusTransition
	}
	now := time.Now()
	f.Status = StatusCompleted
	f.CompletedAt = &now
	f.UpdatedAt = now
	return nil
}

// Cancel 取消复诊提醒
func (f *FollowUp) Cancel(reason string) error {
	if f.Status == StatusCompleted || f.Status == StatusCancelled {
		return ErrInvalidStatusTransition
	}
	now := time.Now()
	f.Status = StatusCancelled
	f.CancelledAt = &now
	f.CancelReason = reason
	f.UpdatedAt = now
	return nil
}

// MarkExpired 标记过期
func (f *FollowUp) MarkExpired() error {
	if f.Status == StatusCompleted || f.Status == StatusCancelled || f.Status == StatusScheduled {
		return ErrInvalidStatusTransition
	}
	f.Status = StatusExpired
	f.UpdatedAt = time.Now()
	return nil
}

// NeedsReminder 是否需要发送提醒
func (f *FollowUp) NeedsReminder() bool {
	if f.Status != StatusPending {
		return false
	}
	now := time.Now()
	return f.ReminderDate.Before(now) || f.ReminderDate.Equal(now)
}

// IsOverdue 是否已过期
func (f *FollowUp) IsOverdue() bool {
	return f.FollowUpDate.Before(time.Now()) && f.Status != StatusCompleted && f.Status != StatusScheduled
}

// DaysUntilFollowUp 距离复诊还有多少天
func (f *FollowUp) DaysUntilFollowUp() int {
	duration := time.Until(f.FollowUpDate)
	return int(duration.Hours() / 24)
}
