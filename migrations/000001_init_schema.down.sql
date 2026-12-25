-- 000001_init_schema.down.sql
-- 回滚初始化 Schema

-- 删除触发器
DROP TRIGGER IF EXISTS update_doctors_updated_at ON doctors;
DROP TRIGGER IF EXISTS update_departments_updated_at ON departments;

-- 删除函数
DROP FUNCTION IF EXISTS update_updated_at_column();

-- 删除表（注意顺序，先删除有外键依赖的表）
DROP TABLE IF EXISTS doctors;
DROP TABLE IF EXISTS departments;
