-- 000001_init_schema.up.sql
-- 初始化数据库 Schema

-- 启用 UUID 扩展
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- 科室表
CREATE TABLE IF NOT EXISTS departments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    parent_id UUID REFERENCES departments(id),
    level INTEGER DEFAULT 1,
    sort INTEGER DEFAULT 0,
    status VARCHAR(20) DEFAULT 'active',
    description VARCHAR(500),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_departments_parent_id ON departments(parent_id);
CREATE INDEX idx_departments_status ON departments(status);
CREATE INDEX idx_departments_deleted_at ON departments(deleted_at);

-- 医生/用户表
CREATE TABLE IF NOT EXISTS doctors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_no VARCHAR(50) NOT NULL UNIQUE,
    username VARCHAR(50) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    name VARCHAR(50) NOT NULL,
    gender VARCHAR(10),
    phone VARCHAR(20),
    email VARCHAR(100),
    avatar VARCHAR(255),
    department_id UUID NOT NULL REFERENCES departments(id),
    title VARCHAR(50),
    role VARCHAR(20) DEFAULT 'doctor',
    specialties JSONB DEFAULT '[]',
    bio VARCHAR(1000),
    status VARCHAR(20) DEFAULT 'active',
    last_login_at TIMESTAMP WITH TIME ZONE,
    last_login_ip VARCHAR(50),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_doctors_department_id ON doctors(department_id);
CREATE INDEX idx_doctors_role ON doctors(role);
CREATE INDEX idx_doctors_status ON doctors(status);
CREATE INDEX idx_doctors_deleted_at ON doctors(deleted_at);

-- 插入默认科室数据
INSERT INTO departments (code, name, level, sort, description) VALUES
('ADMIN', '行政管理', 1, 0, '医院行政管理部门'),
('INTERNAL', '内科', 1, 1, '内科系统'),
('SURGERY', '外科', 1, 2, '外科系统'),
('PEDIATRICS', '儿科', 1, 3, '儿童疾病诊疗'),
('OBSTETRICS', '妇产科', 1, 4, '妇产科诊疗'),
('EMERGENCY', '急诊科', 1, 5, '急诊医学科');

-- 插入默认管理员账号 (密码: admin123)
-- 密码使用 bcrypt 加密，cost=10
INSERT INTO doctors (employee_no, username, password, name, gender, department_id, title, role, status)
SELECT 
    'ADMIN001',
    'admin',
    '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZRGdjGj/n3.xLRkCYpZPLzMJT.3Hy',
    '系统管理员',
    'male',
    id,
    'chief',
    'admin',
    'active'
FROM departments WHERE code = 'ADMIN';

-- 更新时间触发器函数
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- 为表添加更新时间触发器
CREATE TRIGGER update_departments_updated_at
    BEFORE UPDATE ON departments
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_doctors_updated_at
    BEFORE UPDATE ON doctors
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
