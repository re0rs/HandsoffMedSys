package entity

import (
	"github.com/google/uuid"
)

// Diagnosis 诊断
type Diagnosis struct {
	BaseEntity
	RecordID      uuid.UUID       `json:"record_id" gorm:"type:uuid;index;not null"`      // 病历 ID
	PatientID     uuid.UUID       `json:"patient_id" gorm:"type:uuid;index;not null"`     // 患者 ID
	ICDCode       string          `json:"icd_code" gorm:"size:20"`                        // ICD 编码
	DiagnosisName string          `json:"diagnosis_name" gorm:"size:500;not null"`        // 诊断名称
	DiagnosisType DiagnosisType   `json:"diagnosis_type" gorm:"type:varchar(20)"`         // 诊断类型
	IsPrimary     bool            `json:"is_primary" gorm:"default:false"`                // 是否主诊断
	IsConfirmed   bool            `json:"is_confirmed" gorm:"default:false"`              // 是否确诊
	Basis         string          `json:"basis" gorm:"type:text"`                         // 诊断依据
	Remark        string          `json:"remark" gorm:"size:500"`                         // 备注
	Sort          int             `json:"sort" gorm:"default:0"`                          // 排序

	// 关联
	Record  *MedicalRecord `json:"record,omitempty" gorm:"foreignKey:RecordID"`
	Patient *Patient       `json:"patient,omitempty" gorm:"foreignKey:PatientID"`
}

// TableName 表名
func (Diagnosis) TableName() string {
	return "diagnoses"
}

// DiagnosisType 诊断类型
type DiagnosisType string

const (
	DiagnosisTypePreliminary DiagnosisType = "preliminary" // 初步诊断
	DiagnosisTypeConfirmed   DiagnosisType = "confirmed"   // 确定诊断
	DiagnosisTypeAdmission   DiagnosisType = "admission"   // 入院诊断
	DiagnosisTypeDischarge   DiagnosisType = "discharge"   // 出院诊断
	DiagnosisTypeSupplement  DiagnosisType = "supplement"  // 补充诊断
	DiagnosisTypeDifferential DiagnosisType = "differential" // 鉴别诊断
)
