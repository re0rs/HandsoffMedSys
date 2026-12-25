package repository

import (
	"context"

	"github.com/google/uuid"

	"handoff-med-sys/internal/domain/entity"
)

// DoctorRepository 医生仓储接口
type DoctorRepository interface {
	// Create 创建医生
	Create(ctx context.Context, doctor *entity.Doctor) error

	// Update 更新医生
	Update(ctx context.Context, doctor *entity.Doctor) error

	// Delete 删除医生（软删除）
	Delete(ctx context.Context, id uuid.UUID) error

	// FindByID 根据 ID 查找
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Doctor, error)

	// FindByUsername 根据用户名查找
	FindByUsername(ctx context.Context, username string) (*entity.Doctor, error)

	// FindByEmployeeNo 根据工号查找
	FindByEmployeeNo(ctx context.Context, employeeNo string) (*entity.Doctor, error)

	// FindByDepartmentID 根据科室查找
	FindByDepartmentID(ctx context.Context, departmentID uuid.UUID) ([]entity.Doctor, error)

	// List 分页查询
	List(ctx context.Context, filter *DoctorFilter) ([]entity.Doctor, int64, error)

	// ExistsByUsername 检查用户名是否存在
	ExistsByUsername(ctx context.Context, username string) (bool, error)

	// ExistsByEmployeeNo 检查工号是否存在
	ExistsByEmployeeNo(ctx context.Context, employeeNo string) (bool, error)

	// UpdateLastLogin 更新最后登录信息
	UpdateLastLogin(ctx context.Context, id uuid.UUID, ip string) error
}

// DoctorFilter 医生查询过滤条件
type DoctorFilter struct {
	DepartmentID *uuid.UUID     `json:"department_id"`
	Role         *entity.Role   `json:"role"`
	Status       *entity.Status `json:"status"`
	Keyword      string         `json:"keyword"` // 搜索关键词（姓名/工号）
	Page         int            `json:"page"`
	Limit        int            `json:"limit"`
}

// NewDoctorFilter 创建默认过滤条件
func NewDoctorFilter() *DoctorFilter {
	return &DoctorFilter{
		Page:  1,
		Limit: 20,
	}
}

// Offset 计算偏移量
func (f *DoctorFilter) Offset() int {
	if f.Page < 1 {
		f.Page = 1
	}
	return (f.Page - 1) * f.Limit
}
