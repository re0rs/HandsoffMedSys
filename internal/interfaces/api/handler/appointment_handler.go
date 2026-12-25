package handler

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	apptapp "handoff-med-sys/internal/application/appointment"
	"handoff-med-sys/internal/domain/appointment"
	"handoff-med-sys/pkg/response"
)

// AppointmentHandler 预约HTTP处理器
type AppointmentHandler struct {
	service *apptapp.Service
}

// NewAppointmentHandler 创建预约处理器
func NewAppointmentHandler(service *apptapp.Service) *AppointmentHandler {
	return &AppointmentHandler{service: service}
}

// CreateRequest 创建预约请求
type CreateAppointmentRequest struct {
	PatientID       string `json:"patient_id" binding:"required,uuid"`
	DoctorID        string `json:"doctor_id" binding:"required,uuid"`
	DepartmentID    string `json:"department_id" binding:"required,uuid"`
	Type            string `json:"type" binding:"required,oneof=first_visit follow_up recheck consultation emergency"`
	AppointmentDate string `json:"appointment_date" binding:"required"` // 格式: 2006-01-02
	TimeSlot        string `json:"time_slot" binding:"required"`
	Reason          string `json:"reason"`
	Notes           string `json:"notes"`
	SourceRecordID  string `json:"source_record_id"`
}

// Create 创建预约
// @Summary 创建预约
// @Tags Appointment
// @Accept json
// @Produce json
// @Param request body CreateAppointmentRequest true "创建预约请求"
// @Success 201 {object} response.Response
// @Router /api/v1/appointments [post]
func (h *AppointmentHandler) Create(c *gin.Context) {
	var req CreateAppointmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, []string{err.Error()})
		return
	}

	patientID, _ := uuid.Parse(req.PatientID)
	doctorID, _ := uuid.Parse(req.DoctorID)
	departmentID, _ := uuid.Parse(req.DepartmentID)

	appointmentDate, err := time.Parse("2006-01-02", req.AppointmentDate)
	if err != nil {
		response.ValidationError(c, []string{"无效的日期格式，应为 YYYY-MM-DD"})
		return
	}

	createReq := &apptapp.CreateAppointmentRequest{
		PatientID:       patientID,
		DoctorID:        doctorID,
		DepartmentID:    departmentID,
		Type:            appointment.Type(req.Type),
		AppointmentDate: appointmentDate,
		TimeSlot:        req.TimeSlot,
		Reason:          req.Reason,
		Notes:           req.Notes,
	}

	if req.SourceRecordID != "" {
		recordID, _ := uuid.Parse(req.SourceRecordID)
		createReq.SourceRecordID = &recordID
	}

	appt, err := h.service.Create(c.Request.Context(), createReq)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Created(c, appt)
}

// Get 获取预约详情
// @Summary 获取预约详情
// @Tags Appointment
// @Produce json
// @Param id path string true "预约ID"
// @Success 200 {object} response.Response
// @Router /api/v1/appointments/{id} [get]
func (h *AppointmentHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, []string{"无效的预约ID"})
		return
	}

	appt, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		response.NotFound(c, "预约不存在")
		return
	}

	response.Data(c, appt)
}

// UpdateRequest 更新预约请求
type UpdateAppointmentRequest struct {
	AppointmentDate *string `json:"appointment_date"`
	TimeSlot        *string `json:"time_slot"`
	Reason          *string `json:"reason"`
	Notes           *string `json:"notes"`
}

// Update 更新预约
// @Summary 更新预约
// @Tags Appointment
// @Accept json
// @Produce json
// @Param id path string true "预约ID"
// @Param request body UpdateAppointmentRequest true "更新预约请求"
// @Success 200 {object} response.Response
// @Router /api/v1/appointments/{id} [put]
func (h *AppointmentHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, []string{"无效的预约ID"})
		return
	}

	var req UpdateAppointmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, []string{err.Error()})
		return
	}

	updateReq := &apptapp.UpdateAppointmentRequest{
		TimeSlot: req.TimeSlot,
		Reason:   req.Reason,
		Notes:    req.Notes,
	}

	if req.AppointmentDate != nil {
		date, err := time.Parse("2006-01-02", *req.AppointmentDate)
		if err != nil {
			response.ValidationError(c, []string{"无效的日期格式"})
			return
		}
		updateReq.AppointmentDate = &date
	}

	appt, err := h.service.Update(c.Request.Context(), id, updateReq)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Data(c, appt)
}

// List 获取预约列表
// @Summary 获取预约列表
// @Tags Appointment
// @Produce json
// @Param patient_id query string false "患者ID"
// @Param doctor_id query string false "医生ID"
// @Param status query string false "状态"
// @Param date_from query string false "开始日期"
// @Param date_to query string false "结束日期"
// @Param page query int false "页码"
// @Param limit query int false "每页数量"
// @Success 200 {object} response.Response
// @Router /api/v1/appointments [get]
func (h *AppointmentHandler) List(c *gin.Context) {
	filter := &appointment.ListFilter{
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
		s := appointment.Status(status)
		filter.Status = &s
	}
	if dateFrom := c.Query("date_from"); dateFrom != "" {
		date, _ := time.Parse("2006-01-02", dateFrom)
		filter.DateFrom = &date
	}
	if dateTo := c.Query("date_to"); dateTo != "" {
		date, _ := time.Parse("2006-01-02", dateTo)
		filter.DateTo = &date
	}

	appointments, total, err := h.service.List(c.Request.Context(), filter)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.DataWithMeta(c, appointments, response.NewMeta(total, filter.Page, filter.Limit))
}

// Confirm 确认预约
// @Summary 确认预约
// @Tags Appointment
// @Produce json
// @Param id path string true "预约ID"
// @Success 200 {object} response.Response
// @Router /api/v1/appointments/{id}/confirm [post]
func (h *AppointmentHandler) Confirm(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, []string{"无效的预约ID"})
		return
	}

	appt, err := h.service.Confirm(c.Request.Context(), id)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Data(c, appt)
}

// CheckIn 签到
// @Summary 预约签到
// @Tags Appointment
// @Produce json
// @Param id path string true "预约ID"
// @Success 200 {object} response.Response
// @Router /api/v1/appointments/{id}/check-in [post]
func (h *AppointmentHandler) CheckIn(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, []string{"无效的预约ID"})
		return
	}

	appt, err := h.service.CheckIn(c.Request.Context(), id)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Data(c, appt)
}

// Complete 完成预约
// @Summary 完成预约
// @Tags Appointment
// @Produce json
// @Param id path string true "预约ID"
// @Success 200 {object} response.Response
// @Router /api/v1/appointments/{id}/complete [post]
func (h *AppointmentHandler) Complete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, []string{"无效的预约ID"})
		return
	}

	appt, err := h.service.Complete(c.Request.Context(), id)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Data(c, appt)
}

// CancelRequest 取消预约请求
type CancelAppointmentRequest struct {
	Reason string `json:"reason"`
}

// Cancel 取消预约
// @Summary 取消预约
// @Tags Appointment
// @Accept json
// @Produce json
// @Param id path string true "预约ID"
// @Param request body CancelAppointmentRequest true "取消原因"
// @Success 200 {object} response.Response
// @Router /api/v1/appointments/{id}/cancel [post]
func (h *AppointmentHandler) Cancel(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, []string{"无效的预约ID"})
		return
	}

	var req CancelAppointmentRequest
	_ = c.ShouldBindJSON(&req)

	appt, err := h.service.Cancel(c.Request.Context(), id, req.Reason)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Data(c, appt)
}

// GetAvailableSlots 获取可用时间段
// @Summary 获取可用时间段
// @Tags Appointment
// @Produce json
// @Param doctor_id query string true "医生ID"
// @Param date query string true "日期"
// @Success 200 {object} response.Response
// @Router /api/v1/appointments/available-slots [get]
func (h *AppointmentHandler) GetAvailableSlots(c *gin.Context) {
	doctorID, err := uuid.Parse(c.Query("doctor_id"))
	if err != nil {
		response.ValidationError(c, []string{"无效的医生ID"})
		return
	}

	date, err := time.Parse("2006-01-02", c.Query("date"))
	if err != nil {
		response.ValidationError(c, []string{"无效的日期格式"})
		return
	}

	slots, err := h.service.GetAvailableTimeSlots(c.Request.Context(), doctorID, date)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Data(c, gin.H{
		"doctor_id":  doctorID,
		"date":       date.Format("2006-01-02"),
		"time_slots": slots,
	})
}

// Delete 删除预约
// @Summary 删除预约
// @Tags Appointment
// @Produce json
// @Param id path string true "预约ID"
// @Success 204
// @Router /api/v1/appointments/{id} [delete]
func (h *AppointmentHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.ValidationError(c, []string{"无效的预约ID"})
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.NoContent(c)
}
