-- 000002_create_patients.up.sql
-- 创建患者表

CREATE TABLE IF NOT EXISTS patients (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    patient_no VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(50) NOT NULL,
    gender VARCHAR(10),
    birth_date DATE,
    id_card VARCHAR(255),                                    -- 加密存储
    phone VARCHAR(20),
    phone_backup VARCHAR(20),
    email VARCHAR(100),
    address VARCHAR(500),
    emergency_contact VARCHAR(50),
    emergency_phone VARCHAR(20),
    allergies JSONB DEFAULT '[]',
    blood_type VARCHAR(10),
    medical_history JSONB DEFAULT '[]',
    family_history JSONB DEFAULT '[]',
    status VARCHAR(20) DEFAULT 'active',
    remark VARCHAR(1000),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

-- 索引
CREATE INDEX idx_patients_phone ON patients(phone);
CREATE INDEX idx_patients_status ON patients(status);
CREATE INDEX idx_patients_deleted_at ON patients(deleted_at);
CREATE INDEX idx_patients_name ON patients(name);
CREATE INDEX idx_patients_birth_date ON patients(birth_date);

-- 全文搜索索引（可选）
-- CREATE INDEX idx_patients_search ON patients USING gin(to_tsvector('simple', name || ' ' || patient_no));

-- 更新时间触发器
CREATE TRIGGER update_patients_updated_at
    BEFORE UPDATE ON patients
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- 插入一些测试数据
INSERT INTO patients (patient_no, name, gender, birth_date, phone, blood_type, allergies, medical_history, status) VALUES
('P202401010001', '张三', 'male', '1985-03-15', '13800138001', 'A', '["青霉素"]', '["高血压"]', 'active'),
('P202401010002', '李四', 'female', '1990-07-22', '13800138002', 'B', '[]', '[]', 'active'),
('P202401010003', '王五', 'male', '1978-11-08', '13800138003', 'O', '["磺胺类药物", "海鲜"]', '["糖尿病", "冠心病"]', 'active');
