package appointment

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Repository 预约仓储接口
type Repository interface {
	// Create 创建预约
	Create(ctx context.Context, appointment *Appointment) error

	// GetByID 根据ID获取预约
	GetByID(ctx context.Context, id uuid.UUID) (*Appointment, error)

	// Update 更新预约
	Update(ctx context.Context, appointment *Appointment) error

	// Delete 删除预约
	Delete(ctx context.Context, id uuid.UUID) error

	// List 获取预约列表
	List(ctx context.Context, filter *ListFilter) ([]*Appointment, int64, error)

	// GetByPatientID 获取患者的预约列表
	GetByPatientID(ctx context.Context, patientID uuid.UUID, status *Status) ([]*Appointment, error)

	// GetByDoctorID 获取医生的预约列表
	GetByDoctorID(ctx context.Context, doctorID uuid.UUID, date time.Time) ([]*Appointment, error)

	// GetByDateRange 获取日期范围内的预约
	GetByDateRange(ctx context.Context, doctorID uuid.UUID, startDate, endDate time.Time) ([]*Appointment, error)

	// CountByTimeSlot 统计某个时间段的预约数量
	CountByTimeSlot(ctx context.Context, doctorID uuid.UUID, date time.Time, timeSlot string) (int, error)

	// GetNextQueueNumber 获取下一个排队号
	GetNextQueueNumber(ctx context.Context, doctorID uuid.UUID, date time.Time) (int, error)

	// ExistsDuplicate 检查是否存在重复预约
	ExistsDuplicate(ctx context.Context, patientID, doctorID uuid.UUID, date time.Time) (bool, error)
}

// ListFilter 列表查询过滤条件
type ListFilter struct {
	PatientID    *uuid.UUID
	DoctorID     *uuid.UUID
	DepartmentID *uuid.UUID
	Status       *Status
	Type         *Type
	DateFrom     *time.Time
	DateTo       *time.Time
	Page         int
	Limit        int
}
