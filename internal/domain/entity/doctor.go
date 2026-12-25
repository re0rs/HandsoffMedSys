package entity

import (
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// Doctor 医生/用户实体
type Doctor struct {
	BaseEntity
	EmployeeNo   string     `json:"employee_no" gorm:"uniqueIndex;size:50;not null"`  // 工号
	Username     string     `json:"username" gorm:"uniqueIndex;size:50;not null"`     // 用户名
	Password     string     `json:"-" gorm:"size:255;not null"`                       // 密码(加密)
	Name         string     `json:"name" gorm:"size:50;not null"`                     // 姓名
	Gender       Gender     `json:"gender" gorm:"type:varchar(10)"`                   // 性别
	Phone        string     `json:"phone" gorm:"size:20"`                             // 手机号
	Email        string     `json:"email" gorm:"size:100"`                            // 邮箱
	Avatar       string     `json:"avatar" gorm:"size:255"`                           // 头像 URL
	DepartmentID uuid.UUID  `json:"department_id" gorm:"type:uuid;index;not null"`    // 所属科室
	Title        DoctorTitle `json:"title" gorm:"type:varchar(50)"`                   // 职称
	Role         Role       `json:"role" gorm:"type:varchar(20);default:'doctor'"`    // 角色
	Specialties  []string   `json:"specialties" gorm:"type:jsonb;serializer:json"`    // 专长
	Bio          string     `json:"bio" gorm:"size:1000"`                             // 简介
	Status       Status     `json:"status" gorm:"type:varchar(20);default:'active'"`  // 状态
	LastLoginAt  *time.Time `json:"last_login_at"`                                    // 最后登录时间
	LastLoginIP  string     `json:"last_login_ip" gorm:"size:50"`                     // 最后登录 IP

	// 关联
	Department *Department `json:"department,omitempty" gorm:"foreignKey:DepartmentID"`
}

// TableName 表名
func (Doctor) TableName() string {
	return "doctors"
}

// Gender 性别枚举
type Gender string

const (
	GenderMale   Gender = "male"   // 男
	GenderFemale Gender = "female" // 女
	GenderOther  Gender = "other"  // 其他
)

// DoctorTitle 医生职称
type DoctorTitle string

const (
	TitleResident       DoctorTitle = "resident"        // 住院医师
	TitleAttending      DoctorTitle = "attending"       // 主治医师
	TitleAssociate      DoctorTitle = "associate"       // 副主任医师
	TitleChief          DoctorTitle = "chief"           // 主任医师
	TitleProfessor      DoctorTitle = "professor"       // 教授
)

// Role 角色枚举
type Role string

const (
	RoleAdmin     Role = "admin"      // 系统管理员
	RoleDirector  Role = "director"   // 科室主任
	RoleDoctor    Role = "doctor"     // 普通医生
	RoleNurse     Role = "nurse"      // 护士
	RoleReception Role = "reception"  // 前台/导诊
)

// SetPassword 设置密码（加密）
func (d *Doctor) SetPassword(password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	d.Password = string(hashedPassword)
	return nil
}

// CheckPassword 验证密码
func (d *Doctor) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(d.Password), []byte(password))
	return err == nil
}

// IsActive 是否启用
func (d *Doctor) IsActive() bool {
	return d.Status == StatusActive
}

// IsAdmin 是否为管理员
func (d *Doctor) IsAdmin() bool {
	return d.Role == RoleAdmin
}

// IsDirector 是否为科室主任
func (d *Doctor) IsDirector() bool {
	return d.Role == RoleDirector
}

// UpdateLastLogin 更新最后登录信息
func (d *Doctor) UpdateLastLogin(ip string) {
	now := time.Now()
	d.LastLoginAt = &now
	d.LastLoginIP = ip
}
