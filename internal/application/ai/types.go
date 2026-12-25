package ai

import "time"

// MedicalRecordDraftRequest 病历草稿生成请求
type MedicalRecordDraftRequest struct {
	PatientID         string            `json:"patient_id"`          // 患者ID
	PatientName       string            `json:"patient_name"`        // 患者姓名
	Gender            string            `json:"gender"`              // 性别
	Age               int               `json:"age"`                 // 年龄
	SymptomDescription string           `json:"symptom_description"` // 症状描述
	ExaminationResults string           `json:"examination_results"` // 检查结果
	MedicalHistory    string            `json:"medical_history"`     // 既往病史
	Allergies         string            `json:"allergies"`           // 过敏史
	AdditionalInfo    map[string]string `json:"additional_info"`     // 其他信息
}

// MedicalRecordDraft 病历草稿
type MedicalRecordDraft struct {
	ChiefComplaint        string `json:"chief_complaint"`        // 主诉
	PresentIllness        string `json:"present_illness"`        // 现病史
	PastHistory           string `json:"past_history"`           // 既往史
	PersonalHistory       string `json:"personal_history"`       // 个人史
	FamilyHistory         string `json:"family_history"`         // 家族史
	PhysicalExamination   string `json:"physical_examination"`   // 体格检查
	AuxiliaryExamination  string `json:"auxiliary_examination"`  // 辅助检查
	PreliminaryDiagnosis  string `json:"preliminary_diagnosis"`  // 初步诊断
	TreatmentPlan         string `json:"treatment_plan"`         // 诊疗计划
	GeneratedAt           time.Time `json:"generated_at"`        // 生成时间
	TokensUsed            int    `json:"tokens_used"`            // 消耗的token数
}

// DischargeSummaryRequest 出院小结生成请求
type DischargeSummaryRequest struct {
	PatientID          string    `json:"patient_id"`           // 患者ID
	PatientName        string    `json:"patient_name"`         // 患者姓名
	Gender             string    `json:"gender"`               // 性别
	Age                int       `json:"age"`                  // 年龄
	AdmissionDate      time.Time `json:"admission_date"`       // 入院日期
	DischargeDate      time.Time `json:"discharge_date"`       // 出院日期
	AdmissionDiagnosis string    `json:"admission_diagnosis"`  // 入院诊断
	Treatments         []string  `json:"treatments"`           // 治疗措施
	Surgeries          []string  `json:"surgeries"`            // 手术记录
	Medications        []string  `json:"medications"`          // 用药记录
	LabResults         string    `json:"lab_results"`          // 检验结果
	ImagingResults     string    `json:"imaging_results"`      // 影像结果
	CurrentCondition   string    `json:"current_condition"`    // 当前状况
}

// DischargeSummary 出院小结
type DischargeSummary struct {
	AdmissionDate      string `json:"admission_date"`       // 入院日期
	DischargeDate      string `json:"discharge_date"`       // 出院日期
	AdmissionDiagnosis string `json:"admission_diagnosis"`  // 入院诊断
	DischargeDiagnosis string `json:"discharge_diagnosis"`  // 出院诊断
	HospitalCourse     string `json:"hospital_course"`      // 住院经过
	DischargeCondition string `json:"discharge_condition"`  // 出院情况
	DischargeOrders    DischargeOrders `json:"discharge_orders"` // 出院医嘱
	GeneratedAt        time.Time `json:"generated_at"`       // 生成时间
	TokensUsed         int    `json:"tokens_used"`          // 消耗的token数
}

// DischargeOrders 出院医嘱
type DischargeOrders struct {
	Medications  string `json:"medications"`   // 药物治疗
	Diet         string `json:"diet"`          // 饮食指导
	Activity     string `json:"activity"`      // 活动指导
	FollowUp     string `json:"follow_up"`     // 复诊安排
	Precautions  string `json:"precautions"`   // 注意事项
}

// QualityControlRequest 病历质控检查请求
type QualityControlRequest struct {
	RecordID           string `json:"record_id"`            // 病历ID
	ChiefComplaint     string `json:"chief_complaint"`      // 主诉
	PresentIllness     string `json:"present_illness"`      // 现病史
	PastHistory        string `json:"past_history"`         // 既往史
	PhysicalExam       string `json:"physical_exam"`        // 体格检查
	Diagnosis          string `json:"diagnosis"`            // 诊断
	TreatmentPlan      string `json:"treatment_plan"`       // 治疗计划
	DoctorSignature    bool   `json:"doctor_signature"`     // 医生签名
	RecordTime         *time.Time `json:"record_time"`      // 病历时间
	PatientConsent     bool   `json:"patient_consent"`      // 患者知情同意
}

// QualityControlResult 病历质控检查结果
type QualityControlResult struct {
	OverallScore int              `json:"overall_score"` // 总评分(0-100)
	Passed       bool             `json:"passed"`        // 是否通过
	Issues       []QualityIssue   `json:"issues"`        // 问题列表
	Summary      string           `json:"summary"`       // 总体评价
	CheckedAt    time.Time        `json:"checked_at"`    // 检查时间
	TokensUsed   int              `json:"tokens_used"`   // 消耗的token数
}

// QualityIssue 质量问题
type QualityIssue struct {
	Severity    string `json:"severity"`    // critical/major/minor
	Category    string `json:"category"`    // completeness/standardization/logic/compliance
	Field       string `json:"field"`       // 问题字段
	Description string `json:"description"` // 问题描述
	Suggestion  string `json:"suggestion"`  // 修改建议
}

// AIGenerationResult 通用AI生成结果
type AIGenerationResult struct {
	Success    bool        `json:"success"`     // 是否成功
	Data       interface{} `json:"data"`        // 生成数据
	Error      string      `json:"error"`       // 错误信息
	TokensUsed int         `json:"tokens_used"` // 消耗的token数
	Duration   int64       `json:"duration_ms"` // 耗时(毫秒)
}
