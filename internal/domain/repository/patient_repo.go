package repository

import (
	"context"

	"github.com/google/uuid"

	"handoff-med-sys/internal/domain/entity"
)

// PatientRepository 患者仓储接口
type PatientRepository interface {
	// Create 创建患者
	Create(ctx context.Context, patient *entity.Patient) error

	// Update 更新患者
	Update(ctx context.Context, patient *entity.Patient) error

	// Delete 删除患者（软删除）
	Delete(ctx context.Context, id uuid.UUID) error

	// FindByID 根据 ID 查找
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Patient, error)

	// FindByPatientNo 根据患者编号查找
	FindByPatientNo(ctx context.Context, patientNo string) (*entity.Patient, error)

	// FindByIDCard 根据身份证号查找
	FindByIDCard(ctx context.Context, idCardEncrypted string) (*entity.Patient, error)

	// FindByPhone 根据手机号查找
	FindByPhone(ctx context.Context, phone string) (*entity.Patient, error)

	// List 分页查询
	List(ctx context.Context, filter *PatientFilter) ([]entity.Patient, int64, error)

	// Search 搜索患者
	Search(ctx context.Context, keyword string, limit int) ([]entity.Patient, error)

	// ExistsByPatientNo 检查患者编号是否存在
	ExistsByPatientNo(ctx context.Context, patientNo string) (bool, error)

	// ExistsByIDCard 检查身份证号是否存在
	ExistsByIDCard(ctx context.Context, idCardEncrypted string) (bool, error)

	// GeneratePatientNo 生成患者编号
	GeneratePatientNo(ctx context.Context) (string, error)
}

// PatientFilter 患者查询过滤条件
type PatientFilter struct {
	Keyword   string         `json:"keyword"`   // 搜索关键词（姓名/编号/手机）
	Gender    *entity.Gender `json:"gender"`    // 性别
	Status    *entity.Status `json:"status"`    // 状态
	BloodType *entity.BloodType `json:"blood_type"` // 血型
	HasAllergy *bool         `json:"has_allergy"` // 是否有过敏史
	AgeMin    *int           `json:"age_min"`    // 最小年龄
	AgeMax    *int           `json:"age_max"`    // 最大年龄
	Page      int            `json:"page"`
	Limit     int            `json:"limit"`
}

// NewPatientFilter 创建默认过滤条件
func NewPatientFilter() *PatientFilter {
	return &PatientFilter{
		Page:  1,
		Limit: 20,
	}
}

// Offset 计算偏移量
func (f *PatientFilter) Offset() int {
	if f.Page < 1 {
		f.Page = 1
	}
	return (f.Page - 1) * f.Limit
}
