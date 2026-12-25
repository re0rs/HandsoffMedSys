package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"handoff-med-sys/internal/domain/entity"
	"handoff-med-sys/internal/domain/repository"
	"handoff-med-sys/pkg/errors"
)

// doctorRepository 医生仓储实现
type doctorRepository struct {
	db *DB
}

// NewDoctorRepository 创建医生仓储
func NewDoctorRepository(db *DB) repository.DoctorRepository {
	return &doctorRepository{db: db}
}

func (r *doctorRepository) Create(ctx context.Context, doctor *entity.Doctor) error {
	if err := r.db.WithContext(ctx).Create(doctor).Error; err != nil {
		return errors.Wrap(err, "DATABASE_ERROR", "创建医生失败")
	}
	return nil
}

func (r *doctorRepository) Update(ctx context.Context, doctor *entity.Doctor) error {
	if err := r.db.WithContext(ctx).Save(doctor).Error; err != nil {
		return errors.Wrap(err, "DATABASE_ERROR", "更新医生失败")
	}
	return nil
}

func (r *doctorRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&entity.Doctor{}, id)
	if result.Error != nil {
		return errors.Wrap(result.Error, "DATABASE_ERROR", "删除医生失败")
	}
	if result.RowsAffected == 0 {
		return errors.ErrDoctorNotFound
	}
	return nil
}

func (r *doctorRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.Doctor, error) {
	var doctor entity.Doctor
	err := r.db.WithContext(ctx).
		Preload("Department").
		First(&doctor, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrDoctorNotFound
		}
		return nil, errors.Wrap(err, "DATABASE_ERROR", "查询医生失败")
	}
	return &doctor, nil
}

func (r *doctorRepository) FindByUsername(ctx context.Context, username string) (*entity.Doctor, error) {
	var doctor entity.Doctor
	err := r.db.WithContext(ctx).
		Preload("Department").
		Where("username = ?", username).
		First(&doctor).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrDoctorNotFound
		}
		return nil, errors.Wrap(err, "DATABASE_ERROR", "查询医生失败")
	}
	return &doctor, nil
}

func (r *doctorRepository) FindByEmployeeNo(ctx context.Context, employeeNo string) (*entity.Doctor, error) {
	var doctor entity.Doctor
	err := r.db.WithContext(ctx).
		Preload("Department").
		Where("employee_no = ?", employeeNo).
		First(&doctor).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrDoctorNotFound
		}
		return nil, errors.Wrap(err, "DATABASE_ERROR", "查询医生失败")
	}
	return &doctor, nil
}

func (r *doctorRepository) FindByDepartmentID(ctx context.Context, departmentID uuid.UUID) ([]entity.Doctor, error) {
	var doctors []entity.Doctor
	err := r.db.WithContext(ctx).
		Where("department_id = ?", departmentID).
		Where("status = ?", entity.StatusActive).
		Order("name ASC").
		Find(&doctors).Error
	if err != nil {
		return nil, errors.Wrap(err, "DATABASE_ERROR", "查询医生列表失败")
	}
	return doctors, nil
}

func (r *doctorRepository) List(ctx context.Context, filter *repository.DoctorFilter) ([]entity.Doctor, int64, error) {
	var doctors []entity.Doctor
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.Doctor{})

	// 应用过滤条件
	if filter.DepartmentID != nil {
		query = query.Where("department_id = ?", *filter.DepartmentID)
	}
	if filter.Role != nil {
		query = query.Where("role = ?", *filter.Role)
	}
	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}
	if filter.Keyword != "" {
		keyword := "%" + filter.Keyword + "%"
		query = query.Where("name LIKE ? OR employee_no LIKE ?", keyword, keyword)
	}

	// 统计总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, errors.Wrap(err, "DATABASE_ERROR", "统计医生数量失败")
	}

	// 分页查询
	err := query.
		Preload("Department").
		Order("created_at DESC").
		Offset(filter.Offset()).
		Limit(filter.Limit).
		Find(&doctors).Error
	if err != nil {
		return nil, 0, errors.Wrap(err, "DATABASE_ERROR", "查询医生列表失败")
	}

	return doctors, total, nil
}

func (r *doctorRepository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&entity.Doctor{}).
		Where("username = ?", username).
		Count(&count).Error
	if err != nil {
		return false, errors.Wrap(err, "DATABASE_ERROR", "检查用户名失败")
	}
	return count > 0, nil
}

func (r *doctorRepository) ExistsByEmployeeNo(ctx context.Context, employeeNo string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&entity.Doctor{}).
		Where("employee_no = ?", employeeNo).
		Count(&count).Error
	if err != nil {
		return false, errors.Wrap(err, "DATABASE_ERROR", "检查工号失败")
	}
	return count > 0, nil
}

func (r *doctorRepository) UpdateLastLogin(ctx context.Context, id uuid.UUID, ip string) error {
	now := time.Now()
	err := r.db.WithContext(ctx).
		Model(&entity.Doctor{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"last_login_at": now,
			"last_login_ip": ip,
		}).Error
	if err != nil {
		return errors.Wrap(err, "DATABASE_ERROR", "更新登录信息失败")
	}
	return nil
}
