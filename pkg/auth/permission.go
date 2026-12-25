package auth

import (
	"handoff-med-sys/internal/domain/entity"
)

// Permission 权限定义
type Permission string

const (
	// 系统管理权限
	PermAdminAccess    Permission = "admin:access"     // 访问管理后台
	PermUserManage     Permission = "user:manage"      // 用户管理
	PermDeptManage     Permission = "dept:manage"      // 科室管理
	PermSystemConfig   Permission = "system:config"    // 系统配置

	// 患者管理权限
	PermPatientView    Permission = "patient:view"     // 查看患者
	PermPatientCreate  Permission = "patient:create"   // 创建患者
	PermPatientEdit    Permission = "patient:edit"     // 编辑患者
	PermPatientDelete  Permission = "patient:delete"   // 删除患者

	// 病历管理权限
	PermRecordView     Permission = "record:view"      // 查看病历
	PermRecordCreate   Permission = "record:create"    // 创建病历
	PermRecordEdit     Permission = "record:edit"      // 编辑病历
	PermRecordDelete   Permission = "record:delete"    // 删除病历
	PermRecordApprove  Permission = "record:approve"   // 审核病历
	PermRecordGenerate Permission = "record:generate"  // AI 生成病历

	// 预约管理权限
	PermAppointmentView   Permission = "appointment:view"   // 查看预约
	PermAppointmentCreate Permission = "appointment:create" // 创建预约
	PermAppointmentEdit   Permission = "appointment:edit"   // 编辑预约
	PermAppointmentDelete Permission = "appointment:delete" // 删除预约

	// 随访管理权限
	PermFollowUpView   Permission = "followup:view"    // 查看随访
	PermFollowUpCreate Permission = "followup:create"  // 创建随访
	PermFollowUpEdit   Permission = "followup:edit"    // 编辑随访
	PermFollowUpDelete Permission = "followup:delete"  // 删除随访

	// 任务管理权限
	PermTaskView       Permission = "task:view"        // 查看任务
	PermTaskCreate     Permission = "task:create"      // 创建任务
	PermTaskAssign     Permission = "task:assign"      // 分配任务
	PermTaskComplete   Permission = "task:complete"    // 完成任务

	// 报表权限
	PermReportView     Permission = "report:view"      // 查看报表
	PermReportExport   Permission = "report:export"    // 导出报表
)

// RolePermissions 角色权限映射
var RolePermissions = map[entity.Role][]Permission{
	entity.RoleAdmin: {
		// 管理员拥有所有权限
		PermAdminAccess, PermUserManage, PermDeptManage, PermSystemConfig,
		PermPatientView, PermPatientCreate, PermPatientEdit, PermPatientDelete,
		PermRecordView, PermRecordCreate, PermRecordEdit, PermRecordDelete, PermRecordApprove, PermRecordGenerate,
		PermAppointmentView, PermAppointmentCreate, PermAppointmentEdit, PermAppointmentDelete,
		PermFollowUpView, PermFollowUpCreate, PermFollowUpEdit, PermFollowUpDelete,
		PermTaskView, PermTaskCreate, PermTaskAssign, PermTaskComplete,
		PermReportView, PermReportExport,
	},
	entity.RoleDirector: {
		// 科室主任：管理本科室 + 审核权限
		PermPatientView, PermPatientCreate, PermPatientEdit,
		PermRecordView, PermRecordCreate, PermRecordEdit, PermRecordApprove, PermRecordGenerate,
		PermAppointmentView, PermAppointmentCreate, PermAppointmentEdit, PermAppointmentDelete,
		PermFollowUpView, PermFollowUpCreate, PermFollowUpEdit, PermFollowUpDelete,
		PermTaskView, PermTaskCreate, PermTaskAssign, PermTaskComplete,
		PermReportView, PermReportExport,
	},
	entity.RoleDoctor: {
		// 普通医生：基本诊疗权限
		PermPatientView, PermPatientCreate, PermPatientEdit,
		PermRecordView, PermRecordCreate, PermRecordEdit, PermRecordGenerate,
		PermAppointmentView, PermAppointmentCreate, PermAppointmentEdit,
		PermFollowUpView, PermFollowUpCreate, PermFollowUpEdit,
		PermTaskView, PermTaskComplete,
		PermReportView,
	},
	entity.RoleNurse: {
		// 护士：患者护理相关权限
		PermPatientView,
		PermRecordView,
		PermAppointmentView, PermAppointmentCreate,
		PermFollowUpView, PermFollowUpCreate, PermFollowUpEdit,
		PermTaskView, PermTaskComplete,
	},
	entity.RoleReception: {
		// 前台：预约和患者登记
		PermPatientView, PermPatientCreate, PermPatientEdit,
		PermAppointmentView, PermAppointmentCreate, PermAppointmentEdit, PermAppointmentDelete,
	},
}

// HasPermission 检查角色是否有某权限
func HasPermission(role entity.Role, permission Permission) bool {
	permissions, ok := RolePermissions[role]
	if !ok {
		return false
	}

	for _, p := range permissions {
		if p == permission {
			return true
		}
	}
	return false
}

// GetPermissions 获取角色的所有权限
func GetPermissions(role entity.Role) []Permission {
	return RolePermissions[role]
}

// HasAnyPermission 检查是否有任一权限
func HasAnyPermission(role entity.Role, permissions ...Permission) bool {
	for _, perm := range permissions {
		if HasPermission(role, perm) {
			return true
		}
	}
	return false
}

// HasAllPermissions 检查是否有所有权限
func HasAllPermissions(role entity.Role, permissions ...Permission) bool {
	for _, perm := range permissions {
		if !HasPermission(role, perm) {
			return false
		}
	}
	return true
}
