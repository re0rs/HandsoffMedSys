# 医疗事务处理 Agent 系统 - 设计文档

## 1. 系统架构

### 1.1 整体架构图

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              客户端层 (Client Layer)                         │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐        │
│  │  Web 前端   │  │  移动端 App │  │  第三方系统  │  │  API 调用方  │        │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘        │
└─────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                              网关层 (Gateway Layer)                          │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                         API Gateway (Kong/Traefik)                   │   │
│  │  • 路由转发  • 认证鉴权  • 限流熔断  • 日志追踪  • 协议转换           │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                              服务层 (Service Layer)                          │
│  ┌───────────────────────────────┐  ┌───────────────────────────────┐      │
│  │      病历处理 Agent 服务       │  │     医疗事务管理 Agent 服务    │      │
│  │  ┌─────────┐ ┌─────────┐     │  │  ┌─────────┐ ┌─────────┐     │      │
│  │  │病史整理 │ │病历生成 │     │  │  │预约管理 │ │复诊提醒 │     │      │
│  │  └─────────┘ └─────────┘     │  │  └─────────┘ └─────────┘     │      │
│  │  ┌─────────┐ ┌─────────┐     │  │  ┌─────────┐ ┌─────────┐     │      │
│  │  │出院小结 │ │质控检查 │     │  │  │检查预约 │ │随访管理 │     │      │
│  │  └─────────┘ └─────────┘     │  │  └─────────┘ └─────────┘     │      │
│  └───────────────────────────────┘  │  ┌─────────┐               │      │
│                                     │  │任务分配 │               │      │
│                                     │  └─────────┘               │      │
│                                     └───────────────────────────────┘      │
│  ┌───────────────────────────────────────────────────────────────────┐    │
│  │                        公共服务 (Common Services)                  │    │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐│    │
│  │  │用户服务  │ │通知服务  │ │审计服务  │ │文件服务  │ │配置服务  ││    │
│  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘│    │
│  └───────────────────────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                              AI 能力层 (AI Layer)                            │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐    │
│  │  LLM 服务    │  │  NLU 引擎    │  │  知识图谱    │  │  向量检索    │    │
│  │  (病历生成)  │  │  (意图理解)  │  │  (医疗知识)  │  │  (相似病例)  │    │
│  └──────────────┘  └──────────────┘  └──────────────┘  └──────────────┘    │
└─────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                              数据层 (Data Layer)                             │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐    │
│  │  PostgreSQL  │  │    Redis     │  │  Milvus/     │  │   MinIO      │    │
│  │  (主数据库)  │  │  (缓存/会话) │  │  pgvector    │  │  (文件存储)  │    │
│  └──────────────┘  └──────────────┘  └──────────────┘  └──────────────┘    │
└─────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                              集成层 (Integration Layer)                      │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐    │
│  │   HIS 适配器 │  │   LIS 适配器 │  │  PACS 适配器 │  │  消息队列    │    │
│  │   (门诊住院) │  │   (检验)     │  │   (影像)     │  │  (NATS)      │    │
│  └──────────────┘  └──────────────┘  └──────────────┘  └──────────────┘    │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 1.2 技术选型

| 层级 | 技术选择 | 说明 |
|------|----------|------|
| 语言 | Go 1.21+ | 高性能、易部署、并发优秀 |
| Web 框架 | Gin | 轻量高效的 HTTP 框架 |
| ORM | GORM | 功能丰富的 Go ORM |
| 数据库 | PostgreSQL 15+ | 支持 JSON、全文检索、向量扩展 |
| 缓存 | Redis 7+ | 会话管理、热点数据缓存 |
| 消息队列 | NATS | 轻量级、高性能消息系统 |
| 向量数据库 | pgvector / Milvus | 相似病例检索 |
| 对象存储 | MinIO | 病历文档、影像文件存储 |
| 容器化 | Docker + K8s | 微服务部署和编排 |
| 监控 | Prometheus + Grafana | 性能监控和告警 |
| 日志 | Zap + ELK | 结构化日志和分析 |

---

## 2. 项目结构

```
handoff-med-sys/
├── cmd/                           # 应用入口
│   ├── medical-record/            # 病历处理服务
│   │   └── main.go
│   ├── medical-affairs/           # 医疗事务服务
│   │   └── main.go
│   └── gateway/                   # API 网关
│       └── main.go
│
├── internal/                      # 内部包（不对外暴露）
│   ├── domain/                    # 领域层
│   │   ├── entity/               # 领域实体
│   │   │   ├── patient.go
│   │   │   ├── medical_record.go
│   │   │   ├── appointment.go
│   │   │   └── follow_up.go
│   │   ├── repository/           # 仓储接口
│   │   │   ├── patient_repo.go
│   │   │   ├── record_repo.go
│   │   │   └── appointment_repo.go
│   │   └── service/              # 领域服务
│   │       ├── record_service.go
│   │       └── appointment_service.go
│   │
│   ├── application/              # 应用层
│   │   ├── medical_record/       # 病历处理用例
│   │   │   ├── generate_record.go
│   │   │   ├── generate_discharge.go
│   │   │   └── quality_check.go
│   │   └── medical_affairs/      # 医疗事务用例
│   │       ├── manage_appointment.go
│   │       ├── follow_up_reminder.go
│   │       └── task_assignment.go
│   │
│   ├── infrastructure/           # 基础设施层
│   │   ├── persistence/          # 持久化实现
│   │   │   ├── postgres/
│   │   │   │   ├── patient_repo.go
│   │   │   │   └── record_repo.go
│   │   │   └── redis/
│   │   │       └── cache.go
│   │   ├── external/             # 外部服务适配器
│   │   │   ├── his_adapter.go    # HIS 系统适配
│   │   │   ├── lis_adapter.go    # LIS 系统适配
│   │   │   └── llm_adapter.go    # LLM 服务适配
│   │   ├── messaging/            # 消息队列
│   │   │   └── nats_client.go
│   │   └── notification/         # 通知服务
│   │       ├── sms.go
│   │       └── wechat.go
│   │
│   └── interfaces/               # 接口层
│       ├── api/                  # HTTP API
│       │   ├── handler/
│       │   │   ├── record_handler.go
│       │   │   └── appointment_handler.go
│       │   ├── middleware/
│       │   │   ├── auth.go
│       │   │   ├── logging.go
│       │   │   └── ratelimit.go
│       │   └── router/
│       │       └── router.go
│       └── dto/                  # 数据传输对象
│           ├── request/
│           └── response/
│
├── pkg/                          # 公共包（可对外暴露）
│   ├── errors/                   # 错误处理
│   │   └── errors.go
│   ├── logger/                   # 日志
│   │   └── logger.go
│   ├── validator/                # 参数校验
│   │   └── validator.go
│   ├── utils/                    # 工具函数
│   │   ├── crypto.go
│   │   └── time.go
│   └── config/                   # 配置管理
│       └── config.go
│
├── api/                          # API 定义
│   ├── openapi/                  # OpenAPI 规范
│   │   └── medical-record.yaml
│   └── proto/                    # gRPC 定义（可选）
│       └── medical.proto
│
├── configs/                      # 配置文件
│   ├── config.yaml
│   ├── config.dev.yaml
│   └── config.prod.yaml
│
├── migrations/                   # 数据库迁移
│   ├── 000001_init_schema.up.sql
│   └── 000001_init_schema.down.sql
│
├── scripts/                      # 脚本
│   ├── build.sh
│   └── deploy.sh
│
├── deployments/                  # 部署配置
│   ├── docker/
│   │   └── Dockerfile
│   └── k8s/
│       ├── deployment.yaml
│       └── service.yaml
│
├── docs/                         # 文档
│   └── architecture.md
│
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

---

## 3. 数据模型

### 3.1 核心实体 ER 图

```
┌─────────────────┐       ┌─────────────────┐       ┌─────────────────┐
│     Patient     │       │   MedicalRecord │       │    Diagnosis    │
├─────────────────┤       ├─────────────────┤       ├─────────────────┤
│ id (PK)         │──┐    │ id (PK)         │──┐    │ id (PK)         │
│ patient_no      │  │    │ patient_id (FK) │◄─┘    │ record_id (FK)  │◄─┐
│ name            │  │    │ doctor_id (FK)  │       │ icd_code        │  │
│ gender          │  │    │ visit_type      │       │ diagnosis_name  │  │
│ birth_date      │  │    │ chief_complaint │       │ diagnosis_type  │  │
│ id_card         │  │    │ present_illness │       │ created_at      │  │
│ phone           │  │    │ past_history    │       └─────────────────┘  │
│ allergies       │  │    │ physical_exam   │                            │
│ created_at      │  │    │ status          │───────────────────────────┘
│ updated_at      │  │    │ created_at      │
└─────────────────┘  │    │ updated_at      │
                     │    └─────────────────┘
                     │              │
                     │              ▼
┌─────────────────┐  │    ┌─────────────────┐       ┌─────────────────┐
│     Doctor      │  │    │   Prescription  │       │   Examination   │
├─────────────────┤  │    ├─────────────────┤       ├─────────────────┤
│ id (PK)         │◄─┼────│ id (PK)         │       │ id (PK)         │
│ employee_no     │  │    │ record_id (FK)  │◄──────│ record_id (FK)  │◄──┐
│ name            │  │    │ medicine_name   │       │ exam_type       │   │
│ department_id   │  │    │ dosage          │       │ exam_name       │   │
│ title           │  │    │ frequency       │       │ result          │   │
│ specialties     │  │    │ duration        │       │ report_url      │   │
│ created_at      │  │    │ created_at      │       │ created_at      │   │
└─────────────────┘  │    └─────────────────┘       └─────────────────┘   │
                     │                                                     │
                     │    ┌─────────────────┐       ┌─────────────────┐   │
                     │    │   Appointment   │       │    FollowUp     │   │
                     │    ├─────────────────┤       ├─────────────────┤   │
                     └───►│ id (PK)         │       │ id (PK)         │───┘
                          │ patient_id (FK) │       │ patient_id (FK) │
                          │ doctor_id (FK)  │       │ record_id (FK)  │
                          │ scheduled_at    │       │ scheduled_date  │
                          │ duration        │       │ follow_up_type  │
                          │ status          │       │ status          │
                          │ notes           │       │ result          │
                          │ created_at      │       │ created_at      │
                          └─────────────────┘       └─────────────────┘
```

### 3.2 实体定义

```go
// internal/domain/entity/patient.go
package entity

import (
    "time"
    "github.com/google/uuid"
)

// Patient 患者实体
type Patient struct {
    ID          uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey"`
    PatientNo   string     `json:"patient_no" gorm:"uniqueIndex;not null"`      // 患者编号
    Name        string     `json:"name" gorm:"not null"`                         // 姓名
    Gender      Gender     `json:"gender" gorm:"type:varchar(10)"`              // 性别
    BirthDate   time.Time  `json:"birth_date"`                                   // 出生日期
    IDCard      string     `json:"id_card" gorm:"uniqueIndex"`                  // 身份证号(加密存储)
    Phone       string     `json:"phone"`                                        // 联系电话
    Allergies   []string   `json:"allergies" gorm:"type:jsonb"`                 // 过敏史
    CreatedAt   time.Time  `json:"created_at"`
    UpdatedAt   time.Time  `json:"updated_at"`
}

type Gender string

const (
    GenderMale   Gender = "male"
    GenderFemale Gender = "female"
    GenderOther  Gender = "other"
)

// internal/domain/entity/medical_record.go
package entity

// MedicalRecord 病历实体
type MedicalRecord struct {
    ID              uuid.UUID         `json:"id" gorm:"type:uuid;primaryKey"`
    PatientID       uuid.UUID         `json:"patient_id" gorm:"type:uuid;index;not null"`
    DoctorID        uuid.UUID         `json:"doctor_id" gorm:"type:uuid;index;not null"`
    VisitType       VisitType         `json:"visit_type" gorm:"type:varchar(20)"`       // 就诊类型
    ChiefComplaint  string            `json:"chief_complaint"`                           // 主诉
    PresentIllness  string            `json:"present_illness"`                           // 现病史
    PastHistory     string            `json:"past_history"`                              // 既往史
    PhysicalExam    string            `json:"physical_exam"`                             // 体格检查
    Status          RecordStatus      `json:"status" gorm:"type:varchar(20)"`           // 状态
    AIGeneratedDraft string           `json:"ai_generated_draft"`                        // AI 生成的初稿
    FinalContent    string            `json:"final_content"`                             // 最终确认内容
    ReviewedBy      *uuid.UUID        `json:"reviewed_by" gorm:"type:uuid"`             // 审核医生
    ReviewedAt      *time.Time        `json:"reviewed_at"`                               // 审核时间
    
    // 关联
    Patient      *Patient       `json:"patient,omitempty" gorm:"foreignKey:PatientID"`
    Doctor       *Doctor        `json:"doctor,omitempty" gorm:"foreignKey:DoctorID"`
    Diagnoses    []Diagnosis    `json:"diagnoses,omitempty" gorm:"foreignKey:RecordID"`
    Prescriptions []Prescription `json:"prescriptions,omitempty" gorm:"foreignKey:RecordID"`
    Examinations []Examination  `json:"examinations,omitempty" gorm:"foreignKey:RecordID"`
    
    CreatedAt    time.Time      `json:"created_at"`
    UpdatedAt    time.Time      `json:"updated_at"`
}

type VisitType string

const (
    VisitTypeOutpatient  VisitType = "outpatient"   // 门诊
    VisitTypeInpatient   VisitType = "inpatient"    // 住院
    VisitTypeEmergency   VisitType = "emergency"    // 急诊
)

type RecordStatus string

const (
    RecordStatusDraft     RecordStatus = "draft"      // 草稿
    RecordStatusPending   RecordStatus = "pending"    // 待审核
    RecordStatusApproved  RecordStatus = "approved"   // 已审核
    RecordStatusRejected  RecordStatus = "rejected"   // 已退回
)

// internal/domain/entity/appointment.go
package entity

// Appointment 预约实体
type Appointment struct {
    ID          uuid.UUID         `json:"id" gorm:"type:uuid;primaryKey"`
    PatientID   uuid.UUID         `json:"patient_id" gorm:"type:uuid;index;not null"`
    DoctorID    uuid.UUID         `json:"doctor_id" gorm:"type:uuid;index;not null"`
    ScheduledAt time.Time         `json:"scheduled_at" gorm:"index;not null"`          // 预约时间
    Duration    int               `json:"duration"`                                     // 时长(分钟)
    Status      AppointmentStatus `json:"status" gorm:"type:varchar(20)"`
    Type        AppointmentType   `json:"type" gorm:"type:varchar(20)"`
    Notes       string            `json:"notes"`
    
    Patient     *Patient          `json:"patient,omitempty" gorm:"foreignKey:PatientID"`
    Doctor      *Doctor           `json:"doctor,omitempty" gorm:"foreignKey:DoctorID"`
    
    CreatedAt   time.Time         `json:"created_at"`
    UpdatedAt   time.Time         `json:"updated_at"`
}

type AppointmentStatus string

const (
    AppointmentStatusScheduled  AppointmentStatus = "scheduled"   // 已预约
    AppointmentStatusConfirmed  AppointmentStatus = "confirmed"   // 已确认
    AppointmentStatusCompleted  AppointmentStatus = "completed"   // 已完成
    AppointmentStatusCancelled  AppointmentStatus = "cancelled"   // 已取消
    AppointmentStatusNoShow     AppointmentStatus = "no_show"     // 爽约
)

type AppointmentType string

const (
    AppointmentTypeFirstVisit   AppointmentType = "first_visit"   // 初诊
    AppointmentTypeFollowUp     AppointmentType = "follow_up"     // 复诊
    AppointmentTypeExamination  AppointmentType = "examination"   // 检查
)

// internal/domain/entity/follow_up.go
package entity

// FollowUp 随访实体
type FollowUp struct {
    ID             uuid.UUID       `json:"id" gorm:"type:uuid;primaryKey"`
    PatientID      uuid.UUID       `json:"patient_id" gorm:"type:uuid;index;not null"`
    RecordID       uuid.UUID       `json:"record_id" gorm:"type:uuid;index"`            // 关联病历
    DoctorID       uuid.UUID       `json:"doctor_id" gorm:"type:uuid;index;not null"`
    ScheduledDate  time.Time       `json:"scheduled_date" gorm:"index;not null"`        // 计划随访日期
    FollowUpType   FollowUpType    `json:"follow_up_type" gorm:"type:varchar(20)"`
    Status         FollowUpStatus  `json:"status" gorm:"type:varchar(20)"`
    Content        string          `json:"content"`                                      // 随访内容
    Result         string          `json:"result"`                                       // 随访结果
    RemindedAt     *time.Time      `json:"reminded_at"`                                 // 提醒时间
    CompletedAt    *time.Time      `json:"completed_at"`                                // 完成时间
    
    Patient        *Patient        `json:"patient,omitempty" gorm:"foreignKey:PatientID"`
    Doctor         *Doctor         `json:"doctor,omitempty" gorm:"foreignKey:DoctorID"`
    
    CreatedAt      time.Time       `json:"created_at"`
    UpdatedAt      time.Time       `json:"updated_at"`
}

type FollowUpType string

const (
    FollowUpTypePhone    FollowUpType = "phone"     // 电话随访
    FollowUpTypeOnsite   FollowUpType = "onsite"    // 门诊随访
    FollowUpTypeOnline   FollowUpType = "online"    // 线上随访
)

type FollowUpStatus string

const (
    FollowUpStatusPending   FollowUpStatus = "pending"    // 待随访
    FollowUpStatusReminded  FollowUpStatus = "reminded"   // 已提醒
    FollowUpStatusCompleted FollowUpStatus = "completed"  // 已完成
    FollowUpStatusMissed    FollowUpStatus = "missed"     // 已错过
)
```

---

## 4. API 设计

### 4.1 API 规范

遵循 RESTful 设计原则，参考 `backend-patterns.md` 中的最佳实践：

- 资源命名使用复数形式
- 使用标准 HTTP 方法
- 统一响应格式
- 完善的错误处理

### 4.2 统一响应格式

```go
// pkg/response/response.go
package response

// Response 统一响应结构
type Response struct {
    Success bool        `json:"success"`
    Data    interface{} `json:"data,omitempty"`
    Error   *ErrorInfo  `json:"error,omitempty"`
    Meta    *Meta       `json:"meta,omitempty"`
}

type ErrorInfo struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Details []string `json:"details,omitempty"`
}

type Meta struct {
    Total  int64 `json:"total"`
    Page   int   `json:"page"`
    Limit  int   `json:"limit"`
}
```

### 4.3 病历处理 API

```yaml
# 病历相关接口
paths:
  /api/v1/medical-records:
    get:
      summary: 获取病历列表
      parameters:
        - name: patient_id
          in: query
          schema:
            type: string
            format: uuid
        - name: doctor_id
          in: query
          schema:
            type: string
            format: uuid
        - name: status
          in: query
          schema:
            type: string
            enum: [draft, pending, approved, rejected]
        - name: page
          in: query
          schema:
            type: integer
            default: 1
        - name: limit
          in: query
          schema:
            type: integer
            default: 20
      responses:
        '200':
          description: 成功
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/MedicalRecordListResponse'
    
    post:
      summary: 创建病历
      requestBody:
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/CreateMedicalRecordRequest'
      responses:
        '201':
          description: 创建成功

  /api/v1/medical-records/{id}:
    get:
      summary: 获取病历详情
    put:
      summary: 更新病历
    delete:
      summary: 删除病历（软删除）

  /api/v1/medical-records/{id}/generate-draft:
    post:
      summary: AI 生成病历初稿
      description: 根据患者信息和本次就诊数据，使用 AI 生成病历初稿
      requestBody:
        content:
          application/json:
            schema:
              type: object
              properties:
                chief_complaint:
                  type: string
                  description: 主诉
                present_illness:
                  type: string
                  description: 现病史
                physical_exam:
                  type: string
                  description: 体格检查
      responses:
        '200':
          description: 生成成功
          content:
            application/json:
              schema:
                type: object
                properties:
                  success:
                    type: boolean
                  data:
                    type: object
                    properties:
                      draft_content:
                        type: string
                      suggestions:
                        type: array
                        items:
                          type: string

  /api/v1/medical-records/{id}/review:
    post:
      summary: 审核病历
      requestBody:
        content:
          application/json:
            schema:
              type: object
              properties:
                action:
                  type: string
                  enum: [approve, reject]
                comments:
                  type: string
      responses:
        '200':
          description: 审核完成

  /api/v1/medical-records/{id}/quality-check:
    post:
      summary: 病历质控检查
      responses:
        '200':
          description: 检查完成
          content:
            application/json:
              schema:
                type: object
                properties:
                  success:
                    type: boolean
                  data:
                    type: object
                    properties:
                      passed:
                        type: boolean
                      issues:
                        type: array
                        items:
                          type: object
                          properties:
                            field:
                              type: string
                            level:
                              type: string
                              enum: [error, warning, info]
                            message:
                              type: string

  /api/v1/patients/{patient_id}/history:
    get:
      summary: 获取患者历史病史
      description: 整合患者的历史就诊、检查、用药等信息
      parameters:
        - name: patient_id
          in: path
          required: true
          schema:
            type: string
            format: uuid
        - name: start_date
          in: query
          schema:
            type: string
            format: date
        - name: end_date
          in: query
          schema:
            type: string
            format: date
        - name: category
          in: query
          schema:
            type: string
            enum: [all, diagnosis, examination, prescription]
      responses:
        '200':
          description: 成功

  /api/v1/discharge-summaries:
    post:
      summary: 生成出院小结
      requestBody:
        content:
          application/json:
            schema:
              type: object
              properties:
                record_id:
                  type: string
                  format: uuid
                admission_date:
                  type: string
                  format: date
                discharge_date:
                  type: string
                  format: date
      responses:
        '200':
          description: 生成成功
```

### 4.4 医疗事务 API

```yaml
# 预约管理
paths:
  /api/v1/appointments:
    get:
      summary: 获取预约列表
      parameters:
        - name: doctor_id
          in: query
          schema:
            type: string
            format: uuid
        - name: date
          in: query
          schema:
            type: string
            format: date
        - name: status
          in: query
          schema:
            type: string
    
    post:
      summary: 创建预约

  /api/v1/appointments/{id}:
    get:
      summary: 获取预约详情
    patch:
      summary: 更新预约
    delete:
      summary: 取消预约

  /api/v1/doctors/{doctor_id}/schedule:
    get:
      summary: 获取医生排班
    put:
      summary: 设置排班时间

  /api/v1/doctors/{doctor_id}/available-slots:
    get:
      summary: 获取可预约时段

# 随访管理
  /api/v1/follow-ups:
    get:
      summary: 获取随访列表
    post:
      summary: 创建随访计划

  /api/v1/follow-ups/{id}:
    get:
      summary: 获取随访详情
    patch:
      summary: 更新随访
    
  /api/v1/follow-ups/{id}/complete:
    post:
      summary: 完成随访
      requestBody:
        content:
          application/json:
            schema:
              type: object
              properties:
                result:
                  type: string
                notes:
                  type: string
                next_follow_up_date:
                  type: string
                  format: date

  /api/v1/follow-ups/reminders:
    get:
      summary: 获取待提醒的随访
    post:
      summary: 发送随访提醒

# 任务管理
  /api/v1/tasks:
    get:
      summary: 获取任务列表
    post:
      summary: 创建任务

  /api/v1/tasks/{id}/assign:
    post:
      summary: 分配任务

  /api/v1/tasks/{id}/complete:
    post:
      summary: 完成任务

  /api/v1/doctors/{doctor_id}/workload:
    get:
      summary: 获取医生工作负载
```

---

## 5. 核心流程

### 5.1 病历生成流程

```
┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐
│  医生    │    │  API     │    │  病历    │    │   LLM    │    │  数据库  │
│          │    │  Gateway │    │  服务    │    │  服务    │    │          │
└────┬─────┘    └────┬─────┘    └────┬─────┘    └────┬─────┘    └────┬─────┘
     │               │               │               │               │
     │ 1.输入主诉等  │               │               │               │
     │──────────────>│               │               │               │
     │               │ 2.转发请求    │               │               │
     │               │──────────────>│               │               │
     │               │               │ 3.获取患者历史│               │
     │               │               │──────────────────────────────>│
     │               │               │<──────────────────────────────│
     │               │               │               │               │
     │               │               │ 4.组装Prompt  │               │
     │               │               │──────────────>│               │
     │               │               │               │ 5.生成初稿    │
     │               │               │<──────────────│               │
     │               │               │               │               │
     │               │ 6.返回初稿    │               │               │
     │<──────────────│<──────────────│               │               │
     │               │               │               │               │
     │ 7.编辑确认    │               │               │               │
     │──────────────>│               │               │               │
     │               │ 8.保存病历    │               │               │
     │               │──────────────>│               │               │
     │               │               │──────────────────────────────>│
     │               │               │<──────────────────────────────│
     │               │               │               │               │
     │ 9.保存成功    │               │               │               │
     │<──────────────│<──────────────│               │               │
     │               │               │               │               │
```

### 5.2 复诊提醒流程

```
┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐
│  定时    │    │  随访    │    │  通知    │    │  消息    │    │  患者    │
│  调度器  │    │  服务    │    │  服务    │    │  队列    │    │          │
└────┬─────┘    └────┬─────┘    └────┬─────┘    └────┬─────┘    └────┬─────┘
     │               │               │               │               │
     │ 1.触发检查    │               │               │               │
     │──────────────>│               │               │               │
     │               │ 2.查询待提醒  │               │               │
     │               │──────────────>│               │               │
     │               │<──────────────│               │               │
     │               │               │               │               │
     │               │ 3.生成提醒    │               │               │
     │               │──────────────>│               │               │
     │               │               │ 4.发送消息    │               │
     │               │               │──────────────>│               │
     │               │               │               │ 5.短信/微信   │
     │               │               │               │──────────────>│
     │               │               │               │               │
     │               │ 6.更新状态    │               │               │
     │               │──────────────>│               │               │
     │               │               │               │               │
```

---

## 6. 安全设计

### 6.1 认证授权

```go
// internal/interfaces/api/middleware/auth.go
package middleware

import (
    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
)

// Claims JWT 载荷
type Claims struct {
    UserID     string   `json:"user_id"`
    EmployeeNo string   `json:"employee_no"`
    Role       string   `json:"role"`
    Permissions []string `json:"permissions"`
    jwt.RegisteredClaims
}

// AuthMiddleware 认证中间件
func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")
        if token == "" {
            c.AbortWithStatusJSON(401, gin.H{
                "success": false,
                "error": gin.H{
                    "code": "UNAUTHORIZED",
                    "message": "Missing authorization token",
                },
            })
            return
        }
        
        claims, err := validateToken(token)
        if err != nil {
            c.AbortWithStatusJSON(401, gin.H{
                "success": false,
                "error": gin.H{
                    "code": "INVALID_TOKEN",
                    "message": "Invalid or expired token",
                },
            })
            return
        }
        
        c.Set("user", claims)
        c.Next()
    }
}

// RequirePermission 权限检查中间件
func RequirePermission(permission string) gin.HandlerFunc {
    return func(c *gin.Context) {
        claims := c.MustGet("user").(*Claims)
        
        for _, p := range claims.Permissions {
            if p == permission || p == "admin" {
                c.Next()
                return
            }
        }
        
        c.AbortWithStatusJSON(403, gin.H{
            "success": false,
            "error": gin.H{
                "code": "FORBIDDEN",
                "message": "Insufficient permissions",
            },
        })
    }
}
```

### 6.2 数据加密

```go
// pkg/utils/crypto.go
package utils

import (
    "crypto/aes"
    "crypto/cipher"
    "crypto/rand"
    "encoding/base64"
    "io"
)

// Encrypt 加密敏感数据（如身份证号）
func Encrypt(plaintext string, key []byte) (string, error) {
    block, err := aes.NewCipher(key)
    if err != nil {
        return "", err
    }

    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return "", err
    }

    nonce := make([]byte, gcm.NonceSize())
    if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
        return "", err
    }

    ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
    return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt 解密敏感数据
func Decrypt(ciphertext string, key []byte) (string, error) {
    data, err := base64.StdEncoding.DecodeString(ciphertext)
    if err != nil {
        return "", err
    }

    block, err := aes.NewCipher(key)
    if err != nil {
        return "", err
    }

    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return "", err
    }

    nonceSize := gcm.NonceSize()
    nonce, ciphertextBytes := data[:nonceSize], data[nonceSize:]

    plaintext, err := gcm.Open(nil, nonce, ciphertextBytes, nil)
    if err != nil {
        return "", err
    }

    return string(plaintext), nil
}
```

### 6.3 审计日志

```go
// internal/infrastructure/audit/audit.go
package audit

import (
    "context"
    "time"
    "github.com/google/uuid"
)

// AuditLog 审计日志
type AuditLog struct {
    ID         uuid.UUID  `json:"id"`
    UserID     uuid.UUID  `json:"user_id"`
    Action     string     `json:"action"`      // CREATE, READ, UPDATE, DELETE
    Resource   string     `json:"resource"`    // medical_record, appointment, etc.
    ResourceID uuid.UUID  `json:"resource_id"`
    OldValue   string     `json:"old_value"`   // JSON
    NewValue   string     `json:"new_value"`   // JSON
    IPAddress  string     `json:"ip_address"`
    UserAgent  string     `json:"user_agent"`
    CreatedAt  time.Time  `json:"created_at"`
}

// AuditLogger 审计日志记录器接口
type AuditLogger interface {
    Log(ctx context.Context, log *AuditLog) error
}

// LogAction 记录操作日志的辅助函数
func LogAction(ctx context.Context, logger AuditLogger, action, resource string, resourceID uuid.UUID, oldValue, newValue interface{}) error {
    log := &AuditLog{
        ID:         uuid.New(),
        UserID:     getUserFromContext(ctx),
        Action:     action,
        Resource:   resource,
        ResourceID: resourceID,
        OldValue:   toJSON(oldValue),
        NewValue:   toJSON(newValue),
        IPAddress:  getIPFromContext(ctx),
        UserAgent:  getUserAgentFromContext(ctx),
        CreatedAt:  time.Now(),
    }
    return logger.Log(ctx, log)
}
```

---

## 7. AI 集成设计

### 7.1 LLM 服务接口

```go
// internal/infrastructure/external/llm_adapter.go
package external

import (
    "context"
)

// LLMService LLM 服务接口
type LLMService interface {
    // GenerateMedicalRecord 生成病历内容
    GenerateMedicalRecord(ctx context.Context, req *GenerateRecordRequest) (*GenerateRecordResponse, error)
    
    // GenerateDischargeSummary 生成出院小结
    GenerateDischargeSummary(ctx context.Context, req *DischargeSummaryRequest) (*DischargeSummaryResponse, error)
    
    // QualityCheck 病历质控检查
    QualityCheck(ctx context.Context, req *QualityCheckRequest) (*QualityCheckResponse, error)
}

// GenerateRecordRequest 生成病历请求
type GenerateRecordRequest struct {
    PatientInfo     PatientInfo     `json:"patient_info"`
    ChiefComplaint  string          `json:"chief_complaint"`
    PresentIllness  string          `json:"present_illness"`
    PhysicalExam    string          `json:"physical_exam"`
    PastHistory     []HistoryRecord `json:"past_history"`
    Examinations    []Examination   `json:"examinations"`
}

// GenerateRecordResponse 生成病历响应
type GenerateRecordResponse struct {
    DraftContent string   `json:"draft_content"`
    Suggestions  []string `json:"suggestions"`
    Confidence   float64  `json:"confidence"`
}

// OpenAIAdapter OpenAI 适配器实现
type OpenAIAdapter struct {
    apiKey  string
    baseURL string
    model   string
}

func NewOpenAIAdapter(apiKey, baseURL, model string) *OpenAIAdapter {
    return &OpenAIAdapter{
        apiKey:  apiKey,
        baseURL: baseURL,
        model:   model,
    }
}

func (a *OpenAIAdapter) GenerateMedicalRecord(ctx context.Context, req *GenerateRecordRequest) (*GenerateRecordResponse, error) {
    // 构建 Prompt
    prompt := buildMedicalRecordPrompt(req)
    
    // 调用 OpenAI API
    response, err := a.callAPI(ctx, prompt)
    if err != nil {
        return nil, err
    }
    
    // 解析响应
    return parseRecordResponse(response)
}
```

### 7.2 Prompt 模板

```go
// internal/infrastructure/external/prompts.go
package external

const medicalRecordPromptTemplate = `
你是一位经验丰富的医疗文书专家，请根据以下信息生成规范的门诊病历。

## 患者信息
- 姓名：{{.PatientInfo.Name}}
- 性别：{{.PatientInfo.Gender}}
- 年龄：{{.PatientInfo.Age}}岁
- 过敏史：{{.PatientInfo.Allergies}}

## 本次就诊信息
- 主诉：{{.ChiefComplaint}}
- 现病史：{{.PresentIllness}}
- 体格检查：{{.PhysicalExam}}

## 既往病史
{{range .PastHistory}}
- {{.Date}}: {{.Diagnosis}} - {{.Treatment}}
{{end}}

## 本次检查结果
{{range .Examinations}}
- {{.Name}}: {{.Result}}
{{end}}

请生成包含以下内容的病历：
1. 主诉（精炼概括）
2. 现病史（详细描述）
3. 既往史
4. 体格检查
5. 辅助检查
6. 初步诊断
7. 处理意见

要求：
- 使用规范的医学术语
- 逻辑清晰，条理分明
- 重要信息不遗漏
- 符合病历书写规范
`
```

---

## 8. 部署架构

```yaml
# deployments/k8s/deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: medical-record-service
  labels:
    app: medical-record
spec:
  replicas: 3
  selector:
    matchLabels:
      app: medical-record
  template:
    metadata:
      labels:
        app: medical-record
    spec:
      containers:
      - name: medical-record
        image: handoff-med-sys/medical-record:latest
        ports:
        - containerPort: 8080
        env:
        - name: DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: db-credentials
              key: url
        - name: REDIS_URL
          valueFrom:
            secretKeyRef:
              name: redis-credentials
              key: url
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
```
