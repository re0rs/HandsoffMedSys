-- 000003_create_medical_records.up.sql
-- 创建病历相关表

-- 病历表
CREATE TABLE IF NOT EXISTS medical_records (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    record_no VARCHAR(50) NOT NULL UNIQUE,
    patient_id UUID NOT NULL REFERENCES patients(id),
    doctor_id UUID NOT NULL REFERENCES doctors(id),
    department_id UUID NOT NULL REFERENCES departments(id),
    visit_type VARCHAR(20) NOT NULL,
    visit_time TIMESTAMP WITH TIME ZONE NOT NULL,
    
    -- 病历内容
    chief_complaint VARCHAR(500),
    present_illness TEXT,
    past_history TEXT,
    personal_history TEXT,
    family_history TEXT,
    allergy_history TEXT,
    physical_exam TEXT,
    auxiliary_exam TEXT,
    primary_diagnosis VARCHAR(500),
    treatment_plan TEXT,
    doctor_advice TEXT,
    
    -- AI 生成相关
    ai_generated_draft TEXT,
    ai_confidence DECIMAL(5,2),
    ai_suggestions JSONB DEFAULT '[]',
    
    -- 状态和审核
    status VARCHAR(20) DEFAULT 'draft',
    reviewed_by UUID REFERENCES doctors(id),
    reviewed_at TIMESTAMP WITH TIME ZONE,
    review_comments VARCHAR(1000),
    
    -- 质控相关
    quality_score INTEGER,
    quality_checked_at TIMESTAMP WITH TIME ZONE,
    quality_issues JSONB DEFAULT '[]',
    
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_medical_records_patient_id ON medical_records(patient_id);
CREATE INDEX idx_medical_records_doctor_id ON medical_records(doctor_id);
CREATE INDEX idx_medical_records_department_id ON medical_records(department_id);
CREATE INDEX idx_medical_records_visit_time ON medical_records(visit_time);
CREATE INDEX idx_medical_records_status ON medical_records(status);
CREATE INDEX idx_medical_records_deleted_at ON medical_records(deleted_at);

-- 诊断表
CREATE TABLE IF NOT EXISTS diagnoses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    record_id UUID NOT NULL REFERENCES medical_records(id),
    patient_id UUID NOT NULL REFERENCES patients(id),
    icd_code VARCHAR(20),
    diagnosis_name VARCHAR(500) NOT NULL,
    diagnosis_type VARCHAR(20),
    is_primary BOOLEAN DEFAULT FALSE,
    is_confirmed BOOLEAN DEFAULT FALSE,
    basis TEXT,
    remark VARCHAR(500),
    sort INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_diagnoses_record_id ON diagnoses(record_id);
CREATE INDEX idx_diagnoses_patient_id ON diagnoses(patient_id);
CREATE INDEX idx_diagnoses_icd_code ON diagnoses(icd_code);
CREATE INDEX idx_diagnoses_deleted_at ON diagnoses(deleted_at);

-- 处方表
CREATE TABLE IF NOT EXISTS prescriptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    record_id UUID NOT NULL REFERENCES medical_records(id),
    patient_id UUID NOT NULL REFERENCES patients(id),
    doctor_id UUID NOT NULL REFERENCES doctors(id),
    prescription_no VARCHAR(50) UNIQUE,
    type VARCHAR(20),
    status VARCHAR(20) DEFAULT 'pending',
    total_amount DECIMAL(10,2),
    valid_days INTEGER DEFAULT 3,
    remark VARCHAR(500),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_prescriptions_record_id ON prescriptions(record_id);
CREATE INDEX idx_prescriptions_patient_id ON prescriptions(patient_id);
CREATE INDEX idx_prescriptions_doctor_id ON prescriptions(doctor_id);
CREATE INDEX idx_prescriptions_status ON prescriptions(status);
CREATE INDEX idx_prescriptions_deleted_at ON prescriptions(deleted_at);

-- 处方明细表
CREATE TABLE IF NOT EXISTS prescription_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    prescription_id UUID NOT NULL REFERENCES prescriptions(id),
    medicine_code VARCHAR(50) NOT NULL,
    medicine_name VARCHAR(200) NOT NULL,
    specification VARCHAR(100),
    dosage VARCHAR(100) NOT NULL,
    frequency VARCHAR(100) NOT NULL,
    route VARCHAR(50),
    duration VARCHAR(50),
    quantity INTEGER NOT NULL,
    unit VARCHAR(20),
    unit_price DECIMAL(10,2),
    amount DECIMAL(10,2),
    instructions VARCHAR(500),
    remark VARCHAR(200),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_prescription_items_prescription_id ON prescription_items(prescription_id);
CREATE INDEX idx_prescription_items_deleted_at ON prescription_items(deleted_at);

-- 检查记录表
CREATE TABLE IF NOT EXISTS examinations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    record_id UUID NOT NULL REFERENCES medical_records(id),
    patient_id UUID NOT NULL REFERENCES patients(id),
    exam_type VARCHAR(50) NOT NULL,
    exam_name VARCHAR(200) NOT NULL,
    exam_code VARCHAR(50),
    exam_time TIMESTAMP WITH TIME ZONE,
    status VARCHAR(20) DEFAULT 'pending',
    result TEXT,
    conclusion TEXT,
    is_abnormal BOOLEAN DEFAULT FALSE,
    report_url VARCHAR(500),
    reported_by UUID REFERENCES doctors(id),
    reported_at TIMESTAMP WITH TIME ZONE,
    remark VARCHAR(500),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_examinations_record_id ON examinations(record_id);
CREATE INDEX idx_examinations_patient_id ON examinations(patient_id);
CREATE INDEX idx_examinations_exam_type ON examinations(exam_type);
CREATE INDEX idx_examinations_status ON examinations(status);
CREATE INDEX idx_examinations_deleted_at ON examinations(deleted_at);

-- 更新时间触发器
CREATE TRIGGER update_medical_records_updated_at
    BEFORE UPDATE ON medical_records
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_diagnoses_updated_at
    BEFORE UPDATE ON diagnoses
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_prescriptions_updated_at
    BEFORE UPDATE ON prescriptions
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_prescription_items_updated_at
    BEFORE UPDATE ON prescription_items
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_examinations_updated_at
    BEFORE UPDATE ON examinations
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
