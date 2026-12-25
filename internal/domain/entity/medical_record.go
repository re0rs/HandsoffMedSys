package entity

import (
	"time"

	"github.com/google/uuid"
)

// MedicalRecord 病历实体
type MedicalRecord struct {
	BaseEntity
	RecordNo        string            `json:"record_no" gorm:"uniqueIndex;size:50;not null"`    // 病历号
	PatientID       uuid.UUID         `json:"patient_id" gorm:"type:uuid;index;not null"`       // 患者 ID
	DoctorID        uuid.UUID         `json:"doctor_id" gorm:"type:uuid;index;not null"`        // 接诊医生 ID
	DepartmentID    uuid.UUID         `json:"department_id" gorm:"type:uuid;index;not null"`    // 就诊科室
	VisitType       VisitType         `json:"visit_type" gorm:"type:varchar(20);not null"`      // 就诊类型
	VisitTime       time.Time         `json:"visit_time" gorm:"index;not null"`                 // 就诊时间

	// 病历内容
	ChiefComplaint    string   `json:"chief_complaint" gorm:"size:500"`                // 主诉
	PresentIllness    string   `json:"present_illness" gorm:"type:text"`               // 现病史
	PastHistory       string   `json:"past_history" gorm:"type:text"`                  // 既往史
	PersonalHistory   string   `json:"personal_history" gorm:"type:text"`              // 个人史
	FamilyHistory     string   `json:"family_history" gorm:"type:text"`                // 家族史
	AllergyHistory    string   `json:"allergy_history" gorm:"type:text"`               // 过敏史
	PhysicalExam      string   `json:"physical_exam" gorm:"type:text"`                 // 体格检查
	AuxiliaryExam     string   `json:"auxiliary_exam" gorm:"type:text"`                // 辅助检查
	PrimaryDiagnosis  string   `json:"primary_diagnosis" gorm:"size:500"`              // 初步诊断
	TreatmentPlan     string   `json:"treatment_plan" gorm:"type:text"`                // 治疗方案
	DoctorAdvice      string   `json:"doctor_advice" gorm:"type:text"`                 // 医嘱
	
	// AI 生成相关
	AIGeneratedDraft  string   `json:"ai_generated_draft" gorm:"type:text"`            // AI 生成的初稿
	AIConfidence      float64  `json:"ai_confidence"`                                   // AI 置信度
	AISuggestions     []string `json:"ai_suggestions" gorm:"type:jsonb;serializer:json"` // AI 建议

	// 状态和审核
	Status            RecordStatus `json:"status" gorm:"type:varchar(20);default:'draft'"` // 状态
	ReviewedBy        *uuid.UUID   `json:"reviewed_by" gorm:"type:uuid"`                   // 审核医生
	ReviewedAt        *time.Time   `json:"reviewed_at"`                                    // 审核时间
	ReviewComments    string       `json:"review_comments" gorm:"size:1000"`               // 审核意见

	// 质控相关
	QualityScore      *int         `json:"quality_score"`                                   // 质控评分
	QualityCheckedAt  *time.Time   `json:"quality_checked_at"`                              // 质控时间
	QualityIssues     []QualityIssue `json:"quality_issues" gorm:"type:jsonb;serializer:json"` // 质控问题

	// 关联
	Patient       *Patient       `json:"patient,omitempty" gorm:"foreignKey:PatientID"`
	Doctor        *Doctor        `json:"doctor,omitempty" gorm:"foreignKey:DoctorID"`
	Department    *Department    `json:"department,omitempty" gorm:"foreignKey:DepartmentID"`
	Reviewer      *Doctor        `json:"reviewer,omitempty" gorm:"foreignKey:ReviewedBy"`
	Diagnoses     []Diagnosis    `json:"diagnoses,omitempty" gorm:"foreignKey:RecordID"`
	Prescriptions []Prescription `json:"prescriptions,omitempty" gorm:"foreignKey:RecordID"`
	Examinations  []Examination  `json:"examinations,omitempty" gorm:"foreignKey:RecordID"`
}

// TableName 表名
func (MedicalRecord) TableName() string {
	return "medical_records"
}

// VisitType 就诊类型
type VisitType string

const (
	VisitTypeOutpatient VisitType = "outpatient" // 门诊
	VisitTypeInpatient  VisitType = "inpatient"  // 住院
	VisitTypeEmergency  VisitType = "emergency"  // 急诊
	VisitTypeRevisit    VisitType = "revisit"    // 复诊
)

// RecordStatus 病历状态
type RecordStatus string

const (
	RecordStatusDraft    RecordStatus = "draft"    // 草稿
	RecordStatusPending  RecordStatus = "pending"  // 待审核
	RecordStatusApproved RecordStatus = "approved" // 已审核
	RecordStatusRejected RecordStatus = "rejected" // 已退回
	RecordStatusArchived RecordStatus = "archived" // 已归档
)

// QualityIssue 质控问题
type QualityIssue struct {
	Field    string `json:"field"`    // 字段
	Level    string `json:"level"`    // 级别: error, warning, info
	Message  string `json:"message"`  // 问题描述
}

// IsDraft 是否为草稿
func (r *MedicalRecord) IsDraft() bool {
	return r.Status == RecordStatusDraft
}

// IsPending 是否待审核
func (r *MedicalRecord) IsPending() bool {
	return r.Status == RecordStatusPending
}

// IsApproved 是否已审核
func (r *MedicalRecord) IsApproved() bool {
	return r.Status == RecordStatusApproved
}

// CanEdit 是否可编辑
func (r *MedicalRecord) CanEdit() bool {
	return r.Status == RecordStatusDraft || r.Status == RecordStatusRejected
}

// CanReview 是否可审核
func (r *MedicalRecord) CanReview() bool {
	return r.Status == RecordStatusPending
}

// SubmitForReview 提交审核
func (r *MedicalRecord) SubmitForReview() {
	r.Status = RecordStatusPending
}

// Approve 审核通过
func (r *MedicalRecord) Approve(reviewerID uuid.UUID, comments string) {
	now := time.Now()
	r.Status = RecordStatusApproved
	r.ReviewedBy = &reviewerID
	r.ReviewedAt = &now
	r.ReviewComments = comments
}

// Reject 审核退回
func (r *MedicalRecord) Reject(reviewerID uuid.UUID, comments string) {
	now := time.Now()
	r.Status = RecordStatusRejected
	r.ReviewedBy = &reviewerID
	r.ReviewedAt = &now
	r.ReviewComments = comments
}
