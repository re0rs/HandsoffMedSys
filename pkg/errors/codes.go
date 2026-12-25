package errors

import "net/http"

// 通用错误码
var (
	// 系统错误 (500xx)
	ErrInternal     = NewWithStatus("INTERNAL_ERROR", "内部服务器错误", http.StatusInternalServerError)
	ErrDatabase     = NewWithStatus("DATABASE_ERROR", "数据库错误", http.StatusInternalServerError)
	ErrCache        = NewWithStatus("CACHE_ERROR", "缓存服务错误", http.StatusInternalServerError)
	ErrExternalAPI  = NewWithStatus("EXTERNAL_API_ERROR", "外部服务调用失败", http.StatusBadGateway)

	// 认证错误 (401xx)
	ErrUnauthorized    = NewWithStatus("UNAUTHORIZED", "未授权访问", http.StatusUnauthorized)
	ErrInvalidToken    = NewWithStatus("INVALID_TOKEN", "无效的访问令牌", http.StatusUnauthorized)
	ErrTokenExpired    = NewWithStatus("TOKEN_EXPIRED", "访问令牌已过期", http.StatusUnauthorized)
	ErrInvalidCredentials = NewWithStatus("INVALID_CREDENTIALS", "用户名或密码错误", http.StatusUnauthorized)

	// 权限错误 (403xx)
	ErrForbidden          = NewWithStatus("FORBIDDEN", "禁止访问", http.StatusForbidden)
	ErrInsufficientPerms  = NewWithStatus("INSUFFICIENT_PERMISSIONS", "权限不足", http.StatusForbidden)

	// 请求错误 (400xx)
	ErrBadRequest      = NewWithStatus("BAD_REQUEST", "请求参数错误", http.StatusBadRequest)
	ErrValidation      = NewWithStatus("VALIDATION_ERROR", "数据验证失败", http.StatusBadRequest)
	ErrInvalidInput    = NewWithStatus("INVALID_INPUT", "输入数据无效", http.StatusBadRequest)
	ErrMissingField    = NewWithStatus("MISSING_FIELD", "缺少必填字段", http.StatusBadRequest)

	// 资源错误 (404xx)
	ErrNotFound        = NewWithStatus("NOT_FOUND", "资源不存在", http.StatusNotFound)
	ErrPatientNotFound = NewWithStatus("PATIENT_NOT_FOUND", "患者不存在", http.StatusNotFound)
	ErrRecordNotFound  = NewWithStatus("RECORD_NOT_FOUND", "病历不存在", http.StatusNotFound)
	ErrDoctorNotFound  = NewWithStatus("DOCTOR_NOT_FOUND", "医生不存在", http.StatusNotFound)
	ErrAppointmentNotFound = NewWithStatus("APPOINTMENT_NOT_FOUND", "预约不存在", http.StatusNotFound)

	// 冲突错误 (409xx)
	ErrConflict            = NewWithStatus("CONFLICT", "资源冲突", http.StatusConflict)
	ErrDuplicateEntry      = NewWithStatus("DUPLICATE_ENTRY", "数据已存在", http.StatusConflict)
	ErrAppointmentConflict = NewWithStatus("APPOINTMENT_CONFLICT", "预约时间冲突", http.StatusConflict)

	// 业务错误 (422xx)
	ErrBusinessRule        = NewWithStatus("BUSINESS_RULE_ERROR", "业务规则校验失败", http.StatusUnprocessableEntity)
	ErrRecordNotDraft      = NewWithStatus("RECORD_NOT_DRAFT", "病历不是草稿状态", http.StatusUnprocessableEntity)
	ErrRecordAlreadyApproved = NewWithStatus("RECORD_ALREADY_APPROVED", "病历已审核通过", http.StatusUnprocessableEntity)

	// 限流错误 (429xx)
	ErrTooManyRequests = NewWithStatus("TOO_MANY_REQUESTS", "请求过于频繁", http.StatusTooManyRequests)

	// 服务不可用 (503xx)
	ErrServiceUnavailable = NewWithStatus("SERVICE_UNAVAILABLE", "服务暂时不可用", http.StatusServiceUnavailable)
)

// 病历相关错误
var (
	ErrRecordGenerationFailed = NewWithStatus("RECORD_GENERATION_FAILED", "病历生成失败", http.StatusInternalServerError)
	ErrQualityCheckFailed     = NewWithStatus("QUALITY_CHECK_FAILED", "病历质控检查失败", http.StatusInternalServerError)
	ErrDischargeGenerationFailed = NewWithStatus("DISCHARGE_GENERATION_FAILED", "出院小结生成失败", http.StatusInternalServerError)
)

// 预约相关错误
var (
	ErrSlotNotAvailable = NewWithStatus("SLOT_NOT_AVAILABLE", "该时段不可预约", http.StatusConflict)
	ErrAppointmentCancelled = NewWithStatus("APPOINTMENT_CANCELLED", "预约已取消", http.StatusUnprocessableEntity)
)

// LLM 相关错误
var (
	ErrLLMTimeout     = NewWithStatus("LLM_TIMEOUT", "AI 服务响应超时", http.StatusGatewayTimeout)
	ErrLLMUnavailable = NewWithStatus("LLM_UNAVAILABLE", "AI 服务不可用", http.StatusServiceUnavailable)
	ErrLLMRateLimit   = NewWithStatus("LLM_RATE_LIMIT", "AI 服务请求限流", http.StatusTooManyRequests)
)
