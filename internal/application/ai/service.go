package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"handoff-med-sys/pkg/llm"
)

// Service AI服务
type Service struct {
	llmClient llm.Client
}

// NewService 创建AI服务
func NewService(llmClient llm.Client) *Service {
	return &Service{
		llmClient: llmClient,
	}
}

// GenerateMedicalRecordDraft 生成病历草稿
func (s *Service) GenerateMedicalRecordDraft(ctx context.Context, req *MedicalRecordDraftRequest) (*MedicalRecordDraft, error) {
	// 构建用户提示
	userPrompt := s.buildDraftUserPrompt(req)

	// 调用LLM
	chatReq := &llm.ChatRequest{
		Messages: []llm.Message{
			{Role: llm.RoleSystem, Content: MedicalRecordDraftSystemPrompt},
			{Role: llm.RoleUser, Content: userPrompt},
		},
		Temperature: 0.3, // 低温度以保持一致性
		MaxTokens:   4096,
	}

	resp, err := s.llmClient.Chat(ctx, chatReq)
	if err != nil {
		return nil, fmt.Errorf("LLM调用失败: %w", err)
	}

	// 解析响应
	draft, err := s.parseDraftResponse(resp.Content)
	if err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	draft.GeneratedAt = time.Now()
	draft.TokensUsed = resp.Usage.TotalTokens

	return draft, nil
}

// buildDraftUserPrompt 构建病历草稿的用户提示
func (s *Service) buildDraftUserPrompt(req *MedicalRecordDraftRequest) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("患者基本信息：\n"))
	sb.WriteString(fmt.Sprintf("- 姓名：%s\n", req.PatientName))
	sb.WriteString(fmt.Sprintf("- 性别：%s\n", req.Gender))
	sb.WriteString(fmt.Sprintf("- 年龄：%d岁\n", req.Age))
	sb.WriteString("\n")

	sb.WriteString(fmt.Sprintf("主要症状描述：\n%s\n\n", req.SymptomDescription))

	if req.ExaminationResults != "" {
		sb.WriteString(fmt.Sprintf("检查结果：\n%s\n\n", req.ExaminationResults))
	}

	if req.MedicalHistory != "" {
		sb.WriteString(fmt.Sprintf("既往病史：\n%s\n\n", req.MedicalHistory))
	}

	if req.Allergies != "" {
		sb.WriteString(fmt.Sprintf("过敏史：\n%s\n\n", req.Allergies))
	}

	if len(req.AdditionalInfo) > 0 {
		sb.WriteString("其他信息：\n")
		for k, v := range req.AdditionalInfo {
			sb.WriteString(fmt.Sprintf("- %s：%s\n", k, v))
		}
	}

	sb.WriteString("\n请根据以上信息生成规范的病历草稿。")

	return sb.String()
}

// parseDraftResponse 解析病历草稿响应
func (s *Service) parseDraftResponse(content string) (*MedicalRecordDraft, error) {
	// 提取JSON内容
	jsonContent := extractJSON(content)

	var draft MedicalRecordDraft
	if err := json.Unmarshal([]byte(jsonContent), &draft); err != nil {
		return nil, fmt.Errorf("JSON解析失败: %w, 内容: %s", err, jsonContent)
	}

	return &draft, nil
}

// GenerateDischargeSummary 生成出院小结
func (s *Service) GenerateDischargeSummary(ctx context.Context, req *DischargeSummaryRequest) (*DischargeSummary, error) {
	// 构建用户提示
	userPrompt := s.buildDischargeUserPrompt(req)

	// 调用LLM
	chatReq := &llm.ChatRequest{
		Messages: []llm.Message{
			{Role: llm.RoleSystem, Content: DischargeSummarySystemPrompt},
			{Role: llm.RoleUser, Content: userPrompt},
		},
		Temperature: 0.3,
		MaxTokens:   4096,
	}

	resp, err := s.llmClient.Chat(ctx, chatReq)
	if err != nil {
		return nil, fmt.Errorf("LLM调用失败: %w", err)
	}

	// 解析响应
	summary, err := s.parseDischargeResponse(resp.Content)
	if err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	summary.GeneratedAt = time.Now()
	summary.TokensUsed = resp.Usage.TotalTokens

	return summary, nil
}

// buildDischargeUserPrompt 构建出院小结的用户提示
func (s *Service) buildDischargeUserPrompt(req *DischargeSummaryRequest) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("患者基本信息：\n"))
	sb.WriteString(fmt.Sprintf("- 姓名：%s\n", req.PatientName))
	sb.WriteString(fmt.Sprintf("- 性别：%s\n", req.Gender))
	sb.WriteString(fmt.Sprintf("- 年龄：%d岁\n", req.Age))
	sb.WriteString(fmt.Sprintf("- 入院日期：%s\n", req.AdmissionDate.Format("2006-01-02")))
	sb.WriteString(fmt.Sprintf("- 出院日期：%s\n", req.DischargeDate.Format("2006-01-02")))
	sb.WriteString("\n")

	sb.WriteString(fmt.Sprintf("入院诊断：\n%s\n\n", req.AdmissionDiagnosis))

	if len(req.Treatments) > 0 {
		sb.WriteString("治疗措施：\n")
		for _, t := range req.Treatments {
			sb.WriteString(fmt.Sprintf("- %s\n", t))
		}
		sb.WriteString("\n")
	}

	if len(req.Surgeries) > 0 {
		sb.WriteString("手术记录：\n")
		for _, s := range req.Surgeries {
			sb.WriteString(fmt.Sprintf("- %s\n", s))
		}
		sb.WriteString("\n")
	}

	if len(req.Medications) > 0 {
		sb.WriteString("用药记录：\n")
		for _, m := range req.Medications {
			sb.WriteString(fmt.Sprintf("- %s\n", m))
		}
		sb.WriteString("\n")
	}

	if req.LabResults != "" {
		sb.WriteString(fmt.Sprintf("检验结果：\n%s\n\n", req.LabResults))
	}

	if req.ImagingResults != "" {
		sb.WriteString(fmt.Sprintf("影像结果：\n%s\n\n", req.ImagingResults))
	}

	if req.CurrentCondition != "" {
		sb.WriteString(fmt.Sprintf("当前状况：\n%s\n\n", req.CurrentCondition))
	}

	sb.WriteString("请根据以上信息生成规范的出院小结。")

	return sb.String()
}

// parseDischargeResponse 解析出院小结响应
func (s *Service) parseDischargeResponse(content string) (*DischargeSummary, error) {
	jsonContent := extractJSON(content)

	var summary DischargeSummary
	if err := json.Unmarshal([]byte(jsonContent), &summary); err != nil {
		return nil, fmt.Errorf("JSON解析失败: %w, 内容: %s", err, jsonContent)
	}

	return &summary, nil
}

// CheckQuality 病历质控检查
func (s *Service) CheckQuality(ctx context.Context, req *QualityControlRequest) (*QualityControlResult, error) {
	// 构建用户提示
	userPrompt := s.buildQualityUserPrompt(req)

	// 调用LLM
	chatReq := &llm.ChatRequest{
		Messages: []llm.Message{
			{Role: llm.RoleSystem, Content: QualityControlSystemPrompt},
			{Role: llm.RoleUser, Content: userPrompt},
		},
		Temperature: 0.2, // 更低的温度以保持一致性
		MaxTokens:   4096,
	}

	resp, err := s.llmClient.Chat(ctx, chatReq)
	if err != nil {
		return nil, fmt.Errorf("LLM调用失败: %w", err)
	}

	// 解析响应
	result, err := s.parseQualityResponse(resp.Content)
	if err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	result.CheckedAt = time.Now()
	result.TokensUsed = resp.Usage.TotalTokens

	return result, nil
}

// buildQualityUserPrompt 构建质控检查的用户提示
func (s *Service) buildQualityUserPrompt(req *QualityControlRequest) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("病历ID：%s\n\n", req.RecordID))

	sb.WriteString("病历内容：\n")
	sb.WriteString(fmt.Sprintf("【主诉】\n%s\n\n", valueOrEmpty(req.ChiefComplaint)))
	sb.WriteString(fmt.Sprintf("【现病史】\n%s\n\n", valueOrEmpty(req.PresentIllness)))
	sb.WriteString(fmt.Sprintf("【既往史】\n%s\n\n", valueOrEmpty(req.PastHistory)))
	sb.WriteString(fmt.Sprintf("【体格检查】\n%s\n\n", valueOrEmpty(req.PhysicalExam)))
	sb.WriteString(fmt.Sprintf("【诊断】\n%s\n\n", valueOrEmpty(req.Diagnosis)))
	sb.WriteString(fmt.Sprintf("【治疗计划】\n%s\n\n", valueOrEmpty(req.TreatmentPlan)))

	sb.WriteString("其他信息：\n")
	sb.WriteString(fmt.Sprintf("- 医生签名：%v\n", req.DoctorSignature))
	sb.WriteString(fmt.Sprintf("- 患者知情同意：%v\n", req.PatientConsent))
	if req.RecordTime != nil {
		sb.WriteString(fmt.Sprintf("- 病历时间：%s\n", req.RecordTime.Format("2006-01-02 15:04:05")))
	} else {
		sb.WriteString("- 病历时间：未记录\n")
	}

	sb.WriteString("\n请对以上病历进行全面的质量检查。")

	return sb.String()
}

// parseQualityResponse 解析质控检查响应
func (s *Service) parseQualityResponse(content string) (*QualityControlResult, error) {
	jsonContent := extractJSON(content)

	var result QualityControlResult
	if err := json.Unmarshal([]byte(jsonContent), &result); err != nil {
		return nil, fmt.Errorf("JSON解析失败: %w, 内容: %s", err, jsonContent)
	}

	return &result, nil
}

// extractJSON 从文本中提取JSON内容
func extractJSON(content string) string {
	content = strings.TrimSpace(content)

	// 尝试找到JSON块
	start := strings.Index(content, "{")
	end := strings.LastIndex(content, "}")

	if start != -1 && end != -1 && end > start {
		return content[start : end+1]
	}

	// 尝试从markdown代码块中提取
	if strings.Contains(content, "```json") {
		start = strings.Index(content, "```json") + 7
		end = strings.Index(content[start:], "```")
		if end != -1 {
			return strings.TrimSpace(content[start : start+end])
		}
	}

	if strings.Contains(content, "```") {
		start = strings.Index(content, "```") + 3
		// 跳过可能的语言标识
		if idx := strings.Index(content[start:], "\n"); idx != -1 {
			start += idx + 1
		}
		end = strings.Index(content[start:], "```")
		if end != -1 {
			return strings.TrimSpace(content[start : start+end])
		}
	}

	return content
}

// valueOrEmpty 返回值或"（空）"
func valueOrEmpty(s string) string {
	if s == "" {
		return "（空）"
	}
	return s
}
