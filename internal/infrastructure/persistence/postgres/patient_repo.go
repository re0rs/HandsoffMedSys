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

// patientRepository 患者仓储实现
type patientRepository struct {
	db *DB
}

// NewPatientRepository 创建患者仓储
func NewPatientRepository(db *DB) repository.PatientRepository {
	return &patientRepository{db: db}
}

func (r *patientRepository) Create(ctx context.Context, patient *entity.Patient) error {
	if err := r.db.WithContext(ctx).Create(patient).Error; err != nil {
		return errors.Wrap(err, "DATABASE_ERROR", "创建患者失败")
	}
	return nil
}

func (r *patientRepository) Update(ctx context.Context, patient *entity.Patient) error {
	if err := r.db.WithContext(ctx).Save(patient).Error; err != nil {
		return errors.Wrap(err, "DATABASE_ERROR", "更新患者失败")
	}
	return nil
}

func (r *patientRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&entity.Patient{}, id)
	if result.Error != nil {
		return errors.Wrap(result.Error, "DATABASE_ERROR", "删除患者失败")
	}
	if result.RowsAffected == 0 {
		return errors.ErrPatientNotFound
	}
	return nil
}

func (r *patientRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.Patient, error) {
	var patient entity.Patient
	err := r.db.WithContext(ctx).First(&patient, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrPatientNotFound
		}
		return nil, errors.Wrap(err, "DATABASE_ERROR", "查询患者失败")
	}
	return &patient, nil
}

func (r *patientRepository) FindByPatientNo(ctx context.Context, patientNo string) (*entity.Patient, error) {
	var patient entity.Patient
	err := r.db.WithContext(ctx).
		Where("patient_no = ?", patientNo).
		First(&patient).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrPatientNotFound
		}
		return nil, errors.Wrap(err, "DATABASE_ERROR", "查询患者失败")
	}
	return &patient, nil
}

func (r *patientRepository) FindByIDCard(ctx context.Context, idCardEncrypted string) (*entity.Patient, error) {
	var patient entity.Patient
	err := r.db.WithContext(ctx).
		Where("id_card = ?", idCardEncrypted).
		First(&patient).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrPatientNotFound
		}
		return nil, errors.Wrap(err, "DATABASE_ERROR", "查询患者失败")
	}
	return &patient, nil
}

func (r *patientRepository) FindByPhone(ctx context.Context, phone string) (*entity.Patient, error) {
	var patient entity.Patient
	err := r.db.WithContext(ctx).
		Where("phone = ?", phone).
		First(&patient).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrPatientNotFound
		}
		return nil, errors.Wrap(err, "DATABASE_ERROR", "查询患者失败")
	}
	return &patient, nil
}

func (r *patientRepository) List(ctx context.Context, filter *repository.PatientFilter) ([]entity.Patient, int64, error) {
	var patients []entity.Patient
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.Patient{})

	// 应用过滤条件
	if filter.Keyword != "" {
		keyword := "%" + filter.Keyword + "%"
		query = query.Where("name LIKE ? OR patient_no LIKE ? OR phone LIKE ?", keyword, keyword, keyword)
	}
	if filter.Gender != nil {
		query = query.Where("gender = ?", *filter.Gender)
	}
	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}
	if filter.BloodType != nil {
		query = query.Where("blood_type = ?", *filter.BloodType)
	}
	if filter.HasAllergy != nil {
		if *filter.HasAllergy {
			query = query.Where("jsonb_array_length(allergies) > 0")
		} else {
			query = query.Where("jsonb_array_length(allergies) = 0 OR allergies IS NULL")
		}
	}
	if filter.AgeMin != nil {
		maxBirthDate := time.Now().AddDate(-*filter.AgeMin, 0, 0)
		query = query.Where("birth_date <= ?", maxBirthDate)
	}
	if filter.AgeMax != nil {
		minBirthDate := time.Now().AddDate(-*filter.AgeMax-1, 0, 0)
		query = query.Where("birth_date > ?", minBirthDate)
	}

	// 统计总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, errors.Wrap(err, "DATABASE_ERROR", "统计患者数量失败")
	}

	// 分页查询
	err := query.
		Order("created_at DESC").
		Offset(filter.Offset()).
		Limit(filter.Limit).
		Find(&patients).Error
	if err != nil {
		return nil, 0, errors.Wrap(err, "DATABASE_ERROR", "查询患者列表失败")
	}

	return patients, total, nil
}

func (r *patientRepository) Search(ctx context.Context, keyword string, limit int) ([]entity.Patient, error) {
	var patients []entity.Patient
	
	if limit <= 0 {
		limit = 10
	}

	keyword = "%" + keyword + "%"
	err := r.db.WithContext(ctx).
		Where("name LIKE ? OR patient_no LIKE ? OR phone LIKE ?", keyword, keyword, keyword).
		Where("status = ?", entity.StatusActive).
		Order("name ASC").
		Limit(limit).
		Find(&patients).Error
	if err != nil {
		return nil, errors.Wrap(err, "DATABASE_ERROR", "搜索患者失败")
	}
	return patients, nil
}

func (r *patientRepository) ExistsByPatientNo(ctx context.Context, patientNo string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&entity.Patient{}).
		Where("patient_no = ?", patientNo).
		Count(&count).Error
	if err != nil {
		return false, errors.Wrap(err, "DATABASE_ERROR", "检查患者编号失败")
	}
	return count > 0, nil
}

func (r *patientRepository) ExistsByIDCard(ctx context.Context, idCardEncrypted string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&entity.Patient{}).
		Where("id_card = ?", idCardEncrypted).
		Count(&count).Error
	if err != nil {
		return false, errors.Wrap(err, "DATABASE_ERROR", "检查身份证号失败")
	}
	return count > 0, nil
}

func (r *patientRepository) GeneratePatientNo(ctx context.Context) (string, error) {
	// 格式: P + 年月日 + 4位序号，如 P202401010001
	today := time.Now().Format("20060102")
	prefix := "P" + today

	var count int64
	err := r.db.WithContext(ctx).
		Model(&entity.Patient{}).
		Where("patient_no LIKE ?", prefix+"%").
		Count(&count).Error
	if err != nil {
		return "", errors.Wrap(err, "DATABASE_ERROR", "生成患者编号失败")
	}

	return fmt.Sprintf("%s%04d", prefix, count+1), nil
}
