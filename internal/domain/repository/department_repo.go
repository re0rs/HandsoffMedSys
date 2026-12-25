package repository

import (
	"context"

	"github.com/google/uuid"

	"handoff-med-sys/internal/domain/entity"
)

// DepartmentRepository 科室仓储接口
type DepartmentRepository interface {
	// Create 创建科室
	Create(ctx context.Context, department *entity.Department) error

	// Update 更新科室
	Update(ctx context.Context, department *entity.Department) error

	// Delete 删除科室（软删除）
	Delete(ctx context.Context, id uuid.UUID) error

	// FindByID 根据 ID 查找
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Department, error)

	// FindByCode 根据代码查找
	FindByCode(ctx context.Context, code string) (*entity.Department, error)

	// FindAll 查找所有科室
	FindAll(ctx context.Context) ([]entity.Department, error)

	// FindByParentID 查找子科室
	FindByParentID(ctx context.Context, parentID *uuid.UUID) ([]entity.Department, error)

	// FindTree 获取科室树
	FindTree(ctx context.Context) ([]entity.Department, error)

	// ExistsByCode 检查代码是否存在
	ExistsByCode(ctx context.Context, code string) (bool, error)
}
