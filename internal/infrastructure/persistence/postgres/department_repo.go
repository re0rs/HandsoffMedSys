package postgres

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"handoff-med-sys/internal/domain/entity"
	"handoff-med-sys/internal/domain/repository"
	"handoff-med-sys/pkg/errors"
)

// departmentRepository 科室仓储实现
type departmentRepository struct {
	db *DB
}

// NewDepartmentRepository 创建科室仓储
func NewDepartmentRepository(db *DB) repository.DepartmentRepository {
	return &departmentRepository{db: db}
}

func (r *departmentRepository) Create(ctx context.Context, department *entity.Department) error {
	if err := r.db.WithContext(ctx).Create(department).Error; err != nil {
		return errors.Wrap(err, "DATABASE_ERROR", "创建科室失败")
	}
	return nil
}

func (r *departmentRepository) Update(ctx context.Context, department *entity.Department) error {
	if err := r.db.WithContext(ctx).Save(department).Error; err != nil {
		return errors.Wrap(err, "DATABASE_ERROR", "更新科室失败")
	}
	return nil
}

func (r *departmentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&entity.Department{}, id)
	if result.Error != nil {
		return errors.Wrap(result.Error, "DATABASE_ERROR", "删除科室失败")
	}
	if result.RowsAffected == 0 {
		return errors.ErrNotFound
	}
	return nil
}

func (r *departmentRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.Department, error) {
	var department entity.Department
	err := r.db.WithContext(ctx).First(&department, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrNotFound
		}
		return nil, errors.Wrap(err, "DATABASE_ERROR", "查询科室失败")
	}
	return &department, nil
}

func (r *departmentRepository) FindByCode(ctx context.Context, code string) (*entity.Department, error) {
	var department entity.Department
	err := r.db.WithContext(ctx).
		Where("code = ?", code).
		First(&department).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrNotFound
		}
		return nil, errors.Wrap(err, "DATABASE_ERROR", "查询科室失败")
	}
	return &department, nil
}

func (r *departmentRepository) FindAll(ctx context.Context) ([]entity.Department, error) {
	var departments []entity.Department
	err := r.db.WithContext(ctx).
		Where("status = ?", entity.StatusActive).
		Order("sort ASC, name ASC").
		Find(&departments).Error
	if err != nil {
		return nil, errors.Wrap(err, "DATABASE_ERROR", "查询科室列表失败")
	}
	return departments, nil
}

func (r *departmentRepository) FindByParentID(ctx context.Context, parentID *uuid.UUID) ([]entity.Department, error) {
	var departments []entity.Department
	query := r.db.WithContext(ctx).Where("status = ?", entity.StatusActive)

	if parentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", *parentID)
	}

	err := query.Order("sort ASC, name ASC").Find(&departments).Error
	if err != nil {
		return nil, errors.Wrap(err, "DATABASE_ERROR", "查询子科室失败")
	}
	return departments, nil
}

func (r *departmentRepository) FindTree(ctx context.Context) ([]entity.Department, error) {
	var departments []entity.Department
	err := r.db.WithContext(ctx).
		Where("status = ?", entity.StatusActive).
		Preload("Children", "status = ?", entity.StatusActive).
		Where("parent_id IS NULL").
		Order("sort ASC, name ASC").
		Find(&departments).Error
	if err != nil {
		return nil, errors.Wrap(err, "DATABASE_ERROR", "查询科室树失败")
	}
	return departments, nil
}

func (r *departmentRepository) ExistsByCode(ctx context.Context, code string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&entity.Department{}).
		Where("code = ?", code).
		Count(&count).Error
	if err != nil {
		return false, errors.Wrap(err, "DATABASE_ERROR", "检查科室代码失败")
	}
	return count > 0, nil
}
