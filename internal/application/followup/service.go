package followup

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"handoff-med-sys/internal/domain/followup"
	"handoff-med-sys/pkg/logger"
)

// Service 复诊提醒服务
type Service struct {
	repo   followup.Repository
	logger logger.Logger
}

// NewService 创建复诊提醒服务
func NewService(repo followup.Repository, log logger.Logger) *Service {
	return &Service{
		repo:   repo,
		logger: log,
	}
}

// CreateFollowUpRequest 创建复诊提醒请求
type CreateFollowUpRequest struct {
	PatientID    uuid.UUID            `json:"patient_id"`
	DoctorID     uuid.UUID            `json:"doctor_id"`
	RecordID     uuid.UUID            `json:"record_id"`
	FollowUpDate time.Time            `json:"follow_up_date"`
	ReminderDate *time.Time           `json:"reminder_date"`
	ReminderType followup.ReminderType `json:"reminder_type"`
	Priority     followup.Priority    `json:"priority"`
	Reason       string               `json:"reason"`
	Instructions string               `json:"instructions"`
	Notes        string               `json:"notes"`
	CreatedBy    uuid.UUID            `json:"created_by"`
}

// Create 创建复诊提醒
func (s *Service) Create(ctx context.Context, req *CreateFollowUpRequest) (*followup.FollowUp, error) {
	// 验证复诊日期不能是过去
	today := time.Now().Truncate(24 * time.Hour)
	followUpDay := req.FollowUpDate.Truncate(24 * time.Hour)
	if followUpDay.Before(today) {
		return nil, followup.ErrInvalidFollowUpDate
	}

	// 检查是否已存在该病历的复诊提醒
	existing, err := s.repo.GetByRecordID(ctx, req.RecordID)
	if err == nil && existing != nil && existing.Status != followup.StatusCancelled && existing.Status != followup.StatusCompleted {
		return nil, followup.ErrDuplicateFollowUp
	}

	// 创建复诊提醒
	fu := followup.NewFollowUp(
		req.PatientID,
		req.DoctorID,
		req.RecordID,
		req.CreatedBy,
		req.FollowUpDate,
		req.Reason,
	)

	// 设置可选字段
	if req.ReminderDate != nil {
		fu.SetReminderDate(*req.ReminderDate)
	}
	if req.ReminderType != "" {
		fu.SetReminderType(req.ReminderType)
	}
	if req.Priority != "" {
		fu.SetPriority(req.Priority)
	}
	fu.Instructions = req.Instructions
	fu.Notes = req.Notes

	if err := s.repo.Create(ctx, fu); err != nil {
		return nil, fmt.Errorf("创建复诊提醒失败: %w", err)
	}

	s.logger.Info("复诊提醒创建成功", "followup_id", fu.ID, "patient_id", req.PatientID)
	return fu, nil
}

// GetByID 根据ID获取复诊提醒
func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*followup.FollowUp, error) {
	return s.repo.GetByID(ctx, id)
}

// UpdateFollowUpRequest 更新复诊提醒请求
type UpdateFollowUpRequest struct {
	FollowUpDate *time.Time             `json:"follow_up_date"`
	ReminderDate *time.Time             `json:"reminder_date"`
	ReminderType *followup.ReminderType `json:"reminder_type"`
	Priority     *followup.Priority     `json:"priority"`
	Reason       *string                `json:"reason"`
	Instructions *string                `json:"instructions"`
	Notes        *string                `json:"notes"`
}

// Update 更新复诊提醒
func (s *Service) Update(ctx context.Context, id uuid.UUID, req *UpdateFollowUpRequest) (*followup.FollowUp, error) {
	fu, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 只有待提醒或已发送的可以修改
	if fu.Status != followup.StatusPending && fu.Status != followup.StatusSent {
		return nil, followup.ErrInvalidStatusTransition
	}

	if req.FollowUpDate != nil {
		today := time.Now().Truncate(24 * time.Hour)
		if req.FollowUpDate.Truncate(24 * time.Hour).Before(today) {
			return nil, followup.ErrInvalidFollowUpDate
		}
		fu.FollowUpDate = *req.FollowUpDate
	}
	if req.ReminderDate != nil {
		fu.SetReminderDate(*req.ReminderDate)
	}
	if req.ReminderType != nil {
		fu.SetReminderType(*req.ReminderType)
	}
	if req.Priority != nil {
		fu.SetPriority(*req.Priority)
	}
	if req.Reason != nil {
		fu.Reason = *req.Reason
	}
	if req.Instructions != nil {
		fu.Instructions = *req.Instructions
	}
	if req.Notes != nil {
		fu.Notes = *req.Notes
	}
	fu.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, fu); err != nil {
		return nil, fmt.Errorf("更新复诊提醒失败: %w", err)
	}

	return fu, nil
}

// SendReminder 发送提醒
func (s *Service) SendReminder(ctx context.Context, id uuid.UUID) (*followup.FollowUp, error) {
	fu, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := fu.MarkSent(); err != nil {
		return nil, err
	}

	// TODO: 实际发送提醒（短信、APP推送等）
	// 这里只是标记状态

	if err := s.repo.Update(ctx, fu); err != nil {
		return nil, fmt.Errorf("更新提醒状态失败: %w", err)
	}

	s.logger.Info("复诊提醒已发送", "followup_id", id, "reminder_type", fu.ReminderType)
	return fu, nil
}

// MarkScheduled 标记已预约
func (s *Service) MarkScheduled(ctx context.Context, id uuid.UUID, appointmentID uuid.UUID) (*followup.FollowUp, error) {
	fu, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := fu.MarkScheduled(appointmentID); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, fu); err != nil {
		return nil, fmt.Errorf("更新状态失败: %w", err)
	}

	s.logger.Info("复诊提醒已关联预约", "followup_id", id, "appointment_id", appointmentID)
	return fu, nil
}

// PatientConfirm 患者确认
func (s *Service) PatientConfirm(ctx context.Context, id uuid.UUID) (*followup.FollowUp, error) {
	fu, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	fu.PatientConfirm()

	if err := s.repo.Update(ctx, fu); err != nil {
		return nil, fmt.Errorf("更新确认状态失败: %w", err)
	}

	s.logger.Info("患者已确认复诊提醒", "followup_id", id)
	return fu, nil
}

// Complete 完成复诊提醒
func (s *Service) Complete(ctx context.Context, id uuid.UUID) (*followup.FollowUp, error) {
	fu, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := fu.Complete(); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, fu); err != nil {
		return nil, fmt.Errorf("完成复诊提醒失败: %w", err)
	}

	s.logger.Info("复诊提醒已完成", "followup_id", id)
	return fu, nil
}

// Cancel 取消复诊提醒
func (s *Service) Cancel(ctx context.Context, id uuid.UUID, reason string) (*followup.FollowUp, error) {
	fu, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := fu.Cancel(reason); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, fu); err != nil {
		return nil, fmt.Errorf("取消复诊提醒失败: %w", err)
	}

	s.logger.Info("复诊提醒已取消", "followup_id", id, "reason", reason)
	return fu, nil
}

// List 获取复诊提醒列表
func (s *Service) List(ctx context.Context, filter *followup.ListFilter) ([]*followup.FollowUp, int64, error) {
	return s.repo.List(ctx, filter)
}

// GetPatientFollowUps 获取患者的复诊提醒列表
func (s *Service) GetPatientFollowUps(ctx context.Context, patientID uuid.UUID) ([]*followup.FollowUp, error) {
	return s.repo.GetByPatientID(ctx, patientID)
}

// GetDoctorFollowUps 获取医生负责的复诊提醒
func (s *Service) GetDoctorFollowUps(ctx context.Context, doctorID uuid.UUID, status *followup.Status) ([]*followup.FollowUp, error) {
	return s.repo.GetByDoctorID(ctx, doctorID, status)
}

// GetPendingReminders 获取待发送的提醒
func (s *Service) GetPendingReminders(ctx context.Context, limit int) ([]*followup.FollowUp, error) {
	return s.repo.GetPendingReminders(ctx, time.Now(), limit)
}

// GetOverdueFollowUps 获取已过期的复诊提醒
func (s *Service) GetOverdueFollowUps(ctx context.Context) ([]*followup.FollowUp, error) {
	return s.repo.GetOverdueFollowUps(ctx)
}

// GetUpcomingFollowUps 获取即将到期的复诊提醒
func (s *Service) GetUpcomingFollowUps(ctx context.Context, daysAhead int) ([]*followup.FollowUp, error) {
	return s.repo.GetUpcomingFollowUps(ctx, daysAhead)
}

// GetStatistics 获取统计数据
func (s *Service) GetStatistics(ctx context.Context, doctorID uuid.UUID) (map[followup.Status]int64, error) {
	return s.repo.CountByStatus(ctx, doctorID)
}

// ProcessPendingReminders 批量处理待发送的提醒
func (s *Service) ProcessPendingReminders(ctx context.Context, batchSize int) (int, error) {
	reminders, err := s.repo.GetPendingReminders(ctx, time.Now(), batchSize)
	if err != nil {
		return 0, fmt.Errorf("获取待发送提醒失败: %w", err)
	}

	successCount := 0
	for _, reminder := range reminders {
		if _, err := s.SendReminder(ctx, reminder.ID); err != nil {
			s.logger.Error("发送提醒失败", "followup_id", reminder.ID, "error", err)
			continue
		}
		successCount++
	}

	s.logger.Info("批量处理提醒完成", "total", len(reminders), "success", successCount)
	return successCount, nil
}

// MarkOverdueAsExpired 将过期的提醒标记为已过期
func (s *Service) MarkOverdueAsExpired(ctx context.Context) (int, error) {
	overdue, err := s.repo.GetOverdueFollowUps(ctx)
	if err != nil {
		return 0, fmt.Errorf("获取过期提醒失败: %w", err)
	}

	successCount := 0
	for _, fu := range overdue {
		if err := fu.MarkExpired(); err != nil {
			continue
		}
		if err := s.repo.Update(ctx, fu); err != nil {
			s.logger.Error("更新过期状态失败", "followup_id", fu.ID, "error", err)
			continue
		}
		successCount++
	}

	s.logger.Info("标记过期提醒完成", "total", len(overdue), "success", successCount)
	return successCount, nil
}

// Delete 删除复诊提醒
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	fu, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// 只有待提醒或已取消的可以删除
	if fu.Status != followup.StatusPending && fu.Status != followup.StatusCancelled {
		return followup.ErrInvalidStatusTransition
	}

	return s.repo.Delete(ctx, id)
}
