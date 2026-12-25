package handler

import (
	"time"

	"github.com/gin-gonic/gin"
	"handoff-med-sys/internal/application/ai"
	"handoff-med-sys/pkg/response"
)

// AIHandler AI相关HTTP处理器
type AIHandler struct {
	aiService *ai.Service
}

// NewAIHandler 创建AI处理器
func NewAIHandler(aiService *ai.Service) *AIHandler {
	return &AIHandler{
		aiService: aiService,
	}
}

// GenerateDraftRequest 生成病历草稿请求
type GenerateDraftRequest struct {
	PatientID          string            `json:"patient_id" binding:"required"`
	PatientName        string            `json:"patient_name" binding:"required"`
	Gender             string            `json:"gender" binding:"required"`
	Age                int               `json:"age" binding:"required,min=0,max=150"`
	SymptomDescription string            `json:"symptom_description" binding:"required"`
	ExaminationResults string            `json:"examination_results"`
	MedicalHistory     string            `json:"medical_history"`
	Allergies          string            `json:"allergies"`
	AdditionalInfo     map[string]string `json:"additional_info"`
}

// GenerateDraft 生成病历草稿
// @Summary 生成病历草稿
// @Description 根据症状描述等信息，使用AI生成病历草稿
// @Tags AI
// @Accept json
// @Produce json
// @Param request body GenerateDraftRequest true "生成请求"
// @Success 200 {object} response.Response{data=ai.MedicalRecordDraft}
// @Router /api/v1/ai/draft [post]
func (h *AIHandler) GenerateDraft(c *gin.Context) {
	var req GenerateDraftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, []string{err.Error()})
		return
	}

	startTime := time.Now()

	// 调用AI服务
	draft, err := h.aiService.GenerateMedicalRecordDraft(c.Request.Context(), &ai.MedicalRecordDraftRequest{
		PatientID:          req.PatientID,
		PatientName:        req.PatientName,
		Gender:             req.Gender,
		Age:                req.Age,
		SymptomDescription: req.SymptomDescription,
		ExaminationResults: req.ExaminationResults,
		MedicalHistory:     req.MedicalHistory,
		Allergies:          req.Allergies,
		AdditionalInfo:     req.AdditionalInfo,
	})

	if err != nil {
		response.BadRequest(c, "病历草稿生成失败: "+err.Error())
		return
	}

	response.Data(c, gin.H{
		"draft":       draft,
		"duration_ms": time.Since(startTime).Milliseconds(),
	})
}

// GenerateDischargeSummaryRequest 生成出院小结请求
type GenerateDischargeSummaryRequest struct {
	PatientID          string    `json:"patient_id" binding:"required"`
	PatientName        string    `json:"patient_name" binding:"required"`
	Gender             string    `json:"gender" binding:"required"`
	Age                int       `json:"age" binding:"required,min=0,max=150"`
	AdmissionDate      time.Time `json:"admission_date" binding:"required"`
	DischargeDate      time.Time `json:"discharge_date" binding:"required"`
	AdmissionDiagnosis string    `json:"admission_diagnosis" binding:"required"`
	Treatments         []string  `json:"treatments"`
	Surgeries          []string  `json:"surgeries"`
	Medications        []string  `json:"medications"`
	LabResults         string    `json:"lab_results"`
	ImagingResults     string    `json:"imaging_results"`
	CurrentCondition   string    `json:"current_condition"`
}

// GenerateDischargeSummary 生成出院小结
// @Summary 生成出院小结
// @Description 根据住院信息，使用AI生成出院小结
// @Tags AI
// @Accept json
// @Produce json
// @Param request body GenerateDischargeSummaryRequest true "生成请求"
// @Success 200 {object} response.Response{data=ai.DischargeSummary}
// @Router /api/v1/ai/discharge-summary [post]
func (h *AIHandler) GenerateDischargeSummary(c *gin.Context) {
	var req GenerateDischargeSummaryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, []string{err.Error()})
		return
	}

	startTime := time.Now()

	// 调用AI服务
	summary, err := h.aiService.GenerateDischargeSummary(c.Request.Context(), &ai.DischargeSummaryRequest{
		PatientID:          req.PatientID,
		PatientName:        req.PatientName,
		Gender:             req.Gender,
		Age:                req.Age,
		AdmissionDate:      req.AdmissionDate,
		DischargeDate:      req.DischargeDate,
		AdmissionDiagnosis: req.AdmissionDiagnosis,
		Treatments:         req.Treatments,
		Surgeries:          req.Surgeries,
		Medications:        req.Medications,
		LabResults:         req.LabResults,
		ImagingResults:     req.ImagingResults,
		CurrentCondition:   req.CurrentCondition,
	})

	if err != nil {
		response.BadRequest(c, "出院小结生成失败: "+err.Error())
		return
	}

	response.Data(c, gin.H{
		"summary":     summary,
		"duration_ms": time.Since(startTime).Milliseconds(),
	})
}

// QualityCheckRequest 病历质控检查请求
type QualityCheckRequest struct {
	RecordID        string     `json:"record_id" binding:"required"`
	ChiefComplaint  string     `json:"chief_complaint"`
	PresentIllness  string     `json:"present_illness"`
	PastHistory     string     `json:"past_history"`
	PhysicalExam    string     `json:"physical_exam"`
	Diagnosis       string     `json:"diagnosis"`
	TreatmentPlan   string     `json:"treatment_plan"`
	DoctorSignature bool       `json:"doctor_signature"`
	RecordTime      *time.Time `json:"record_time"`
	PatientConsent  bool       `json:"patient_consent"`
}

// CheckQuality 病历质控检查
// @Summary 病历质控检查
// @Description 使用AI对病历进行质量检查
// @Tags AI
// @Accept json
// @Produce json
// @Param request body QualityCheckRequest true "检查请求"
// @Success 200 {object} response.Response{data=ai.QualityControlResult}
// @Router /api/v1/ai/quality-check [post]
func (h *AIHandler) CheckQuality(c *gin.Context) {
	var req QualityCheckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, []string{err.Error()})
		return
	}

	startTime := time.Now()

	// 调用AI服务
	result, err := h.aiService.CheckQuality(c.Request.Context(), &ai.QualityControlRequest{
		RecordID:        req.RecordID,
		ChiefComplaint:  req.ChiefComplaint,
		PresentIllness:  req.PresentIllness,
		PastHistory:     req.PastHistory,
		PhysicalExam:    req.PhysicalExam,
		Diagnosis:       req.Diagnosis,
		TreatmentPlan:   req.TreatmentPlan,
		DoctorSignature: req.DoctorSignature,
		RecordTime:      req.RecordTime,
		PatientConsent:  req.PatientConsent,
	})

	if err != nil {
		response.BadRequest(c, "病历质控检查失败: "+err.Error())
		return
	}

	response.Data(c, gin.H{
		"result":      result,
		"duration_ms": time.Since(startTime).Milliseconds(),
	})
}
