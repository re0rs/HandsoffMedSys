package entity

import (
	"github.com/google/uuid"
)

// Department 科室实体
type Department struct {
	BaseEntity
	Code        string    `json:"code" gorm:"uniqueIndex;size:50;not null"`         // 科室代码
	Name        string    `json:"name" gorm:"size:100;not null"`                     // 科室名称
	ParentID    *uuid.UUID `json:"parent_id" gorm:"type:uuid;index"`                 // 上级科室
	Level       int       `json:"level" gorm:"default:1"`                            // 层级
	Sort        int       `json:"sort" gorm:"default:0"`                             // 排序
	Status      Status    `json:"status" gorm:"type:varchar(20);default:'active'"`   // 状态
	Description string    `json:"description" gorm:"size:500"`                       // 描述

	// 关联
	Parent   *Department  `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
	Children []Department `json:"children,omitempty" gorm:"foreignKey:ParentID"`
	Doctors  []Doctor     `json:"doctors,omitempty" gorm:"foreignKey:DepartmentID"`
}

// TableName 表名
func (Department) TableName() string {
	return "departments"
}

// Status 状态枚举
type Status string

const (
	StatusActive   Status = "active"   // 启用
	StatusInactive Status = "inactive" // 停用
)

// IsActive 是否启用
func (d *Department) IsActive() bool {
	return d.Status == StatusActive
}
