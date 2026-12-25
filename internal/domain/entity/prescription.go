package entity

import (
	"time"

	"github.com/google/uuid"
)

// Prescription 处方
type Prescription struct {
	BaseEntity
	RecordID       uuid.UUID           `json:"record_id" gorm:"type:uuid;index;not null"`    // 病历 ID
	PatientID      uuid.UUID           `json:"patient_id" gorm:"type:uuid;index;not null"`   // 患者 ID
	DoctorID       uuid.UUID           `json:"doctor_id" gorm:"type:uuid;index;not null"`    // 开方医生
	PrescriptionNo string              `json:"prescription_no" gorm:"uniqueIndex;size:50"`   // 处方号
	Type           PrescriptionType    `json:"type" gorm:"type:varchar(20)"`                 // 处方类型
	Status         PrescriptionStatus  `json:"status" gorm:"type:varchar(20);default:'pending'"` // 状态
	TotalAmount    float64             `json:"total_amount"`                                  // 总金额
	ValidDays      int                 `json:"valid_days" gorm:"default:3"`                   // 有效天数
	Remark         string              `json:"remark" gorm:"size:500"`                        // 备注

	// 关联
	Record  *MedicalRecord       `json:"record,omitempty" gorm:"foreignKey:RecordID"`
	Patient *Patient             `json:"patient,omitempty" gorm:"foreignKey:PatientID"`
	Doctor  *Doctor              `json:"doctor,omitempty" gorm:"foreignKey:DoctorID"`
	Items   []PrescriptionItem   `json:"items,omitempty" gorm:"foreignKey:PrescriptionID"`
}

// TableName 表名
func (Prescription) TableName() string {
	return "prescriptions"
}

// PrescriptionType 处方类型
type PrescriptionType string

const (
	PrescriptionTypeWestern  PrescriptionType = "western"   // 西药
	PrescriptionTypeChinese  PrescriptionType = "chinese"   // 中药
	PrescriptionTypeHerb     PrescriptionType = "herb"      // 草药
	PrescriptionTypeExternal PrescriptionType = "external"  // 外用
)

// PrescriptionStatus 处方状态
type PrescriptionStatus string

const (
	PrescriptionStatusPending   PrescriptionStatus = "pending"   // 待审核
	PrescriptionStatusApproved  PrescriptionStatus = "approved"  // 已审核
	PrescriptionStatusDispensed PrescriptionStatus = "dispensed" // 已发药
	PrescriptionStatusCompleted PrescriptionStatus = "completed" // 已完成
	PrescriptionStatusCancelled PrescriptionStatus = "cancelled" // 已取消
)

// PrescriptionItem 处方明细
type PrescriptionItem struct {
	BaseEntity
	PrescriptionID uuid.UUID `json:"prescription_id" gorm:"type:uuid;index;not null"` // 处方 ID
	MedicineCode   string    `json:"medicine_code" gorm:"size:50;not null"`           // 药品代码
	MedicineName   string    `json:"medicine_name" gorm:"size:200;not null"`          // 药品名称
	Specification  string    `json:"specification" gorm:"size:100"`                   // 规格
	Dosage         string    `json:"dosage" gorm:"size:100;not null"`                 // 用量
	Frequency      string    `json:"frequency" gorm:"size:100;not null"`              // 用药频次
	Route          string    `json:"route" gorm:"size:50"`                            // 用药途径
	Duration       string    `json:"duration" gorm:"size:50"`                         // 疗程
	Quantity       int       `json:"quantity" gorm:"not null"`                        // 数量
	Unit           string    `json:"unit" gorm:"size:20"`                             // 单位
	UnitPrice      float64   `json:"unit_price"`                                      // 单价
	Amount         float64   `json:"amount"`                                          // 金额
	Instructions   string    `json:"instructions" gorm:"size:500"`                    // 用药说明
	Remark         string    `json:"remark" gorm:"size:200"`                          // 备注

	// 关联
	Prescription *Prescription `json:"-" gorm:"foreignKey:PrescriptionID"`
}

// TableName 表名
func (PrescriptionItem) TableName() string {
	return "prescription_items"
}

// IsExpired 是否过期
func (p *Prescription) IsExpired() bool {
	expireTime := p.CreatedAt.AddDate(0, 0, p.ValidDays)
	return time.Now().After(expireTime)
}
