package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"handoff-med-sys/internal/domain/entity"
	"handoff-med-sys/internal/domain/repository"
	"handoff-med-sys/pkg/errors"
)

// recordRepository 病历仓储实现
type recordRepository struct {
	db *DB
}

// NewMedicalRecordRepository 创建病历仓储
func NewMedicalRecordRepository(db *DB) repository.MedicalRecordRepository {
	return &recordRepository{db: db}
}

func (r *recordRepository) Create(ctx context.Context, record *entity.MedicalRecord) error {
	if err := r.db.WithContext(ctx).Create(record).Error; err != nil {
		return errors.Wrap(err, "DATABASE_ERROR", "创建病历失败")
	}
	return nil
}

func (r *recordRepository) Update(ctx context.Context, record *entity.MedicalRecord) error {
	if err := r.db.WithContext(ctx).Save(record).Error; err != nil {
		return errors.Wrap(err, "DATABASE_ERROR", "更新病历失败")
	}
	return nil
}

func (r *recordRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&entity.MedicalRecord{}, id)
	if result.Error != nil {
		return errors.Wrap(result.Error, "DATABASE_ERROR", "删除病历失败")
	}
	if result.RowsAffected == 0 {
		return errors.ErrRecordNotFound
	}
	return nil
}

func (r *recordRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.MedicalRecord, error) {
	var record entity.MedicalRecord
	err := r.db.WithContext(ctx).First(&record, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrRecordNotFound
		}
		return nil, errors.Wrap(err, "DATABASE_ERROR", "查询病历失败")
	}
	return &record, nil
}

func (r *recordRepository) FindByIDWithDetails(ctx context.Context, id uuid.UUID) (*entity.MedicalRecord, error) {
	var record entity.MedicalRecord
	err := r.db.WithContext(ctx).
		Preload("Patient").
		Preload("Doctor").
		Preload("Department").
		Preload("Reviewer").
		Preload("Diagnoses", "deleted_at IS NULL").
		Preload("Prescriptions", "deleted_at IS NULL").
		Preload("Prescriptions.Items", "deleted_at IS NULL").
		Preload("Examinations", "deleted_at IS NULL").
		First(&record, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrRecordNotFound
		}
		return nil, errors.Wrap(err, "DATABASE_ERROR", "查询病历详情失败")
	}
	return &record, nil
}

func (r *recordRepository) FindByRecordNo(ctx context.Context, recordNo string) (*entity.MedicalRecord, error) {
	var record entity.MedicalRecord
	err := r.db.WithContext(ctx).
		Where("record_no = ?", recordNo).
		First(&record).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrRecordNotFound
		}
		return nil, errors.Wrap(err, "DATABASE_ERROR", "查询病历失败")
	}
	return &record, nil
}

func (r *recordRepository) FindByPatientID(ctx context.Context, patientID uuid.UUID, limit int) ([]entity.MedicalRecord, error) {
	var records []entity.MedicalRecord
	
	if limit <= 0 {
		limit = 50
	}

	err := r.db.WithContext(ctx).
		Where("patient_id = ?", patientID).
		Preload("Doctor").
		Preload("Department").
		Order("visit_time DESC").
		Limit(limit).
		Find(&records).Error
	if err != nil {
		return nil, errors.Wrap(err, "DATABASE_ERROR", "查询患者病历失败")
	}
	return records, nil
}

func (r *recordRepository) List(ctx context.Context, filter *repository.RecordFilter) ([]entity.MedicalRecord, int64, error) {
	var records []entity.MedicalRecord
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.MedicalRecord{})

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
	if filter.VisitType != nil {
		query = query.Where("visit_type = ?", *filter.VisitType)
	}
	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}
	if filter.Keyword != "" {
		keyword := "%" + filter.Keyword + "%"
		query = query.Where("record_no LIKE ? OR chief_complaint LIKE ? OR primary_diagnosis LIKE ?", keyword, keyword, keyword)
	}
	if filter.StartDate != nil {
		query = query.Where("visit_time >= ?", *filter.StartDate)
	}
	if filter.EndDate != nil {
		query = query.Where("visit_time <= ?", *filter.EndDate)
	}

	// 统计总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, errors.Wrap(err, "DATABASE_ERROR", "统计病历数量失败")
	}

	// 分页查询
	err := query.
		Preload("Patient").
		Preload("Doctor").
		Preload("Department").
		Order("visit_time DESC").
		Offset(filter.Offset()).
		Limit(filter.Limit).
		Find(&records).Error
	if err != nil {
		return nil, 0, errors.Wrap(err, "DATABASE_ERROR", "查询病历列表失败")
	}

	return records, total, nil
}

func (r *recordRepository) GenerateRecordNo(ctx context.Context) (string, error) {
	// 格式: MR + 年月日 + 4位序号，如 MR202401010001
	today := time.Now().Format("20060102")
	prefix := "MR" + today

	var count int64
	err := r.db.WithContext(ctx).
		Model(&entity.MedicalRecord{}).
		Where("record_no LIKE ?", prefix+"%").
		Count(&count).Error
	if err != nil {
		return "", errors.Wrap(err, "DATABASE_ERROR", "生成病历号失败")
	}

	return fmt.Sprintf("%s%04d", prefix, count+1), nil
}

func (r *recordRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status entity.RecordStatus) error {
	result := r.db.WithContext(ctx).
		Model(&entity.MedicalRecord{}).
		Where("id = ?", id).
		Update("status", status)
	if result.Error != nil {
		return errors.Wrap(result.Error, "DATABASE_ERROR", "更新病历状态失败")
	}
	if result.RowsAffected == 0 {
		return errors.ErrRecordNotFound
	}
	return nil
}

func (r *recordRepository) UpdateAIDraft(ctx context.Context, id uuid.UUID, draft string, confidence float64, suggestions []string) error {
	err := r.db.WithContext(ctx).
		Model(&entity.MedicalRecord{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"ai_generated_draft": draft,
			"ai_confidence":      confidence,
			"ai_suggestions":     suggestions,
		}).Error
	if err != nil {
		return errors.Wrap(err, "DATABASE_ERROR", "更新 AI 初稿失败")
	}
	return nil
}

func (r *recordRepository) UpdateQualityCheck(ctx context.Context, id uuid.UUID, score int, issues []entity.QualityIssue) error {
	now := time.Now()
	err := r.db.WithContext(ctx).
		Model(&entity.MedicalRecord{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"quality_score":      score,
			"quality_checked_at": now,
			"quality_issues":     issues,
		}).Error
	if err != nil {
		return errors.Wrap(err, "DATABASE_ERROR", "更新质控结果失败")
	}
	return nil
}
