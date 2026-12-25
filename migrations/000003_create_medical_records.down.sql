-- 000003_create_medical_records.down.sql
-- 删除病历相关表

DROP TRIGGER IF EXISTS update_examinations_updated_at ON examinations;
DROP TRIGGER IF EXISTS update_prescription_items_updated_at ON prescription_items;
DROP TRIGGER IF EXISTS update_prescriptions_updated_at ON prescriptions;
DROP TRIGGER IF EXISTS update_diagnoses_updated_at ON diagnoses;
DROP TRIGGER IF EXISTS update_medical_records_updated_at ON medical_records;

DROP TABLE IF EXISTS examinations;
DROP TABLE IF EXISTS prescription_items;
DROP TABLE IF EXISTS prescriptions;
DROP TABLE IF EXISTS diagnoses;
DROP TABLE IF EXISTS medical_records;
