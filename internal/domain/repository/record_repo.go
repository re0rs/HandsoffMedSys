package repository

import (
	"context"
	"time"

	"github.com/google/uuid"

	"handoff-med-sys/internal/domain/entity"
)

// MedicalRecordRepository 病历仓储接口
type MedicalRecordRepository interface {
	// Create 创建病历
	Create(ctx context.Context, record *entity.MedicalRecord) error

	// Update 更新病历
	Update(ctx context.Context, record *entity.MedicalRecord) error

	// Delete 删除病历（软删除）
	Delete(ctx context.Context, id uuid.UUID) error

	// FindByID 根据 ID 查找
	FindByID(ctx context.Context, id uuid.UUID) (*entity.MedicalRecord, error)

	// FindByIDWithDetails 根据 ID 查找（含关联数据）
	FindByIDWithDetails(ctx context.Context, id uuid.UUID) (*entity.MedicalRecord, error)

	// FindByRecordNo 根据病历号查找
	FindByRecordNo(ctx context.Context, recordNo string) (*entity.MedicalRecord, error)

	// FindByPatientID 根据患者 ID 查找
	FindByPatientID(ctx context.Context, patientID uuid.UUID, limit int) ([]entity.MedicalRecord, error)

	// List 分页查询
	List(ctx context.Context, filter *RecordFilter) ([]entity.MedicalRecord, int64, error)

	// GenerateRecordNo 生成病历号
	GenerateRecordNo(ctx context.Context) (string, error)

	// UpdateStatus 更新状态
	UpdateStatus(ctx context.Context, id uuid.UUID, status entity.RecordStatus) error

	// UpdateAIDraft 更新 AI 生成的初稿
	UpdateAIDraft(ctx context.Context, id uuid.UUID, draft string, confidence float64, suggestions []string) error

	// UpdateQualityCheck 更新质控结果
	UpdateQualityCheck(ctx context.Context, id uuid.UUID, score int, issues []entity.QualityIssue) error
}

// RecordFilter 病历查询过滤条件
type RecordFilter struct {
	PatientID    *uuid.UUID          `json:"patient_id"`
	DoctorID     *uuid.UUID          `json:"doctor_id"`
	DepartmentID *uuid.UUID          `json:"department_id"`
	VisitType    *entity.VisitType   `json:"visit_type"`
	Status       *entity.RecordStatus `json:"status"`
	Keyword      string              `json:"keyword"`
	StartDate    *time.Time          `json:"start_date"`
	EndDate      *time.Time          `json:"end_date"`
	Page         int                 `json:"page"`
	Limit        int                 `json:"limit"`
}

// NewRecordFilter 创建默认过滤条件
func NewRecordFilter() *RecordFilter {
	return &RecordFilter{
		Page:  1,
		Limit: 20,
	}
}

// Offset 计算偏移量
func (f *RecordFilter) Offset() int {
	if f.Page < 1 {
		f.Page = 1
	}
	return (f.Page - 1) * f.Limit
}

// DiagnosisRepository 诊断仓储接口
type DiagnosisRepository interface {
	Create(ctx context.Context, diagnosis *entity.Diagnosis) error
	Update(ctx context.Context, diagnosis *entity.Diagnosis) error
	Delete(ctx context.Context, id uuid.UUID) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Diagnosis, error)
	FindByRecordID(ctx context.Context, recordID uuid.UUID) ([]entity.Diagnosis, error)
	FindByPatientID(ctx context.Context, patientID uuid.UUID) ([]entity.Diagnosis, error)
	BatchCreate(ctx context.Context, diagnoses []entity.Diagnosis) error
	DeleteByRecordID(ctx context.Context, recordID uuid.UUID) error
}

// PrescriptionRepository 处方仓储接口
type PrescriptionRepository interface {
	Create(ctx context.Context, prescription *entity.Prescription) error
	Update(ctx context.Context, prescription *entity.Prescription) error
	Delete(ctx context.Context, id uuid.UUID) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Prescription, error)
	FindByIDWithItems(ctx context.Context, id uuid.UUID) (*entity.Prescription, error)
	FindByRecordID(ctx context.Context, recordID uuid.UUID) ([]entity.Prescription, error)
	FindByPatientID(ctx context.Context, patientID uuid.UUID, limit int) ([]entity.Prescription, error)
}

// ExaminationRepository 检查仓储接口
type ExaminationRepository interface {
	Create(ctx context.Context, examination *entity.Examination) error
	Update(ctx context.Context, examination *entity.Examination) error
	Delete(ctx context.Context, id uuid.UUID) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Examination, error)
	FindByRecordID(ctx context.Context, recordID uuid.UUID) ([]entity.Examination, error)
	FindByPatientID(ctx context.Context, patientID uuid.UUID, limit int) ([]entity.Examination, error)
	FindByPatientIDAndType(ctx context.Context, patientID uuid.UUID, examType entity.ExamType) ([]entity.Examination, error)
}
