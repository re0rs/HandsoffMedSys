package entity

import (
	"time"

	"github.com/google/uuid"
)

// Patient 患者实体
type Patient struct {
	BaseEntity
	PatientNo      string     `json:"patient_no" gorm:"uniqueIndex;size:50;not null"`    // 患者编号
	Name           string     `json:"name" gorm:"size:50;not null"`                       // 姓名
	Gender         Gender     `json:"gender" gorm:"type:varchar(10)"`                     // 性别
	BirthDate      *time.Time `json:"birth_date"`                                         // 出生日期
	IDCardEncrypted string    `json:"-" gorm:"column:id_card;size:255"`                  // 身份证号(加密存储)
	IDCardMasked   string     `json:"id_card" gorm:"-"`                                   // 身份证号(脱敏显示)
	Phone          string     `json:"phone" gorm:"size:20;index"`                         // 联系电话
	PhoneBackup    string     `json:"phone_backup" gorm:"size:20"`                        // 备用电话
	Email          string     `json:"email" gorm:"size:100"`                              // 邮箱
	Address        string     `json:"address" gorm:"size:500"`                            // 地址
	EmergencyContact string   `json:"emergency_contact" gorm:"size:50"`                   // 紧急联系人
	EmergencyPhone string     `json:"emergency_phone" gorm:"size:20"`                     // 紧急联系电话
	Allergies      []string   `json:"allergies" gorm:"type:jsonb;serializer:json"`        // 过敏史
	BloodType      BloodType  `json:"blood_type" gorm:"type:varchar(10)"`                 // 血型
	MedicalHistory []string   `json:"medical_history" gorm:"type:jsonb;serializer:json"`  // 既往病史
	FamilyHistory  []string   `json:"family_history" gorm:"type:jsonb;serializer:json"`   // 家族病史
	Status         Status     `json:"status" gorm:"type:varchar(20);default:'active'"`    // 状态
	Remark         string     `json:"remark" gorm:"size:1000"`                            // 备注

	// 关联
	MedicalRecords []MedicalRecord `json:"medical_records,omitempty" gorm:"foreignKey:PatientID"`
}

// TableName 表名
func (Patient) TableName() string {
	return "patients"
}

// BloodType 血型
type BloodType string

const (
	BloodTypeA     BloodType = "A"
	BloodTypeB     BloodType = "B"
	BloodTypeAB    BloodType = "AB"
	BloodTypeO     BloodType = "O"
	BloodTypeUnknown BloodType = "unknown"
)

// Age 计算年龄
func (p *Patient) Age() int {
	if p.BirthDate == nil {
		return 0
	}
	now := time.Now()
	age := now.Year() - p.BirthDate.Year()
	if now.YearDay() < p.BirthDate.YearDay() {
		age--
	}
	return age
}

// IsActive 是否有效
func (p *Patient) IsActive() bool {
	return p.Status == StatusActive
}

// HasAllergy 是否有某种过敏
func (p *Patient) HasAllergy(allergy string) bool {
	for _, a := range p.Allergies {
		if a == allergy {
			return true
		}
	}
	return false
}

// SetIDCard 设置身份证号（加密）
func (p *Patient) SetIDCard(idCard string, encryptor func(string) (string, error)) error {
	encrypted, err := encryptor(idCard)
	if err != nil {
		return err
	}
	p.IDCardEncrypted = encrypted
	p.IDCardMasked = maskIDCard(idCard)
	return nil
}

// GetIDCard 获取身份证号（解密）
func (p *Patient) GetIDCard(decryptor func(string) (string, error)) (string, error) {
	if p.IDCardEncrypted == "" {
		return "", nil
	}
	return decryptor(p.IDCardEncrypted)
}

// maskIDCard 身份证号脱敏
func maskIDCard(idCard string) string {
	if len(idCard) < 8 {
		return idCard
	}
	// 保留前3位和后4位
	return idCard[:3] + "***********" + idCard[len(idCard)-4:]
}

// MaskPhone 手机号脱敏
func MaskPhone(phone string) string {
	if len(phone) < 7 {
		return phone
	}
	return phone[:3] + "****" + phone[len(phone)-4:]
}

// PatientSummary 患者摘要（用于列表展示）
type PatientSummary struct {
	ID        uuid.UUID `json:"id"`
	PatientNo string    `json:"patient_no"`
	Name      string    `json:"name"`
	Gender    Gender    `json:"gender"`
	Age       int       `json:"age"`
	Phone     string    `json:"phone"`
	Status    Status    `json:"status"`
}

// ToSummary 转换为摘要
func (p *Patient) ToSummary() *PatientSummary {
	return &PatientSummary{
		ID:        p.ID,
		PatientNo: p.PatientNo,
		Name:      p.Name,
		Gender:    p.Gender,
		Age:       p.Age(),
		Phone:     MaskPhone(p.Phone),
		Status:    p.Status,
	}
}
