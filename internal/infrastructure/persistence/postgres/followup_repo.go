package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"handoff-med-sys/internal/domain/followup"
)

// followUpModel 复诊提醒数据库模型
type followUpModel struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey"`
	PatientID        uuid.UUID  `gorm:"type:uuid;not null;index"`
	DoctorID         uuid.UUID  `gorm:"type:uuid;not null;index"`
	RecordID         uuid.UUID  `gorm:"type:uuid;not null;index"`
	Status           string     `gorm:"type:varchar(50);not null;index"`
	Priority         string     `gorm:"type:varchar(20);not null"`
	FollowUpDate     time.Time  `gorm:"type:date;not null;index"`
	ReminderDate     time.Time  `gorm:"type:date;not null;index"`
	ReminderType     string     `gorm:"type:varchar(20);not null"`
	Reason           string     `gorm:"type:text"`
	Instructions     string     `gorm:"type:text"`
	Notes            string     `gorm:"type:text"`
	AppointmentID    *uuid.UUID `gorm:"type:uuid"`
	ReminderSentAt   *time.Time
	ReminderCount    int  `gorm:"default:0"`
	PatientConfirmed bool `gorm:"default:false"`
	ConfirmedAt      *time.Time
	CompletedAt      *time.Time
	CancelledAt      *time.Time
	CancelReason     string    `gorm:"type:text"`
	CreatedBy        uuid.UUID `gorm:"type:uuid;not null"`
	CreatedAt        time.Time `gorm:"autoCreateTime"`
	UpdatedAt        time.Time `gorm:"autoUpdateTime"`
}

func (followUpModel) TableName() string {
	return "follow_ups"
}

func (m *followUpModel) toEntity() *followup.FollowUp {
	return &followup.FollowUp{
		ID:               m.ID,
		PatientID:        m.PatientID,
		DoctorID:         m.DoctorID,
		RecordID:         m.RecordID,
		Status:           followup.Status(m.Status),
		Priority:         followup.Priority(m.Priority),
		FollowUpDate:     m.FollowUpDate,
		ReminderDate:     m.ReminderDate,
		ReminderType:     followup.ReminderType(m.ReminderType),
		Reason:           m.Reason,
		Instructions:     m.Instructions,
		Notes:            m.Notes,
		AppointmentID:    m.AppointmentID,
		ReminderSentAt:   m.ReminderSentAt,
		ReminderCount:    m.ReminderCount,
		PatientConfirmed: m.PatientConfirmed,
		ConfirmedAt:      m.ConfirmedAt,
		CompletedAt:      m.CompletedAt,
		CancelledAt:      m.CancelledAt,
		CancelReason:     m.CancelReason,
		CreatedBy:        m.CreatedBy,
		CreatedAt:        m.CreatedAt,
		UpdatedAt:        m.UpdatedAt,
	}
}

func toFollowUpModel(f *followup.FollowUp) *followUpModel {
	return &followUpModel{
		ID:               f.ID,
		PatientID:        f.PatientID,
		DoctorID:         f.DoctorID,
		RecordID:         f.RecordID,
		Status:           string(f.Status),
		Priority:         string(f.Priority),
		FollowUpDate:     f.FollowUpDate,
		ReminderDate:     f.ReminderDate,
		ReminderType:     string(f.ReminderType),
		Reason:           f.Reason,
		Instructions:     f.Instructions,
		Notes:            f.Notes,
		AppointmentID:    f.AppointmentID,
		ReminderSentAt:   f.ReminderSentAt,
		ReminderCount:    f.ReminderCount,
		PatientConfirmed: f.PatientConfirmed,
		ConfirmedAt:      f.ConfirmedAt,
		CompletedAt:      f.CompletedAt,
		CancelledAt:      f.CancelledAt,
		CancelReason:     f.CancelReason,
		CreatedBy:        f.CreatedBy,
		CreatedAt:        f.CreatedAt,
		UpdatedAt:        f.UpdatedAt,
	}
}

// FollowUpRepository 复诊提醒仓储实现
type FollowUpRepository struct {
	db *gorm.DB
}

// NewFollowUpRepository 创建复诊提醒仓储
func NewFollowUpRepository(db *DB) *FollowUpRepository {
	return &FollowUpRepository{db: db.DB}
}

// Create 创建复诊提醒
func (r *FollowUpRepository) Create(ctx context.Context, fu *followup.FollowUp) error {
	model := toFollowUpModel(fu)
	return r.db.WithContext(ctx).Create(model).Error
}

// GetByID 根据ID获取复诊提醒
func (r *FollowUpRepository) GetByID(ctx context.Context, id uuid.UUID) (*followup.FollowUp, error) {
	var model followUpModel
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&model).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, followup.ErrFollowUpNotFound
		}
		return nil, err
	}
	return model.toEntity(), nil
}

// Update 更新复诊提醒
func (r *FollowUpRepository) Update(ctx context.Context, fu *followup.FollowUp) error {
	model := toFollowUpModel(fu)
	result := r.db.WithContext(ctx).Save(model)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return followup.ErrFollowUpNotFound
	}
	return nil
}

// Delete 删除复诊提醒
func (r *FollowUpRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&followUpModel{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return followup.ErrFollowUpNotFound
	}
	return nil
}

// List 获取复诊提醒列表
func (r *FollowUpRepository) List(ctx context.Context, filter *followup.ListFilter) ([]*followup.FollowUp, int64, error) {
	var models []followUpModel
	var total int64

	query := r.db.WithContext(ctx).Model(&followUpModel{})

	// 应用过滤条件
	if filter.PatientID != nil {
		query = query.Where("patient_id = ?", *filter.PatientID)
	}
	if filter.DoctorID != nil {
		query = query.Where("doctor_id = ?", *filter.DoctorID)
	}
	if filter.Status != nil {
		query = query.Where("status = ?", string(*filter.Status))
	}
	if filter.Priority != nil {
		query = query.Where("priority = ?", string(*filter.Priority))
	}
	if filter.FollowUpFrom != nil {
		query = query.Where("follow_up_date >= ?", *filter.FollowUpFrom)
	}
	if filter.FollowUpTo != nil {
		query = query.Where("follow_up_date <= ?", *filter.FollowUpTo)
	}
	if !filter.IncludeExpired {
		query = query.Where("status != ?", string(followup.StatusExpired))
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

	// 排序：按优先级和复诊日期
	query = query.Order("CASE priority WHEN 'urgent' THEN 1 WHEN 'high' THEN 2 WHEN 'normal' THEN 3 ELSE 4 END, follow_up_date ASC")

	if err := query.Find(&models).Error; err != nil {
		return nil, 0, err
	}

	followUps := make([]*followup.FollowUp, len(models))
	for i, m := range models {
		followUps[i] = m.toEntity()
	}

	return followUps, total, nil
}

// GetByPatientID 获取患者的复诊提醒列表
func (r *FollowUpRepository) GetByPatientID(ctx context.Context, patientID uuid.UUID) ([]*followup.FollowUp, error) {
	var models []followUpModel
	err := r.db.WithContext(ctx).
		Where("patient_id = ?", patientID).
		Order("follow_up_date ASC").
		Find(&models).Error
	if err != nil {
		return nil, err
	}

	followUps := make([]*followup.FollowUp, len(models))
	for i, m := range models {
		followUps[i] = m.toEntity()
	}
	return followUps, nil
}

// GetByDoctorID 获取医生负责的复诊提醒列表
func (r *FollowUpRepository) GetByDoctorID(ctx context.Context, doctorID uuid.UUID, status *followup.Status) ([]*followup.FollowUp, error) {
	var models []followUpModel
	query := r.db.WithContext(ctx).Where("doctor_id = ?", doctorID)
	if status != nil {
		query = query.Where("status = ?", string(*status))
	}
	query = query.Order("follow_up_date ASC")

	if err := query.Find(&models).Error; err != nil {
		return nil, err
	}

	followUps := make([]*followup.FollowUp, len(models))
	for i, m := range models {
		followUps[i] = m.toEntity()
	}
	return followUps, nil
}

// GetByRecordID 根据病历ID获取复诊提醒
func (r *FollowUpRepository) GetByRecordID(ctx context.Context, recordID uuid.UUID) (*followup.FollowUp, error) {
	var model followUpModel
	if err := r.db.WithContext(ctx).Where("record_id = ?", recordID).First(&model).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, followup.ErrFollowUpNotFound
		}
		return nil, err
	}
	return model.toEntity(), nil
}

// GetPendingReminders 获取待发送的提醒列表
func (r *FollowUpRepository) GetPendingReminders(ctx context.Context, before time.Time, limit int) ([]*followup.FollowUp, error) {
	var models []followUpModel
	err := r.db.WithContext(ctx).
		Where("status = ? AND reminder_date <= ?", string(followup.StatusPending), before).
		Order("reminder_date ASC").
		Limit(limit).
		Find(&models).Error
	if err != nil {
		return nil, err
	}

	followUps := make([]*followup.FollowUp, len(models))
	for i, m := range models {
		followUps[i] = m.toEntity()
	}
	return followUps, nil
}

// GetOverdueFollowUps 获取已过期的复诊提醒
func (r *FollowUpRepository) GetOverdueFollowUps(ctx context.Context) ([]*followup.FollowUp, error) {
	var models []followUpModel
	today := time.Now().Truncate(24 * time.Hour)
	err := r.db.WithContext(ctx).
		Where("follow_up_date < ? AND status IN ?", today,
			[]string{string(followup.StatusPending), string(followup.StatusSent)}).
		Find(&models).Error
	if err != nil {
		return nil, err
	}

	followUps := make([]*followup.FollowUp, len(models))
	for i, m := range models {
		followUps[i] = m.toEntity()
	}
	return followUps, nil
}

// GetUpcomingFollowUps 获取即将到期的复诊提醒
func (r *FollowUpRepository) GetUpcomingFollowUps(ctx context.Context, daysAhead int) ([]*followup.FollowUp, error) {
	var models []followUpModel
	today := time.Now().Truncate(24 * time.Hour)
	futureDate := today.AddDate(0, 0, daysAhead)

	err := r.db.WithContext(ctx).
		Where("follow_up_date >= ? AND follow_up_date <= ? AND status IN ?",
			today, futureDate, []string{string(followup.StatusPending), string(followup.StatusSent)}).
		Order("follow_up_date ASC").
		Find(&models).Error
	if err != nil {
		return nil, err
	}

	followUps := make([]*followup.FollowUp, len(models))
	for i, m := range models {
		followUps[i] = m.toEntity()
	}
	return followUps, nil
}

// CountByStatus 按状态统计数量
func (r *FollowUpRepository) CountByStatus(ctx context.Context, doctorID uuid.UUID) (map[followup.Status]int64, error) {
	var results []struct {
		Status string
		Count  int64
	}

	err := r.db.WithContext(ctx).Model(&followUpModel{}).
		Select("status, count(*) as count").
		Where("doctor_id = ?", doctorID).
		Group("status").
		Find(&results).Error
	if err != nil {
		return nil, err
	}

	counts := make(map[followup.Status]int64)
	for _, r := range results {
		counts[followup.Status(r.Status)] = r.Count
	}
	return counts, nil
}
