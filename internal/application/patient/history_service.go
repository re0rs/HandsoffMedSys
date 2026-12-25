package patient

import (
	"context"
	"sort"
	"time"

	"github.com/google/uuid"

	"handoff-med-sys/internal/domain/entity"
	"handoff-med-sys/internal/domain/repository"
	"handoff-med-sys/pkg/errors"
	"handoff-med-sys/pkg/logger"
)

// HistoryService 患者病史服务
type HistoryService struct {
	patientRepo  repository.PatientRepository
	recordRepo   repository.MedicalRecordRepository
	log          logger.Logger
}

// NewHistoryService 创建患者病史服务
func NewHistoryService(
	patientRepo repository.PatientRepository,
	recordRepo repository.MedicalRecordRepository,
	log logger.Logger,
) *HistoryService {
	return &HistoryService{
		patientRepo: patientRepo,
		recordRepo:  recordRepo,
		log:         log,
	}
}

// HistoryRequest 病史查询请求
type HistoryRequest struct {
	StartDate *time.Time `form:"start_date"`
	EndDate   *time.Time `form:"end_date"`
	Category  string     `form:"category"` // all, diagnosis, examination, prescription
	Limit     int        `form:"limit,default=50"`
}

// PatientHistory 患者病史响应
type PatientHistory struct {
	Patient       *PatientDTO          `json:"patient"`
	Summary       *HistorySummary      `json:"summary"`
	Timeline      []*TimelineItem      `json:"timeline"`
	Allergies     []string             `json:"allergies"`
	ChronicDiseases []string           `json:"chronic_diseases"`
	MedicalHistory []string            `json:"medical_history"`
	FamilyHistory []string             `json:"family_history"`
}

// HistorySummary 病史摘要
type HistorySummary struct {
	TotalVisits       int    `json:"total_visits"`
	LastVisitDate     *time.Time `json:"last_visit_date"`
	LastVisitDiagnosis string `json:"last_visit_diagnosis"`
	TotalDiagnoses    int    `json:"total_diagnoses"`
	TotalExaminations int    `json:"total_examinations"`
	TotalPrescriptions int   `json:"total_prescriptions"`
}

// TimelineItem 时间线条目
type TimelineItem struct {
	ID          uuid.UUID     `json:"id"`
	Date        time.Time     `json:"date"`
	Type        string        `json:"type"` // visit, diagnosis, examination, prescription
	Title       string        `json:"title"`
	Description string        `json:"description"`
	Department  string        `json:"department,omitempty"`
	Doctor      string        `json:"doctor,omitempty"`
	IsAbnormal  bool          `json:"is_abnormal,omitempty"`
	Details     interface{}   `json:"details,omitempty"`
}

// GetPatientHistory 获取患者完整病史
func (s *HistoryService) GetPatientHistory(ctx context.Context, patientID uuid.UUID, req *HistoryRequest) (*PatientHistory, error) {
	// 获取患者信息
	patient, err := s.patientRepo.FindByID(ctx, patientID)
	if err != nil {
		return nil, err
	}

	// 获取就诊记录
	records, err := s.recordRepo.FindByPatientID(ctx, patientID, req.Limit)
	if err != nil {
		return nil, err
	}

	// 构建时间线
	timeline := s.buildTimeline(records, req)

	// 统计摘要
	summary := s.buildSummary(records)

	// 提取慢性病
	chronicDiseases := s.extractChronicDiseases(records)

	history := &PatientHistory{
		Patient:         s.patientToDTO(patient),
		Summary:         summary,
		Timeline:        timeline,
		Allergies:       patient.Allergies,
		ChronicDiseases: chronicDiseases,
		MedicalHistory:  patient.MedicalHistory,
		FamilyHistory:   patient.FamilyHistory,
	}

	return history, nil
}

// buildTimeline 构建时间线
func (s *HistoryService) buildTimeline(records []entity.MedicalRecord, req *HistoryRequest) []*TimelineItem {
	var items []*TimelineItem

	for _, record := range records {
		// 时间过滤
		if req.StartDate != nil && record.VisitTime.Before(*req.StartDate) {
			continue
		}
		if req.EndDate != nil && record.VisitTime.After(*req.EndDate) {
			continue
		}

		// 添加就诊记录
		if req.Category == "" || req.Category == "all" || req.Category == "visit" {
			visitItem := &TimelineItem{
				ID:          record.ID,
				Date:        record.VisitTime,
				Type:        "visit",
				Title:       s.getVisitTypeName(record.VisitType) + "就诊",
				Description: record.ChiefComplaint,
				Details: map[string]interface{}{
					"record_no":         record.RecordNo,
					"visit_type":        record.VisitType,
					"chief_complaint":   record.ChiefComplaint,
					"primary_diagnosis": record.PrimaryDiagnosis,
				},
			}
			if record.Doctor != nil {
				visitItem.Doctor = record.Doctor.Name
			}
			if record.Department != nil {
				visitItem.Department = record.Department.Name
			}
			items = append(items, visitItem)
		}

		// 添加诊断
		if (req.Category == "" || req.Category == "all" || req.Category == "diagnosis") && len(record.Diagnoses) > 0 {
			for _, d := range record.Diagnoses {
				diagItem := &TimelineItem{
					ID:          d.ID,
					Date:        d.CreatedAt,
					Type:        "diagnosis",
					Title:       d.DiagnosisName,
					Description: s.getDiagnosisTypeName(d.DiagnosisType),
					Details: map[string]interface{}{
						"icd_code":       d.ICDCode,
						"diagnosis_type": d.DiagnosisType,
						"is_primary":     d.IsPrimary,
						"is_confirmed":   d.IsConfirmed,
					},
				}
				items = append(items, diagItem)
			}
		}

		// 添加检查
		if (req.Category == "" || req.Category == "all" || req.Category == "examination") && len(record.Examinations) > 0 {
			for _, e := range record.Examinations {
				examItem := &TimelineItem{
					ID:          e.ID,
					Date:        e.CreatedAt,
					Type:        "examination",
					Title:       e.ExamName,
					Description: e.Conclusion,
					IsAbnormal:  e.IsAbnormal,
					Details: map[string]interface{}{
						"exam_type":  e.ExamType,
						"result":     e.Result,
						"conclusion": e.Conclusion,
					},
				}
				if e.ExamTime != nil {
					examItem.Date = *e.ExamTime
				}
				items = append(items, examItem)
			}
		}

		// 添加处方
		if (req.Category == "" || req.Category == "all" || req.Category == "prescription") && len(record.Prescriptions) > 0 {
			for _, p := range record.Prescriptions {
				// 获取药品名称列表
				medicines := make([]string, len(p.Items))
				for i, item := range p.Items {
					medicines[i] = item.MedicineName
				}

				prescItem := &TimelineItem{
					ID:          p.ID,
					Date:        p.CreatedAt,
					Type:        "prescription",
					Title:       s.getPrescriptionTypeName(p.Type) + "处方",
					Description: joinStrings(medicines, 3),
					Details: map[string]interface{}{
						"prescription_no": p.PrescriptionNo,
						"type":            p.Type,
						"medicines":       medicines,
						"total_amount":    p.TotalAmount,
					},
				}
				items = append(items, prescItem)
			}
		}
	}

	// 按时间倒序排序
	sort.Slice(items, func(i, j int) bool {
		return items[i].Date.After(items[j].Date)
	})

	return items
}

// buildSummary 构建摘要
func (s *HistoryService) buildSummary(records []entity.MedicalRecord) *HistorySummary {
	summary := &HistorySummary{
		TotalVisits: len(records),
	}

	if len(records) > 0 {
		// 最近一次就诊
		latest := records[0]
		summary.LastVisitDate = &latest.VisitTime
		summary.LastVisitDiagnosis = latest.PrimaryDiagnosis

		// 统计
		for _, r := range records {
			summary.TotalDiagnoses += len(r.Diagnoses)
			summary.TotalExaminations += len(r.Examinations)
			summary.TotalPrescriptions += len(r.Prescriptions)
		}
	}

	return summary
}

// extractChronicDiseases 提取慢性病
func (s *HistoryService) extractChronicDiseases(records []entity.MedicalRecord) []string {
	chronicKeywords := []string{"高血压", "糖尿病", "冠心病", "慢性", "长期"}
	diseaseMap := make(map[string]bool)

	for _, r := range records {
		for _, d := range r.Diagnoses {
			for _, keyword := range chronicKeywords {
				if containsKeyword(d.DiagnosisName, keyword) {
					diseaseMap[d.DiagnosisName] = true
					break
				}
			}
		}
	}

	diseases := make([]string, 0, len(diseaseMap))
	for d := range diseaseMap {
		diseases = append(diseases, d)
	}
	return diseases
}

func (s *HistoryService) patientToDTO(p *entity.Patient) *PatientDTO {
	return &PatientDTO{
		ID:         p.ID,
		PatientNo:  p.PatientNo,
		Name:       p.Name,
		Gender:     p.Gender,
		BirthDate:  p.BirthDate,
		Age:        p.Age(),
		Phone:      p.Phone,
		BloodType:  p.BloodType,
		Allergies:  p.Allergies,
		Status:     p.Status,
	}
}

func (s *HistoryService) getVisitTypeName(t entity.VisitType) string {
	switch t {
	case entity.VisitTypeOutpatient:
		return "门诊"
	case entity.VisitTypeInpatient:
		return "住院"
	case entity.VisitTypeEmergency:
		return "急诊"
	case entity.VisitTypeRevisit:
		return "复诊"
	default:
		return "普通"
	}
}

func (s *HistoryService) getDiagnosisTypeName(t entity.DiagnosisType) string {
	switch t {
	case entity.DiagnosisTypePreliminary:
		return "初步诊断"
	case entity.DiagnosisTypeConfirmed:
		return "确定诊断"
	case entity.DiagnosisTypeAdmission:
		return "入院诊断"
	case entity.DiagnosisTypeDischarge:
		return "出院诊断"
	default:
		return "诊断"
	}
}

func (s *HistoryService) getPrescriptionTypeName(t entity.PrescriptionType) string {
	switch t {
	case entity.PrescriptionTypeWestern:
		return "西药"
	case entity.PrescriptionTypeChinese:
		return "中药"
	case entity.PrescriptionTypeHerb:
		return "草药"
	case entity.PrescriptionTypeExternal:
		return "外用"
	default:
		return "普通"
	}
}

// 辅助函数
func containsKeyword(s string, keyword string) bool {
	return len(s) > 0 && len(keyword) > 0 && 
		(s == keyword || len(s) > len(keyword) && 
		(s[:len(keyword)] == keyword || s[len(s)-len(keyword):] == keyword))
}

func joinStrings(strs []string, max int) string {
	if len(strs) == 0 {
		return ""
	}
	result := ""
	for i, s := range strs {
		if i >= max {
			result += " 等" + string(rune('0'+len(strs))) + "种药品"
			break
		}
		if i > 0 {
			result += "、"
		}
		result += s
	}
	return result
}

// GetHistory 获取患者病史（给 PatientHandler 调用）
func (s *Service) GetHistory(ctx context.Context, patientID uuid.UUID, req *HistoryRequest) (*PatientHistory, error) {
	// 这里需要注入 HistoryService，简化起见直接返回错误
	return nil, errors.NewWithStatus("NOT_IMPLEMENTED", "请使用 HistoryService", 501)
}
