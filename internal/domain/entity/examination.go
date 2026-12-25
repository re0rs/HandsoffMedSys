package entity

import (
	"time"

	"github.com/google/uuid"
)

// Examination 检查记录
type Examination struct {
	BaseEntity
	RecordID      uuid.UUID       `json:"record_id" gorm:"type:uuid;index;not null"`      // 病历 ID
	PatientID     uuid.UUID       `json:"patient_id" gorm:"type:uuid;index;not null"`     // 患者 ID
	ExamType      ExamType        `json:"exam_type" gorm:"type:varchar(50);not null"`     // 检查类型
	ExamName      string          `json:"exam_name" gorm:"size:200;not null"`             // 检查名称
	ExamCode      string          `json:"exam_code" gorm:"size:50"`                       // 检查代码
	ExamTime      *time.Time      `json:"exam_time"`                                       // 检查时间
	Status        ExamStatus      `json:"status" gorm:"type:varchar(20);default:'pending'"` // 状态
	Result        string          `json:"result" gorm:"type:text"`                         // 检查结果
	Conclusion    string          `json:"conclusion" gorm:"type:text"`                     // 结论
	IsAbnormal    bool            `json:"is_abnormal" gorm:"default:false"`               // 是否异常
	ReportURL     string          `json:"report_url" gorm:"size:500"`                     // 报告文件 URL
	ReportedBy    *uuid.UUID      `json:"reported_by" gorm:"type:uuid"`                   // 报告医生
	ReportedAt    *time.Time      `json:"reported_at"`                                     // 报告时间
	Remark        string          `json:"remark" gorm:"size:500"`                         // 备注

	// 关联
	Record  *MedicalRecord `json:"record,omitempty" gorm:"foreignKey:RecordID"`
	Patient *Patient       `json:"patient,omitempty" gorm:"foreignKey:PatientID"`
}

// TableName 表名
func (Examination) TableName() string {
	return "examinations"
}

// ExamType 检查类型
type ExamType string

const (
	ExamTypeLab       ExamType = "lab"       // 检验
	ExamTypeImaging   ExamType = "imaging"   // 影像
	ExamTypePathology ExamType = "pathology" // 病理
	ExamTypeECG       ExamType = "ecg"       // 心电图
	ExamTypeUltrasound ExamType = "ultrasound" // 超声
	ExamTypeEndoscopy ExamType = "endoscopy" // 内镜
	ExamTypeOther     ExamType = "other"     // 其他
)

// ExamStatus 检查状态
type ExamStatus string

const (
	ExamStatusPending   ExamStatus = "pending"   // 待检查
	ExamStatusProcessing ExamStatus = "processing" // 检查中
	ExamStatusCompleted ExamStatus = "completed" // 已完成
	ExamStatusCancelled ExamStatus = "cancelled" // 已取消
)
