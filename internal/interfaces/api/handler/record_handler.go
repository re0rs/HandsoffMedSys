package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"handoff-med-sys/internal/application/record"
	"handoff-med-sys/internal/interfaces/api/middleware"
	"handoff-med-sys/pkg/response"
)

// RecordHandler 病历处理器
type RecordHandler struct {
	recordService *record.Service
}

// NewRecordHandler 创建病历处理器
func NewRecordHandler(recordService *record.Service) *RecordHandler {
	return &RecordHandler{
		recordService: recordService,
	}
}

// Create 创建病历
func (h *RecordHandler) Create(c *gin.Context) {
	var req record.CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	claims := middleware.MustGetCurrentUser(c)
	result, err := h.recordService.Create(c.Request.Context(), claims.UserID, &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, result)
}

// Update 更新病历
func (h *RecordHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "无效的病历 ID")
		return
	}

	var req record.UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	result, err := h.recordService.Update(c.Request.Context(), id, &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, result)
}

// Delete 删除病历
func (h *RecordHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "无效的病历 ID")
		return
	}

	if err := h.recordService.Delete(c.Request.Context(), id); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}

// Get 获取病历详情
func (h *RecordHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "无效的病历 ID")
		return
	}

	result, err := h.recordService.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, result)
}

// List 获取病历列表
func (h *RecordHandler) List(c *gin.Context) {
	var req record.ListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 || req.Limit > 100 {
		req.Limit = 20
	}

	result, err := h.recordService.List(c.Request.Context(), &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, result)
}

// SubmitForReview 提交审核
func (h *RecordHandler) SubmitForReview(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "无效的病历 ID")
		return
	}

	if err := h.recordService.SubmitForReview(c.Request.Context(), id); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c)
}

// Review 审核病历
func (h *RecordHandler) Review(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "无效的病历 ID")
		return
	}

	var req record.ReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	claims := middleware.MustGetCurrentUser(c)
	if err := h.recordService.Review(c.Request.Context(), id, claims.UserID, &req); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c)
}
