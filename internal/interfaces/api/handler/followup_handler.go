package handler

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	fuapp "handoff-med-sys/internal/application/followup"
	"handoff-med-sys/internal/domain/followup"
	"handoff-med-sys/pkg/response"
)

// FollowUpHandler 复诊提醒HTTP处理器
type FollowUpHandler struct {
	service *fuapp.Service
}

// NewFollowUpHandler 创建复诊提醒处理器
func NewFollowUpHandler(service *fuapp.Service) *FollowUpHandler {
	return &FollowUpHandler{service: service}
}

// CreateFollowUpRequest 创建复诊提醒请求
type CreateFollowUpRequest struct {
	PatientID    string `json:"patient_id" binding:"required,uuid"`
	DoctorID     string `json:"doctor_id" binding:"required,uuid"`
	RecordID     string `json:"record_id" binding:"required,uuid"`
	FollowUpDate string `json:"follow_up_date" binding:"required"` // 格式: 2006-01-02
	ReminderDate string `json:"reminder_date"`                     // 可选，默认提前3天
	ReminderType string `json:"reminder_type"`                     // sms, call, app, wechat
	Priority     string `json:"priority"`                          // low, normal, high, urgent
	Reason       string `json:"reason" binding:"required"`
	Instructions string `json:"instructions"`
	Notes        string `json:"notes"`
}

// Create 创建复诊提醒
// @Summary 创建复诊提醒
// @Tags FollowUp
// @Accept json
// @Produce json
// @Param request body CreateFollowUpRequest true "创建复诊提醒请求"
// @Success 201 {object} response.Response
// @Router /api/v1/follow-ups [post]
func (h *FollowUpHandler) Create(c *gin.Context) {
	var req CreateFollowUpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, []string{err.Error()})
		return
	}

	patientID, _ := uuid.Parse(req.PatientID)
	doctorID, _ := uuid.Parse(req.DoctorID)
	recordID, _ := uuid.Parse(req.RecordID)

	followUpDate, err := time.Parse("2006-01-02", req.FollowUpDate)
	if err != nil {
		response.ValidationError(c, []string{"无效的复诊日期格式，应为 YYYY-MM-DD"})
		return
	}

	// 从上下文获取当前用户ID
	createdBy := doctorID // 默认使用医生ID，实际应从JWT中获取

	createReq := &fuapp.CreateFollowUpRequest{
		PatientID:    patientID,
		DoctorID:     doctorID,
		RecordID:     recordID,
		FollowUpDate: followUpDate,
		Reason:       req.Reason,
		Instructions: req.Instructions,
		Notes:        req.Notes,
		CreatedBy:    createdBy,
	}

	if req.ReminderDate != "" {
		reminderDate, err := time.Parse("2006-01-02", req.ReminderDate)
		if err != nil {
			response.ValidationError(c, []string{"无效的提醒日期格式"})
			return
		}
		createReq.ReminderDate = &reminderDate
	}

	if req.ReminderType != "" {
		createReq.ReminderType = followup.ReminderType(req.ReminderType)
	}

	if req.Priority != "" {
		createReq.Priority = followup.Priority(req.Priority)
	}

	fu, err := h.service.Create(c.Request.Context(), createReq)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Created(c, fu)
}

// Get 获取复诊提醒详情
// @Summary 获取复诊提醒详情
// @Tags FollowUp
// @Produce json
// @Param id path string true "复诊提醒ID"
// @Success 200 {object} response.Response
// @Router /api/v1/follow-ups/{id} [get]
func (h *FollowUpHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, []string{"无效的复诊提醒ID"})
		return
	}

	fu, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		response.NotFound(c, "复诊提醒不存在")
		return
	}

	response.Data(c, fu)
}

// UpdateFollowUpRequest 更新复诊提醒请求
type UpdateFollowUpRequest struct {
	FollowUpDate *string `json:"follow_up_date"`
	ReminderDate *string `json:"reminder_date"`
	ReminderType *string `json:"reminder_type"`
	Priority     *string `json:"priority"`
	Reason       *string `json:"reason"`
	Instructions *string `json:"instructions"`
	Notes        *string `json:"notes"`
}

// Update 更新复诊提醒
// @Summary 更新复诊提醒
// @Tags FollowUp
// @Accept json
// @Produce json
// @Param id path string true "复诊提醒ID"
// @Param request body UpdateFollowUpRequest true "更新复诊提醒请求"
// @Success 200 {object} response.Response
// @Router /api/v1/follow-ups/{id} [put]
func (h *FollowUpHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, []string{"无效的复诊提醒ID"})
		return
	}

	var req UpdateFollowUpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, []string{err.Error()})
		return
	}

	updateReq := &fuapp.UpdateFollowUpRequest{
		Reason:       req.Reason,
		Instructions: req.Instructions,
		Notes:        req.Notes,
	}

	if req.FollowUpDate != nil {
		date, err := time.Parse("2006-01-02", *req.FollowUpDate)
		if err != nil {
			response.ValidationError(c, []string{"无效的复诊日期格式"})
			return
		}
		updateReq.FollowUpDate = &date
	}

	if req.ReminderDate != nil {
		date, err := time.Parse("2006-01-02", *req.ReminderDate)
		if err != nil {
			response.ValidationError(c, []string{"无效的提醒日期格式"})
			return
		}
		updateReq.ReminderDate = &date
	}

	if req.ReminderType != nil {
		rt := followup.ReminderType(*req.ReminderType)
		updateReq.ReminderType = &rt
	}

	if req.Priority != nil {
		p := followup.Priority(*req.Priority)
		updateReq.Priority = &p
	}

	fu, err := h.service.Update(c.Request.Context(), id, updateReq)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Data(c, fu)
}

// List 获取复诊提醒列表
// @Summary 获取复诊提醒列表
// @Tags FollowUp
// @Produce json
// @Param patient_id query string false "患者ID"
// @Param doctor_id query string false "医生ID"
// @Param status query string false "状态"
// @Param priority query string false "优先级"
// @Param page query int false "页码"
// @Param limit query int false "每页数量"
// @Success 200 {object} response.Response
// @Router /api/v1/follow-ups [get]
func (h *FollowUpHandler) List(c *gin.Context) {
	filter := &followup.ListFilter{
		Page:  1,
		Limit: 20,
	}

	if patientID := c.Query("patient_id"); patientID != "" {
		id, _ := uuid.Parse(patientID)
		filter.PatientID = &id
	}
	if doctorID := c.Query("doctor_id"); doctorID != "" {
		id, _ := uuid.Parse(doctorID)
		filter.DoctorID = &id
	}
	if status := c.Query("status"); status != "" {
		s := followup.Status(status)
		filter.Status = &s
	}
	if priority := c.Query("priority"); priority != "" {
		p := followup.Priority(priority)
		filter.Priority = &p
	}

	followUps, total, err := h.service.List(c.Request.Context(), filter)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.DataWithMeta(c, followUps, response.NewMeta(total, filter.Page, filter.Limit))
}

// SendReminder 发送提醒
// @Summary 发送复诊提醒
// @Tags FollowUp
// @Produce json
// @Param id path string true "复诊提醒ID"
// @Success 200 {object} response.Response
// @Router /api/v1/follow-ups/{id}/send-reminder [post]
func (h *FollowUpHandler) SendReminder(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, []string{"无效的复诊提醒ID"})
		return
	}

	fu, err := h.service.SendReminder(c.Request.Context(), id)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Data(c, fu)
}

// MarkScheduledRequest 标记已预约请求
type MarkScheduledRequest struct {
	AppointmentID string `json:"appointment_id" binding:"required,uuid"`
}

// MarkScheduled 标记已预约
// @Summary 标记复诊提醒已预约
// @Tags FollowUp
// @Accept json
// @Produce json
// @Param id path string true "复诊提醒ID"
// @Param request body MarkScheduledRequest true "预约ID"
// @Success 200 {object} response.Response
// @Router /api/v1/follow-ups/{id}/mark-scheduled [post]
func (h *FollowUpHandler) MarkScheduled(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, []string{"无效的复诊提醒ID"})
		return
	}

	var req MarkScheduledRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, []string{err.Error()})
		return
	}

	appointmentID, _ := uuid.Parse(req.AppointmentID)
	fu, err := h.service.MarkScheduled(c.Request.Context(), id, appointmentID)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Data(c, fu)
}

// Complete 完成复诊提醒
// @Summary 完成复诊提醒
// @Tags FollowUp
// @Produce json
// @Param id path string true "复诊提醒ID"
// @Success 200 {object} response.Response
// @Router /api/v1/follow-ups/{id}/complete [post]
func (h *FollowUpHandler) Complete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, []string{"无效的复诊提醒ID"})
		return
	}

	fu, err := h.service.Complete(c.Request.Context(), id)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Data(c, fu)
}

// CancelFollowUpRequest 取消复诊提醒请求
type CancelFollowUpRequest struct {
	Reason string `json:"reason"`
}

// Cancel 取消复诊提醒
// @Summary 取消复诊提醒
// @Tags FollowUp
// @Accept json
// @Produce json
// @Param id path string true "复诊提醒ID"
// @Param request body CancelFollowUpRequest true "取消原因"
// @Success 200 {object} response.Response
// @Router /api/v1/follow-ups/{id}/cancel [post]
func (h *FollowUpHandler) Cancel(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, []string{"无效的复诊提醒ID"})
		return
	}

	var req CancelFollowUpRequest
	_ = c.ShouldBindJSON(&req)

	fu, err := h.service.Cancel(c.Request.Context(), id, req.Reason)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Data(c, fu)
}

// GetUpcoming 获取即将到期的复诊提醒
// @Summary 获取即将到期的复诊提醒
// @Tags FollowUp
// @Produce json
// @Param days query int false "天数" default(7)
// @Success 200 {object} response.Response
// @Router /api/v1/follow-ups/upcoming [get]
func (h *FollowUpHandler) GetUpcoming(c *gin.Context) {
	days := 7
	if d := c.Query("days"); d != "" {
		// 简单处理，实际应该更严格
		days = 7
	}

	followUps, err := h.service.GetUpcomingFollowUps(c.Request.Context(), days)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Data(c, followUps)
}

// GetOverdue 获取已过期的复诊提醒
// @Summary 获取已过期的复诊提醒
// @Tags FollowUp
// @Produce json
// @Success 200 {object} response.Response
// @Router /api/v1/follow-ups/overdue [get]
func (h *FollowUpHandler) GetOverdue(c *gin.Context) {
	followUps, err := h.service.GetOverdueFollowUps(c.Request.Context())
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Data(c, followUps)
}

// GetStatistics 获取统计数据
// @Summary 获取复诊提醒统计
// @Tags FollowUp
// @Produce json
// @Param doctor_id query string true "医生ID"
// @Success 200 {object} response.Response
// @Router /api/v1/follow-ups/statistics [get]
func (h *FollowUpHandler) GetStatistics(c *gin.Context) {
	doctorID, err := uuid.Parse(c.Query("doctor_id"))
	if err != nil {
		response.ValidationError(c, []string{"无效的医生ID"})
		return
	}

	stats, err := h.service.GetStatistics(c.Request.Context(), doctorID)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Data(c, stats)
}

// Delete 删除复诊提醒
// @Summary 删除复诊提醒
// @Tags FollowUp
// @Produce json
// @Param id path string true "复诊提醒ID"
// @Success 204
// @Router /api/v1/follow-ups/{id} [delete]
func (h *FollowUpHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, []string{"无效的复诊提醒ID"})
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.NoContent(c)
}
