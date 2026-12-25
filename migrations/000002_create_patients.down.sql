-- 000002_create_patients.down.sql
-- 删除患者表

DROP TRIGGER IF EXISTS update_patients_updated_at ON patients;
DROP TABLE IF EXISTS patients;
