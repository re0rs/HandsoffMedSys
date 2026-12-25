package appointment

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"handoff-med-sys/internal/domain/appointment"
	"handoff-med-sys/pkg/logger"
)

// Service 预约服务
type Service struct {
	repo   appointment.Repository
	logger logger.Logger
}

// NewService 创建预约服务
func NewService(repo appointment.Repository, log logger.Logger) *Service {
	return &Service{
		repo:   repo,
		logger: log,
	}
}

// CreateAppointmentRequest 创建预约请求
type CreateAppointmentRequest struct {
	PatientID       uuid.UUID        `json:"patient_id"`
	DoctorID        uuid.UUID        `json:"doctor_id"`
	DepartmentID    uuid.UUID        `json:"department_id"`
	Type            appointment.Type `json:"type"`
	AppointmentDate time.Time        `json:"appointment_date"`
	TimeSlot        string           `json:"time_slot"`
	Reason          string           `json:"reason"`
	Notes           string           `json:"notes"`
	SourceRecordID  *uuid.UUID       `json:"source_record_id"`
}

// Create 创建预约
func (s *Service) Create(ctx context.Context, req *CreateAppointmentRequest) (*appointment.Appointment, error) {
	// 验证预约日期不能是过去
	today := time.Now().Truncate(24 * time.Hour)
	appointmentDay := req.AppointmentDate.Truncate(24 * time.Hour)
	if appointmentDay.Before(today) {
		return nil, appointment.ErrPastAppointmentDate
	}

	// 检查是否存在重复预约
	exists, err := s.repo.ExistsDuplicate(ctx, req.PatientID, req.DoctorID, req.AppointmentDate)
	if err != nil {
		return nil, fmt.Errorf("检查重复预约失败: %w", err)
	}
	if exists {
		return nil, appointment.ErrDuplicateAppointment
	}

	// 检查时间段是否可用（假设每个时间段最多5个预约）
	count, err := s.repo.CountByTimeSlot(ctx, req.DoctorID, req.AppointmentDate, req.TimeSlot)
	if err != nil {
		return nil, fmt.Errorf("检查时间段失败: %w", err)
	}
	if count >= 5 {
		return nil, appointment.ErrTimeSlotUnavailable
	}

	// 创建预约
	appt := appointment.NewAppointment(
		req.PatientID,
		req.DoctorID,
		req.DepartmentID,
		req.Type,
		req.AppointmentDate,
		req.TimeSlot,
		req.Reason,
	)
	appt.Notes = req.Notes
	appt.SourceRecordID = req.SourceRecordID

	if err := s.repo.Create(ctx, appt); err != nil {
		return nil, fmt.Errorf("创建预约失败: %w", err)
	}

	s.logger.Info("预约创建成功", "appointment_id", appt.ID, "patient_id", req.PatientID)
	return appt, nil
}

// GetByID 根据ID获取预约
func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*appointment.Appointment, error) {
	return s.repo.GetByID(ctx, id)
}

// UpdateAppointmentRequest 更新预约请求
type UpdateAppointmentRequest struct {
	AppointmentDate *time.Time `json:"appointment_date"`
	TimeSlot        *string    `json:"time_slot"`
	Reason          *string    `json:"reason"`
	Notes           *string    `json:"notes"`
}

// Update 更新预约
func (s *Service) Update(ctx context.Context, id uuid.UUID, req *UpdateAppointmentRequest) (*appointment.Appointment, error) {
	appt, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 只有待确认或已确认的预约可以修改
	if appt.Status != appointment.StatusPending && appt.Status != appointment.StatusConfirmed {
		return nil, appointment.ErrInvalidStatusTransition
	}

	if req.AppointmentDate != nil {
		// 验证新日期不能是过去
		today := time.Now().Truncate(24 * time.Hour)
		newDay := req.AppointmentDate.Truncate(24 * time.Hour)
		if newDay.Before(today) {
			return nil, appointment.ErrPastAppointmentDate
		}
		appt.AppointmentDate = *req.AppointmentDate
	}
	if req.TimeSlot != nil {
		appt.TimeSlot = *req.TimeSlot
	}
	if req.Reason != nil {
		appt.Reason = *req.Reason
	}
	if req.Notes != nil {
		appt.Notes = *req.Notes
	}
	appt.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, appt); err != nil {
		return nil, fmt.Errorf("更新预约失败: %w", err)
	}

	return appt, nil
}

// Confirm 确认预约
func (s *Service) Confirm(ctx context.Context, id uuid.UUID) (*appointment.Appointment, error) {
	appt, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 获取排队号
	queueNumber, err := s.repo.GetNextQueueNumber(ctx, appt.DoctorID, appt.AppointmentDate)
	if err != nil {
		return nil, fmt.Errorf("获取排队号失败: %w", err)
	}

	if err := appt.Confirm(queueNumber); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, appt); err != nil {
		return nil, fmt.Errorf("确认预约失败: %w", err)
	}

	s.logger.Info("预约已确认", "appointment_id", id, "queue_number", queueNumber)
	return appt, nil
}

// CheckIn 签到
func (s *Service) CheckIn(ctx context.Context, id uuid.UUID) (*appointment.Appointment, error) {
	appt, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := appt.CheckIn(); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, appt); err != nil {
		return nil, fmt.Errorf("签到失败: %w", err)
	}

	s.logger.Info("预约已签到", "appointment_id", id)
	return appt, nil
}

// Complete 完成预约
func (s *Service) Complete(ctx context.Context, id uuid.UUID) (*appointment.Appointment, error) {
	appt, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := appt.Complete(); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, appt); err != nil {
		return nil, fmt.Errorf("完成预约失败: %w", err)
	}

	s.logger.Info("预约已完成", "appointment_id", id)
	return appt, nil
}

// Cancel 取消预约
func (s *Service) Cancel(ctx context.Context, id uuid.UUID, reason string) (*appointment.Appointment, error) {
	appt, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := appt.Cancel(reason); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, appt); err != nil {
		return nil, fmt.Errorf("取消预约失败: %w", err)
	}

	s.logger.Info("预约已取消", "appointment_id", id, "reason", reason)
	return appt, nil
}

// MarkNoShow 标记爽约
func (s *Service) MarkNoShow(ctx context.Context, id uuid.UUID) (*appointment.Appointment, error) {
	appt, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := appt.MarkNoShow(); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, appt); err != nil {
		return nil, fmt.Errorf("标记爽约失败: %w", err)
	}

	s.logger.Info("预约已标记爽约", "appointment_id", id)
	return appt, nil
}

// List 获取预约列表
func (s *Service) List(ctx context.Context, filter *appointment.ListFilter) ([]*appointment.Appointment, int64, error) {
	return s.repo.List(ctx, filter)
}

// GetPatientAppointments 获取患者的预约列表
func (s *Service) GetPatientAppointments(ctx context.Context, patientID uuid.UUID, status *appointment.Status) ([]*appointment.Appointment, error) {
	return s.repo.GetByPatientID(ctx, patientID, status)
}

// GetDoctorDailySchedule 获取医生某天的日程
func (s *Service) GetDoctorDailySchedule(ctx context.Context, doctorID uuid.UUID, date time.Time) ([]*appointment.Appointment, error) {
	return s.repo.GetByDoctorID(ctx, doctorID, date)
}

// GetAvailableTimeSlots 获取可用时间段
func (s *Service) GetAvailableTimeSlots(ctx context.Context, doctorID uuid.UUID, date time.Time) ([]appointment.TimeSlotInfo, error) {
	// 预定义时间段
	slots := []string{
		"08:00-08:30", "08:30-09:00", "09:00-09:30", "09:30-10:00",
		"10:00-10:30", "10:30-11:00", "11:00-11:30", "11:30-12:00",
		"14:00-14:30", "14:30-15:00", "15:00-15:30", "15:30-16:00",
		"16:00-16:30", "16:30-17:00", "17:00-17:30",
	}

	maxPerSlot := 5 // 每个时间段最多5个预约
	result := make([]appointment.TimeSlotInfo, len(slots))

	for i, slot := range slots {
		count, err := s.repo.CountByTimeSlot(ctx, doctorID, date, slot)
		if err != nil {
			return nil, fmt.Errorf("查询时间段失败: %w", err)
		}

		result[i] = appointment.TimeSlotInfo{
			Slot:      slot,
			Available: count < maxPerSlot,
			Remaining: maxPerSlot - count,
		}
	}

	return result, nil
}

// Delete 删除预约
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	appt, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// 只有待确认或已取消的预约可以删除
	if appt.Status != appointment.StatusPending && appt.Status != appointment.StatusCancelled {
		return appointment.ErrInvalidStatusTransition
	}

	return s.repo.Delete(ctx, id)
}
