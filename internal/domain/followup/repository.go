package followup

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Repository 复诊提醒仓储接口
type Repository interface {
	// Create 创建复诊提醒
	Create(ctx context.Context, followUp *FollowUp) error

	// GetByID 根据ID获取复诊提醒
	GetByID(ctx context.Context, id uuid.UUID) (*FollowUp, error)

	// Update 更新复诊提醒
	Update(ctx context.Context, followUp *FollowUp) error

	// Delete 删除复诊提醒
	Delete(ctx context.Context, id uuid.UUID) error

	// List 获取复诊提醒列表
	List(ctx context.Context, filter *ListFilter) ([]*FollowUp, int64, error)

	// GetByPatientID 获取患者的复诊提醒列表
	GetByPatientID(ctx context.Context, patientID uuid.UUID) ([]*FollowUp, error)

	// GetByDoctorID 获取医生负责的复诊提醒列表
	GetByDoctorID(ctx context.Context, doctorID uuid.UUID, status *Status) ([]*FollowUp, error)

	// GetByRecordID 根据病历ID获取复诊提醒
	GetByRecordID(ctx context.Context, recordID uuid.UUID) (*FollowUp, error)

	// GetPendingReminders 获取待发送的提醒列表
	GetPendingReminders(ctx context.Context, before time.Time, limit int) ([]*FollowUp, error)

	// GetOverdueFollowUps 获取已过期的复诊提醒
	GetOverdueFollowUps(ctx context.Context) ([]*FollowUp, error)

	// GetUpcomingFollowUps 获取即将到期的复诊提醒
	GetUpcomingFollowUps(ctx context.Context, daysAhead int) ([]*FollowUp, error)

	// CountByStatus 按状态统计数量
	CountByStatus(ctx context.Context, doctorID uuid.UUID) (map[Status]int64, error)
}

// ListFilter 列表查询过滤条件
type ListFilter struct {
	PatientID      *uuid.UUID
	DoctorID       *uuid.UUID
	Status         *Status
	Priority       *Priority
	FollowUpFrom   *time.Time
	FollowUpTo     *time.Time
	IncludeExpired bool
	Page           int
	Limit          int
}
