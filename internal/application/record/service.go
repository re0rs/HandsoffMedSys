package record

import (
	"context"
	"time"

	"github.com/google/uuid"

	"handoff-med-sys/internal/domain/entity"
	"handoff-med-sys/internal/domain/repository"
	"handoff-med-sys/pkg/errors"
	"handoff-med-sys/pkg/logger"
)

// Service 病历服务
type Service struct {
	recordRepo  repository.MedicalRecordRepository
	patientRepo repository.PatientRepository
	log         logger.Logger
}

// NewService 创建病历服务
func NewService(
	recordRepo repository.MedicalRecordRepository,
	patientRepo repository.PatientRepository,
	log logger.Logger,
) *Service {
	return &Service{
		recordRepo:  recordRepo,
		patientRepo: patientRepo,
		log:         log,
	}
}

// CreateRequest 创建病历请求
type CreateRequest struct {
	PatientID        uuid.UUID         `json:"patient_id" binding:"required"`
	DepartmentID     uuid.UUID         `json:"department_id" binding:"required"`
	VisitType        entity.VisitType  `json:"visit_type" binding:"required"`
	VisitTime        time.Time         `json:"visit_time" binding:"required"`
	ChiefComplaint   string            `json:"chief_complaint"`
	PresentIllness   string            `json:"present_illness"`
	PastHistory      string            `json:"past_history"`
	PersonalHistory  string            `json:"personal_history"`
	FamilyHistory    string            `json:"family_history"`
	AllergyHistory   string            `json:"allergy_history"`
	PhysicalExam     string            `json:"physical_exam"`
	AuxiliaryExam    string            `json:"auxiliary_exam"`
	PrimaryDiagnosis string            `json:"primary_diagnosis"`
	TreatmentPlan    string            `json:"treatment_plan"`
	DoctorAdvice     string            `json:"doctor_advice"`
}

// UpdateRequest 更新病历请求
type UpdateRequest struct {
	ChiefComplaint   *string `json:"chief_complaint"`
	PresentIllness   *string `json:"present_illness"`
	PastHistory      *string `json:"past_history"`
	PersonalHistory  *string `json:"personal_history"`
	FamilyHistory    *string `json:"family_history"`
	AllergyHistory   *string `json:"allergy_history"`
	PhysicalExam     *string `json:"physical_exam"`
	AuxiliaryExam    *string `json:"auxiliary_exam"`
	PrimaryDiagnosis *string `json:"primary_diagnosis"`
	TreatmentPlan    *string `json:"treatment_plan"`
	DoctorAdvice     *string `json:"doctor_advice"`
}

// RecordDTO 病历响应
type RecordDTO struct {
	ID               uuid.UUID            `json:"id"`
	RecordNo         string               `json:"record_no"`
	PatientID        uuid.UUID            `json:"patient_id"`
	Patient          *PatientBrief        `json:"patient,omitempty"`
	DoctorID         uuid.UUID            `json:"doctor_id"`
	Doctor           *DoctorBrief         `json:"doctor,omitempty"`
	DepartmentID     uuid.UUID            `json:"department_id"`
	Department       *DepartmentBrief     `json:"department,omitempty"`
	VisitType        entity.VisitType     `json:"visit_type"`
	VisitTime        time.Time            `json:"visit_time"`
	ChiefComplaint   string               `json:"chief_complaint"`
	PresentIllness   string               `json:"present_illness"`
	PastHistory      string               `json:"past_history"`
	PersonalHistory  string               `json:"personal_history"`
	FamilyHistory    string               `json:"family_history"`
	AllergyHistory   string               `json:"allergy_history"`
	PhysicalExam     string               `json:"physical_exam"`
	AuxiliaryExam    string               `json:"auxiliary_exam"`
	PrimaryDiagnosis string               `json:"primary_diagnosis"`
	TreatmentPlan    string               `json:"treatment_plan"`
	DoctorAdvice     string               `json:"doctor_advice"`
	AIGeneratedDraft string               `json:"ai_generated_draft,omitempty"`
	AIConfidence     float64              `json:"ai_confidence,omitempty"`
	AISuggestions    []string             `json:"ai_suggestions,omitempty"`
	Status           entity.RecordStatus  `json:"status"`
	ReviewedBy       *uuid.UUID           `json:"reviewed_by,omitempty"`
	ReviewedAt       *time.Time           `json:"reviewed_at,omitempty"`
	ReviewComments   string               `json:"review_comments,omitempty"`
	QualityScore     *int                 `json:"quality_score,omitempty"`
	QualityIssues    []entity.QualityIssue `json:"quality_issues,omitempty"`
	CreatedAt        time.Time            `json:"created_at"`
	UpdatedAt        time.Time            `json:"updated_at"`
}

// PatientBrief 患者简要信息
type PatientBrief struct {
	ID        uuid.UUID     `json:"id"`
	PatientNo string        `json:"patient_no"`
	Name      string        `json:"name"`
	Gender    entity.Gender `json:"gender"`
	Age       int           `json:"age"`
}

// DoctorBrief 医生简要信息
type DoctorBrief struct {
	ID         uuid.UUID         `json:"id"`
	EmployeeNo string            `json:"employee_no"`
	Name       string            `json:"name"`
	Title      entity.DoctorTitle `json:"title"`
}

// DepartmentBrief 科室简要信息
type DepartmentBrief struct {
	ID   uuid.UUID `json:"id"`
	Code string    `json:"code"`
	Name string    `json:"name"`
}

// Create 创建病历
func (s *Service) Create(ctx context.Context, doctorID uuid.UUID, req *CreateRequest) (*RecordDTO, error) {
	// 检查患者是否存在
	patient, err := s.patientRepo.FindByID(ctx, req.PatientID)
	if err != nil {
		return nil, err
	}

	// 生成病历号
	recordNo, err := s.recordRepo.GenerateRecordNo(ctx)
	if err != nil {
		return nil, err
	}

	record := &entity.MedicalRecord{
		RecordNo:         recordNo,
		PatientID:        req.PatientID,
		DoctorID:         doctorID,
		DepartmentID:     req.DepartmentID,
		VisitType:        req.VisitType,
		VisitTime:        req.VisitTime,
		ChiefComplaint:   req.ChiefComplaint,
		PresentIllness:   req.PresentIllness,
		PastHistory:      req.PastHistory,
		PersonalHistory:  req.PersonalHistory,
		FamilyHistory:    req.FamilyHistory,
		AllergyHistory:   req.AllergyHistory,
		PhysicalExam:     req.PhysicalExam,
		AuxiliaryExam:    req.AuxiliaryExam,
		PrimaryDiagnosis: req.PrimaryDiagnosis,
		TreatmentPlan:    req.TreatmentPlan,
		DoctorAdvice:     req.DoctorAdvice,
		Status:           entity.RecordStatusDraft,
	}

	// 自动填充过敏史
	if record.AllergyHistory == "" && len(patient.Allergies) > 0 {
		record.AllergyHistory = formatAllergies(patient.Allergies)
	}

	if err := s.recordRepo.Create(ctx, record); err != nil {
		return nil, err
	}

	s.log.Info("Medical record created",
		"record_id", record.ID,
		"record_no", record.RecordNo,
		"patient_id", record.PatientID,
		"doctor_id", record.DoctorID,
	)

	return s.toDTO(record), nil
}

// Update 更新病历
func (s *Service) Update(ctx context.Context, id uuid.UUID, req *UpdateRequest) (*RecordDTO, error) {
	record, err := s.recordRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 检查是否可编辑
	if !record.CanEdit() {
		return nil, errors.NewWithStatus("RECORD_NOT_EDITABLE", "病历不可编辑", 422)
	}

	// 更新字段
	if req.ChiefComplaint != nil {
		record.ChiefComplaint = *req.ChiefComplaint
	}
	if req.PresentIllness != nil {
		record.PresentIllness = *req.PresentIllness
	}
	if req.PastHistory != nil {
		record.PastHistory = *req.PastHistory
	}
	if req.PersonalHistory != nil {
		record.PersonalHistory = *req.PersonalHistory
	}
	if req.FamilyHistory != nil {
		record.FamilyHistory = *req.FamilyHistory
	}
	if req.AllergyHistory != nil {
		record.AllergyHistory = *req.AllergyHistory
	}
	if req.PhysicalExam != nil {
		record.PhysicalExam = *req.PhysicalExam
	}
	if req.AuxiliaryExam != nil {
		record.AuxiliaryExam = *req.AuxiliaryExam
	}
	if req.PrimaryDiagnosis != nil {
		record.PrimaryDiagnosis = *req.PrimaryDiagnosis
	}
	if req.TreatmentPlan != nil {
		record.TreatmentPlan = *req.TreatmentPlan
	}
	if req.DoctorAdvice != nil {
		record.DoctorAdvice = *req.DoctorAdvice
	}

	if err := s.recordRepo.Update(ctx, record); err != nil {
		return nil, err
	}

	s.log.Info("Medical record updated", "record_id", id)

	return s.toDTO(record), nil
}

// Delete 删除病历
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	record, err := s.recordRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	// 只能删除草稿状态的病历
	if !record.IsDraft() {
		return errors.NewWithStatus("CANNOT_DELETE_RECORD", "只能删除草稿状态的病历", 422)
	}

	if err := s.recordRepo.Delete(ctx, id); err != nil {
		return err
	}

	s.log.Info("Medical record deleted", "record_id", id)
	return nil
}

// GetByID 获取病历详情
func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*RecordDTO, error) {
	record, err := s.recordRepo.FindByIDWithDetails(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.toDetailDTO(record), nil
}

// ListRequest 列表查询请求
type ListRequest struct {
	PatientID    *uuid.UUID          `form:"patient_id"`
	DoctorID     *uuid.UUID          `form:"doctor_id"`
	DepartmentID *uuid.UUID          `form:"department_id"`
	VisitType    *entity.VisitType   `form:"visit_type"`
	Status       *entity.RecordStatus `form:"status"`
	Keyword      string              `form:"keyword"`
	StartDate    *time.Time          `form:"start_date"`
	EndDate      *time.Time          `form:"end_date"`
	Page         int                 `form:"page,default=1"`
	Limit        int                 `form:"limit,default=20"`
}

// ListResponse 列表响应
type ListResponse struct {
	Items []*RecordDTO `json:"items"`
	Total int64        `json:"total"`
	Page  int          `json:"page"`
	Limit int          `json:"limit"`
}

// List 分页查询
func (s *Service) List(ctx context.Context, req *ListRequest) (*ListResponse, error) {
	filter := &repository.RecordFilter{
		PatientID:    req.PatientID,
		DoctorID:     req.DoctorID,
		DepartmentID: req.DepartmentID,
		VisitType:    req.VisitType,
		Status:       req.Status,
		Keyword:      req.Keyword,
		StartDate:    req.StartDate,
		EndDate:      req.EndDate,
		Page:         req.Page,
		Limit:        req.Limit,
	}

	records, total, err := s.recordRepo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	items := make([]*RecordDTO, len(records))
	for i, r := range records {
		items[i] = s.toDTO(&r)
	}

	return &ListResponse{
		Items: items,
		Total: total,
		Page:  req.Page,
		Limit: req.Limit,
	}, nil
}

// SubmitForReview 提交审核
func (s *Service) SubmitForReview(ctx context.Context, id uuid.UUID) error {
	record, err := s.recordRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if !record.IsDraft() && record.Status != entity.RecordStatusRejected {
		return errors.NewWithStatus("INVALID_STATUS", "只能提交草稿或退回状态的病历", 422)
	}

	record.SubmitForReview()
	if err := s.recordRepo.Update(ctx, record); err != nil {
		return err
	}

	s.log.Info("Medical record submitted for review", "record_id", id)
	return nil
}

// ReviewRequest 审核请求
type ReviewRequest struct {
	Action   string `json:"action" binding:"required,oneof=approve reject"` // approve 或 reject
	Comments string `json:"comments"`
}

// Review 审核病历
func (s *Service) Review(ctx context.Context, id uuid.UUID, reviewerID uuid.UUID, req *ReviewRequest) error {
	record, err := s.recordRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if !record.CanReview() {
		return errors.NewWithStatus("CANNOT_REVIEW", "病历不在待审核状态", 422)
	}

	if req.Action == "approve" {
		record.Approve(reviewerID, req.Comments)
	} else {
		if req.Comments == "" {
			return errors.NewWithStatus("COMMENTS_REQUIRED", "退回时必须填写意见", 400)
		}
		record.Reject(reviewerID, req.Comments)
	}

	if err := s.recordRepo.Update(ctx, record); err != nil {
		return err
	}

	s.log.Info("Medical record reviewed",
		"record_id", id,
		"action", req.Action,
		"reviewer_id", reviewerID,
	)
	return nil
}

// toDTO 转换为 DTO
func (s *Service) toDTO(r *entity.MedicalRecord) *RecordDTO {
	dto := &RecordDTO{
		ID:               r.ID,
		RecordNo:         r.RecordNo,
		PatientID:        r.PatientID,
		DoctorID:         r.DoctorID,
		DepartmentID:     r.DepartmentID,
		VisitType:        r.VisitType,
		VisitTime:        r.VisitTime,
		ChiefComplaint:   r.ChiefComplaint,
		PresentIllness:   r.PresentIllness,
		PrimaryDiagnosis: r.PrimaryDiagnosis,
		Status:           r.Status,
		ReviewedBy:       r.ReviewedBy,
		ReviewedAt:       r.ReviewedAt,
		ReviewComments:   r.ReviewComments,
		QualityScore:     r.QualityScore,
		CreatedAt:        r.CreatedAt,
		UpdatedAt:        r.UpdatedAt,
	}

	if r.Patient != nil {
		dto.Patient = &PatientBrief{
			ID:        r.Patient.ID,
			PatientNo: r.Patient.PatientNo,
			Name:      r.Patient.Name,
			Gender:    r.Patient.Gender,
			Age:       r.Patient.Age(),
		}
	}

	if r.Doctor != nil {
		dto.Doctor = &DoctorBrief{
			ID:         r.Doctor.ID,
			EmployeeNo: r.Doctor.EmployeeNo,
			Name:       r.Doctor.Name,
			Title:      r.Doctor.Title,
		}
	}

	if r.Department != nil {
		dto.Department = &DepartmentBrief{
			ID:   r.Department.ID,
			Code: r.Department.Code,
			Name: r.Department.Name,
		}
	}

	return dto
}

// toDetailDTO 转换为详情 DTO
func (s *Service) toDetailDTO(r *entity.MedicalRecord) *RecordDTO {
	dto := s.toDTO(r)
	dto.PastHistory = r.PastHistory
	dto.PersonalHistory = r.PersonalHistory
	dto.FamilyHistory = r.FamilyHistory
	dto.AllergyHistory = r.AllergyHistory
	dto.PhysicalExam = r.PhysicalExam
	dto.AuxiliaryExam = r.AuxiliaryExam
	dto.TreatmentPlan = r.TreatmentPlan
	dto.DoctorAdvice = r.DoctorAdvice
	dto.AIGeneratedDraft = r.AIGeneratedDraft
	dto.AIConfidence = r.AIConfidence
	dto.AISuggestions = r.AISuggestions
	dto.QualityIssues = r.QualityIssues
	return dto
}

// formatAllergies 格式化过敏史
func formatAllergies(allergies []string) string {
	if len(allergies) == 0 {
		return "无"
	}
	result := ""
	for i, a := range allergies {
		if i > 0 {
			result += "、"
		}
		result += a
	}
	return result + " 过敏"
}
