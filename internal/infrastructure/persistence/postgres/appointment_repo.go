package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"handoff-med-sys/internal/domain/appointment"
)

// appointmentModel 预约数据库模型
type appointmentModel struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey"`
	PatientID       uuid.UUID  `gorm:"type:uuid;not null;index"`
	DoctorID        uuid.UUID  `gorm:"type:uuid;not null;index"`
	DepartmentID    uuid.UUID  `gorm:"type:uuid;not null;index"`
	Type            string     `gorm:"type:varchar(50);not null"`
	Status          string     `gorm:"type:varchar(50);not null;index"`
	AppointmentDate time.Time  `gorm:"type:date;not null;index"`
	TimeSlot        string     `gorm:"type:varchar(20);not null"`
	Reason          string     `gorm:"type:text"`
	Notes           string     `gorm:"type:text"`
	SourceRecordID  *uuid.UUID `gorm:"type:uuid"`
	QueueNumber     int        `gorm:"default:0"`
	CheckedInAt     *time.Time
	CompletedAt     *time.Time
	CancelledAt     *time.Time
	CancelReason    string    `gorm:"type:text"`
	CreatedAt       time.Time `gorm:"autoCreateTime"`
	UpdatedAt       time.Time `gorm:"autoUpdateTime"`
}

func (appointmentModel) TableName() string {
	return "appointments"
}

func (m *appointmentModel) toEntity() *appointment.Appointment {
	return &appointment.Appointment{
		ID:              m.ID,
		PatientID:       m.PatientID,
		DoctorID:        m.DoctorID,
		DepartmentID:    m.DepartmentID,
		Type:            appointment.Type(m.Type),
		Status:          appointment.Status(m.Status),
		AppointmentDate: m.AppointmentDate,
		TimeSlot:        m.TimeSlot,
		Reason:          m.Reason,
		Notes:           m.Notes,
		SourceRecordID:  m.SourceRecordID,
		QueueNumber:     m.QueueNumber,
		CheckedInAt:     m.CheckedInAt,
		CompletedAt:     m.CompletedAt,
		CancelledAt:     m.CancelledAt,
		CancelReason:    m.CancelReason,
		CreatedAt:       m.CreatedAt,
		UpdatedAt:       m.UpdatedAt,
	}
}

func toAppointmentModel(a *appointment.Appointment) *appointmentModel {
	return &appointmentModel{
		ID:              a.ID,
		PatientID:       a.PatientID,
		DoctorID:        a.DoctorID,
		DepartmentID:    a.DepartmentID,
		Type:            string(a.Type),
		Status:          string(a.Status),
		AppointmentDate: a.AppointmentDate,
		TimeSlot:        a.TimeSlot,
		Reason:          a.Reason,
		Notes:           a.Notes,
		SourceRecordID:  a.SourceRecordID,
		QueueNumber:     a.QueueNumber,
		CheckedInAt:     a.CheckedInAt,
		CompletedAt:     a.CompletedAt,
		CancelledAt:     a.CancelledAt,
		CancelReason:    a.CancelReason,
		CreatedAt:       a.CreatedAt,
		UpdatedAt:       a.UpdatedAt,
	}
}

// AppointmentRepository 预约仓储实现
type AppointmentRepository struct {
	db *gorm.DB
}

// NewAppointmentRepository 创建预约仓储
func NewAppointmentRepository(db *DB) *AppointmentRepository {
	return &AppointmentRepository{db: db.DB}
}

// Create 创建预约
func (r *AppointmentRepository) Create(ctx context.Context, appt *appointment.Appointment) error {
	model := toAppointmentModel(appt)
	return r.db.WithContext(ctx).Create(model).Error
}

// GetByID 根据ID获取预约
func (r *AppointmentRepository) GetByID(ctx context.Context, id uuid.UUID) (*appointment.Appointment, error) {
	var model appointmentModel
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&model).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, appointment.ErrAppointmentNotFound
		}
		return nil, err
	}
	return model.toEntity(), nil
}

// Update 更新预约
func (r *AppointmentRepository) Update(ctx context.Context, appt *appointment.Appointment) error {
	model := toAppointmentModel(appt)
	result := r.db.WithContext(ctx).Save(model)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return appointment.ErrAppointmentNotFound
	}
	return nil
}

// Delete 删除预约
func (r *AppointmentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&appointmentModel{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return appointment.ErrAppointmentNotFound
	}
	return nil
}

// List 获取预约列表
func (r *AppointmentRepository) List(ctx context.Context, filter *appointment.ListFilter) ([]*appointment.Appointment, int64, error) {
	var models []appointmentModel
	var total int64

	query := r.db.WithContext(ctx).Model(&appointmentModel{})

	// 应用过滤条件
	if filter.PatientID != nil {
		query = query.Where("patient_id = ?", *filter.PatientID)
	}
	if filter.DoctorID != nil {
		query = query.Where("doctor_id = ?", *filter.DoctorID)
	}
	if filter.DepartmentID != nil {
		query = query.Where("department_id = ?", *filter.DepartmentID)
	}
	if filter.Status != nil {
		query = query.Where("status = ?", string(*filter.Status))
	}
	if filter.Type != nil {
		query = query.Where("type = ?", string(*filter.Type))
	}
	if filter.DateFrom != nil {
		query = query.Where("appointment_date >= ?", *filter.DateFrom)
	}
	if filter.DateTo != nil {
		query = query.Where("appointment_date <= ?", *filter.DateTo)
	}

	// 计数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页
	if filter.Limit > 0 {
		offset := (filter.Page - 1) * filter.Limit
		if offset < 0 {
			offset = 0
		}
		query = query.Offset(offset).Limit(filter.Limit)
	}

	// 排序
	query = query.Order("appointment_date ASC, time_slot ASC")

	if err := query.Find(&models).Error; err != nil {
		return nil, 0, err
	}

	appointments := make([]*appointment.Appointment, len(models))
	for i, m := range models {
		appointments[i] = m.toEntity()
	}

	return appointments, total, nil
}

// GetByPatientID 获取患者的预约列表
func (r *AppointmentRepository) GetByPatientID(ctx context.Context, patientID uuid.UUID, status *appointment.Status) ([]*appointment.Appointment, error) {
	var models []appointmentModel
	query := r.db.WithContext(ctx).Where("patient_id = ?", patientID)
	if status != nil {
		query = query.Where("status = ?", string(*status))
	}
	query = query.Order("appointment_date DESC")

	if err := query.Find(&models).Error; err != nil {
		return nil, err
	}

	appointments := make([]*appointment.Appointment, len(models))
	for i, m := range models {
		appointments[i] = m.toEntity()
	}
	return appointments, nil
}

// GetByDoctorID 获取医生某天的预约列表
func (r *AppointmentRepository) GetByDoctorID(ctx context.Context, doctorID uuid.UUID, date time.Time) ([]*appointment.Appointment, error) {
	var models []appointmentModel
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	endOfDay := startOfDay.AddDate(0, 0, 1)

	err := r.db.WithContext(ctx).
		Where("doctor_id = ? AND appointment_date >= ? AND appointment_date < ?", doctorID, startOfDay, endOfDay).
		Order("time_slot ASC").
		Find(&models).Error
	if err != nil {
		return nil, err
	}

	appointments := make([]*appointment.Appointment, len(models))
	for i, m := range models {
		appointments[i] = m.toEntity()
	}
	return appointments, nil
}

// GetByDateRange 获取日期范围内的预约
func (r *AppointmentRepository) GetByDateRange(ctx context.Context, doctorID uuid.UUID, startDate, endDate time.Time) ([]*appointment.Appointment, error) {
	var models []appointmentModel
	err := r.db.WithContext(ctx).
		Where("doctor_id = ? AND appointment_date >= ? AND appointment_date <= ?", doctorID, startDate, endDate).
		Order("appointment_date ASC, time_slot ASC").
		Find(&models).Error
	if err != nil {
		return nil, err
	}

	appointments := make([]*appointment.Appointment, len(models))
	for i, m := range models {
		appointments[i] = m.toEntity()
	}
	return appointments, nil
}

// CountByTimeSlot 统计某个时间段的预约数量
func (r *AppointmentRepository) CountByTimeSlot(ctx context.Context, doctorID uuid.UUID, date time.Time, timeSlot string) (int, error) {
	var count int64
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	endOfDay := startOfDay.AddDate(0, 0, 1)

	err := r.db.WithContext(ctx).Model(&appointmentModel{}).
		Where("doctor_id = ? AND appointment_date >= ? AND appointment_date < ? AND time_slot = ? AND status NOT IN ?",
			doctorID, startOfDay, endOfDay, timeSlot, []string{string(appointment.StatusCancelled)}).
		Count(&count).Error
	return int(count), err
}

// GetNextQueueNumber 获取下一个排队号
func (r *AppointmentRepository) GetNextQueueNumber(ctx context.Context, doctorID uuid.UUID, date time.Time) (int, error) {
	var maxQueue int
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	endOfDay := startOfDay.AddDate(0, 0, 1)

	err := r.db.WithContext(ctx).Model(&appointmentModel{}).
		Where("doctor_id = ? AND appointment_date >= ? AND appointment_date < ?", doctorID, startOfDay, endOfDay).
		Select("COALESCE(MAX(queue_number), 0)").
		Scan(&maxQueue).Error
	if err != nil {
		return 0, err
	}
	return maxQueue + 1, nil
}

// ExistsDuplicate 检查是否存在重复预约
func (r *AppointmentRepository) ExistsDuplicate(ctx context.Context, patientID, doctorID uuid.UUID, date time.Time) (bool, error) {
	var count int64
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	endOfDay := startOfDay.AddDate(0, 0, 1)

	err := r.db.WithContext(ctx).Model(&appointmentModel{}).
		Where("patient_id = ? AND doctor_id = ? AND appointment_date >= ? AND appointment_date < ? AND status NOT IN ?",
			patientID, doctorID, startOfDay, endOfDay, []string{string(appointment.StatusCancelled)}).
		Count(&count).Error
	return count > 0, err
}
