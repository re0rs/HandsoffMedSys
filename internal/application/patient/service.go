package patient

import (
	"context"
	"time"

	"github.com/google/uuid"

	"handoff-med-sys/internal/domain/entity"
	"handoff-med-sys/internal/domain/repository"
	"handoff-med-sys/pkg/errors"
	"handoff-med-sys/pkg/logger"
	"handoff-med-sys/pkg/utils"
)

// Service 患者服务
type Service struct {
	patientRepo repository.PatientRepository
	crypto      *utils.Crypto
	log         logger.Logger
}

// NewService 创建患者服务
func NewService(
	patientRepo repository.PatientRepository,
	crypto *utils.Crypto,
	log logger.Logger,
) *Service {
	return &Service{
		patientRepo: patientRepo,
		crypto:      crypto,
		log:         log,
	}
}

// CreateRequest 创建患者请求
type CreateRequest struct {
	Name             string            `json:"name" binding:"required,max=50"`
	Gender           entity.Gender     `json:"gender"`
	BirthDate        *time.Time        `json:"birth_date"`
	IDCard           string            `json:"id_card"`
	Phone            string            `json:"phone" binding:"required"`
	PhoneBackup      string            `json:"phone_backup"`
	Email            string            `json:"email"`
	Address          string            `json:"address"`
	EmergencyContact string            `json:"emergency_contact"`
	EmergencyPhone   string            `json:"emergency_phone"`
	Allergies        []string          `json:"allergies"`
	BloodType        entity.BloodType  `json:"blood_type"`
	MedicalHistory   []string          `json:"medical_history"`
	FamilyHistory    []string          `json:"family_history"`
	Remark           string            `json:"remark"`
}

// UpdateRequest 更新患者请求
type UpdateRequest struct {
	Name             *string           `json:"name"`
	Gender           *entity.Gender    `json:"gender"`
	BirthDate        *time.Time        `json:"birth_date"`
	IDCard           *string           `json:"id_card"`
	Phone            *string           `json:"phone"`
	PhoneBackup      *string           `json:"phone_backup"`
	Email            *string           `json:"email"`
	Address          *string           `json:"address"`
	EmergencyContact *string           `json:"emergency_contact"`
	EmergencyPhone   *string           `json:"emergency_phone"`
	Allergies        []string          `json:"allergies"`
	BloodType        *entity.BloodType `json:"blood_type"`
	MedicalHistory   []string          `json:"medical_history"`
	FamilyHistory    []string          `json:"family_history"`
	Remark           *string           `json:"remark"`
	Status           *entity.Status    `json:"status"`
}

// PatientDTO 患者响应
type PatientDTO struct {
	ID               uuid.UUID         `json:"id"`
	PatientNo        string            `json:"patient_no"`
	Name             string            `json:"name"`
	Gender           entity.Gender     `json:"gender"`
	BirthDate        *time.Time        `json:"birth_date"`
	Age              int               `json:"age"`
	IDCard           string            `json:"id_card"` // 脱敏
	Phone            string            `json:"phone"`
	PhoneBackup      string            `json:"phone_backup"`
	Email            string            `json:"email"`
	Address          string            `json:"address"`
	EmergencyContact string            `json:"emergency_contact"`
	EmergencyPhone   string            `json:"emergency_phone"`
	Allergies        []string          `json:"allergies"`
	BloodType        entity.BloodType  `json:"blood_type"`
	MedicalHistory   []string          `json:"medical_history"`
	FamilyHistory    []string          `json:"family_history"`
	Status           entity.Status     `json:"status"`
	Remark           string            `json:"remark"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
}

// Create 创建患者
func (s *Service) Create(ctx context.Context, req *CreateRequest) (*PatientDTO, error) {
	// 生成患者编号
	patientNo, err := s.patientRepo.GeneratePatientNo(ctx)
	if err != nil {
		return nil, err
	}

	patient := &entity.Patient{
		PatientNo:        patientNo,
		Name:             req.Name,
		Gender:           req.Gender,
		BirthDate:        req.BirthDate,
		Phone:            req.Phone,
		PhoneBackup:      req.PhoneBackup,
		Email:            req.Email,
		Address:          req.Address,
		EmergencyContact: req.EmergencyContact,
		EmergencyPhone:   req.EmergencyPhone,
		Allergies:        req.Allergies,
		BloodType:        req.BloodType,
		MedicalHistory:   req.MedicalHistory,
		FamilyHistory:    req.FamilyHistory,
		Remark:           req.Remark,
		Status:           entity.StatusActive,
	}

	// 加密身份证号
	if req.IDCard != "" {
		encrypted, err := s.crypto.Encrypt(req.IDCard)
		if err != nil {
			s.log.Error("Encrypt ID card failed", "error", err)
			return nil, errors.ErrInternal
		}
		patient.IDCardEncrypted = encrypted

		// 检查身份证是否已存在
		exists, err := s.patientRepo.ExistsByIDCard(ctx, encrypted)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, errors.NewWithStatus("ID_CARD_EXISTS", "该身份证号已注册", 409)
		}
	}

	// 创建患者
	if err := s.patientRepo.Create(ctx, patient); err != nil {
		return nil, err
	}

	s.log.Info("Patient created",
		"patient_id", patient.ID,
		"patient_no", patient.PatientNo,
	)

	return s.toDTO(patient), nil
}

// Update 更新患者
func (s *Service) Update(ctx context.Context, id uuid.UUID, req *UpdateRequest) (*PatientDTO, error) {
	patient, err := s.patientRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 更新字段
	if req.Name != nil {
		patient.Name = *req.Name
	}
	if req.Gender != nil {
		patient.Gender = *req.Gender
	}
	if req.BirthDate != nil {
		patient.BirthDate = req.BirthDate
	}
	if req.Phone != nil {
		patient.Phone = *req.Phone
	}
	if req.PhoneBackup != nil {
		patient.PhoneBackup = *req.PhoneBackup
	}
	if req.Email != nil {
		patient.Email = *req.Email
	}
	if req.Address != nil {
		patient.Address = *req.Address
	}
	if req.EmergencyContact != nil {
		patient.EmergencyContact = *req.EmergencyContact
	}
	if req.EmergencyPhone != nil {
		patient.EmergencyPhone = *req.EmergencyPhone
	}
	if req.Allergies != nil {
		patient.Allergies = req.Allergies
	}
	if req.BloodType != nil {
		patient.BloodType = *req.BloodType
	}
	if req.MedicalHistory != nil {
		patient.MedicalHistory = req.MedicalHistory
	}
	if req.FamilyHistory != nil {
		patient.FamilyHistory = req.FamilyHistory
	}
	if req.Remark != nil {
		patient.Remark = *req.Remark
	}
	if req.Status != nil {
		patient.Status = *req.Status
	}

	// 更新身份证号
	if req.IDCard != nil && *req.IDCard != "" {
		encrypted, err := s.crypto.Encrypt(*req.IDCard)
		if err != nil {
			return nil, errors.ErrInternal
		}
		// 检查是否与其他患者重复
		if encrypted != patient.IDCardEncrypted {
			exists, err := s.patientRepo.ExistsByIDCard(ctx, encrypted)
			if err != nil {
				return nil, err
			}
			if exists {
				return nil, errors.NewWithStatus("ID_CARD_EXISTS", "该身份证号已注册", 409)
			}
			patient.IDCardEncrypted = encrypted
		}
	}

	if err := s.patientRepo.Update(ctx, patient); err != nil {
		return nil, err
	}

	s.log.Info("Patient updated", "patient_id", id)

	return s.toDTO(patient), nil
}

// Delete 删除患者
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.patientRepo.Delete(ctx, id); err != nil {
		return err
	}
	s.log.Info("Patient deleted", "patient_id", id)
	return nil
}

// GetByID 根据 ID 获取患者
func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*PatientDTO, error) {
	patient, err := s.patientRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.toDTO(patient), nil
}

// GetByPatientNo 根据患者编号获取
func (s *Service) GetByPatientNo(ctx context.Context, patientNo string) (*PatientDTO, error) {
	patient, err := s.patientRepo.FindByPatientNo(ctx, patientNo)
	if err != nil {
		return nil, err
	}
	return s.toDTO(patient), nil
}

// ListRequest 列表查询请求
type ListRequest struct {
	Keyword    string             `form:"keyword"`
	Gender     *entity.Gender     `form:"gender"`
	Status     *entity.Status     `form:"status"`
	BloodType  *entity.BloodType  `form:"blood_type"`
	HasAllergy *bool              `form:"has_allergy"`
	AgeMin     *int               `form:"age_min"`
	AgeMax     *int               `form:"age_max"`
	Page       int                `form:"page,default=1"`
	Limit      int                `form:"limit,default=20"`
}

// ListResponse 列表响应
type ListResponse struct {
	Items []*PatientDTO `json:"items"`
	Total int64         `json:"total"`
	Page  int           `json:"page"`
	Limit int           `json:"limit"`
}

// List 分页查询
func (s *Service) List(ctx context.Context, req *ListRequest) (*ListResponse, error) {
	filter := &repository.PatientFilter{
		Keyword:    req.Keyword,
		Gender:     req.Gender,
		Status:     req.Status,
		BloodType:  req.BloodType,
		HasAllergy: req.HasAllergy,
		AgeMin:     req.AgeMin,
		AgeMax:     req.AgeMax,
		Page:       req.Page,
		Limit:      req.Limit,
	}

	patients, total, err := s.patientRepo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	items := make([]*PatientDTO, len(patients))
	for i, p := range patients {
		items[i] = s.toDTO(&p)
	}

	return &ListResponse{
		Items: items,
		Total: total,
		Page:  req.Page,
		Limit: req.Limit,
	}, nil
}

// Search 搜索患者
func (s *Service) Search(ctx context.Context, keyword string, limit int) ([]*PatientDTO, error) {
	patients, err := s.patientRepo.Search(ctx, keyword, limit)
	if err != nil {
		return nil, err
	}

	result := make([]*PatientDTO, len(patients))
	for i, p := range patients {
		result[i] = s.toDTO(&p)
	}
	return result, nil
}

// toDTO 转换为 DTO
func (s *Service) toDTO(p *entity.Patient) *PatientDTO {
	idCardMasked := ""
	if p.IDCardEncrypted != "" {
		// 解密后脱敏
		if idCard, err := s.crypto.Decrypt(p.IDCardEncrypted); err == nil {
			idCardMasked = utils.MaskIDCard(idCard)
		}
	}

	return &PatientDTO{
		ID:               p.ID,
		PatientNo:        p.PatientNo,
		Name:             p.Name,
		Gender:           p.Gender,
		BirthDate:        p.BirthDate,
		Age:              p.Age(),
		IDCard:           idCardMasked,
		Phone:            p.Phone,
		PhoneBackup:      p.PhoneBackup,
		Email:            p.Email,
		Address:          p.Address,
		EmergencyContact: p.EmergencyContact,
		EmergencyPhone:   p.EmergencyPhone,
		Allergies:        p.Allergies,
		BloodType:        p.BloodType,
		MedicalHistory:   p.MedicalHistory,
		FamilyHistory:    p.FamilyHistory,
		Status:           p.Status,
		Remark:           p.Remark,
		CreatedAt:        p.CreatedAt,
		UpdatedAt:        p.UpdatedAt,
	}
}
