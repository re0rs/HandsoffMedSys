package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"handoff-med-sys/internal/application/patient"
	"handoff-med-sys/pkg/response"
)

// PatientHandler 患者处理器
type PatientHandler struct {
	patientService *patient.Service
}

// NewPatientHandler 创建患者处理器
func NewPatientHandler(patientService *patient.Service) *PatientHandler {
	return &PatientHandler{
		patientService: patientService,
	}
}

// Create 创建患者
// @Summary 创建患者
// @Description 创建新的患者记录
// @Tags 患者管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body patient.CreateRequest true "创建请求"
// @Success 201 {object} response.Response{data=patient.PatientDTO}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Router /api/v1/patients [post]
func (h *PatientHandler) Create(c *gin.Context) {
	var req patient.CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	result, err := h.patientService.Create(c.Request.Context(), &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, result)
}

// Update 更新患者
// @Summary 更新患者
// @Description 更新患者信息
// @Tags 患者管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "患者 ID"
// @Param request body patient.UpdateRequest true "更新请求"
// @Success 200 {object} response.Response{data=patient.PatientDTO}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/v1/patients/{id} [put]
func (h *PatientHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "无效的患者 ID")
		return
	}

	var req patient.UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误: "+err.Error())
		return
	}

	result, err := h.patientService.Update(c.Request.Context(), id, &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, result)
}

// Delete 删除患者
// @Summary 删除患者
// @Description 删除患者记录（软删除）
// @Tags 患者管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "患者 ID"
// @Success 204
// @Failure 404 {object} response.Response
// @Router /api/v1/patients/{id} [delete]
func (h *PatientHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "无效的患者 ID")
		return
	}

	if err := h.patientService.Delete(c.Request.Context(), id); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}

// Get 获取患者详情
// @Summary 获取患者详情
// @Description 根据 ID 获取患者详细信息
// @Tags 患者管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "患者 ID"
// @Success 200 {object} response.Response{data=patient.PatientDTO}
// @Failure 404 {object} response.Response
// @Router /api/v1/patients/{id} [get]
func (h *PatientHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "无效的患者 ID")
		return
	}

	result, err := h.patientService.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, result)
}

// List 获取患者列表
// @Summary 获取患者列表
// @Description 分页获取患者列表，支持筛选
// @Tags 患者管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param keyword query string false "搜索关键词"
// @Param gender query string false "性别"
// @Param status query string false "状态"
// @Param blood_type query string false "血型"
// @Param has_allergy query bool false "是否有过敏史"
// @Param age_min query int false "最小年龄"
// @Param age_max query int false "最大年龄"
// @Param page query int false "页码" default(1)
// @Param limit query int false "每页数量" default(20)
// @Success 200 {object} response.Response{data=patient.ListResponse}
// @Router /api/v1/patients [get]
func (h *PatientHandler) List(c *gin.Context) {
	var req patient.ListRequest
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

	result, err := h.patientService.List(c.Request.Context(), &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, result)
}

// Search 搜索患者
// @Summary 搜索患者
// @Description 根据关键词快速搜索患者
// @Tags 患者管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param q query string true "搜索关键词"
// @Param limit query int false "返回数量" default(10)
// @Success 200 {object} response.Response{data=[]patient.PatientDTO}
// @Router /api/v1/patients/search [get]
func (h *PatientHandler) Search(c *gin.Context) {
	keyword := c.Query("q")
	if keyword == "" {
		response.BadRequest(c, "搜索关键词不能为空")
		return
	}

	limit := 10
	if l := c.Query("limit"); l != "" {
		// 简单转换，忽略错误
		if parsed := 0; parsed > 0 && parsed <= 50 {
			limit = parsed
		}
	}

	result, err := h.patientService.Search(c.Request.Context(), keyword, limit)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, result)
}
