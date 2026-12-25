-- 预约表
CREATE TABLE IF NOT EXISTS appointments (
    id UUID PRIMARY KEY,
    patient_id UUID NOT NULL,
    doctor_id UUID NOT NULL,
    department_id UUID NOT NULL,
    type VARCHAR(50) NOT NULL DEFAULT 'first_visit',
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    appointment_date DATE NOT NULL,
    time_slot VARCHAR(20) NOT NULL,
    reason TEXT,
    notes TEXT,
    source_record_id UUID,
    queue_number INTEGER DEFAULT 0,
    checked_in_at TIMESTAMP,
    completed_at TIMESTAMP,
    cancelled_at TIMESTAMP,
    cancel_reason TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT fk_appointments_patient FOREIGN KEY (patient_id) REFERENCES patients(id) ON DELETE CASCADE,
    CONSTRAINT fk_appointments_doctor FOREIGN KEY (doctor_id) REFERENCES doctors(id) ON DELETE CASCADE,
    CONSTRAINT fk_appointments_department FOREIGN KEY (department_id) REFERENCES departments(id) ON DELETE CASCADE,
    CONSTRAINT fk_appointments_source_record FOREIGN KEY (source_record_id) REFERENCES medical_records(id) ON DELETE SET NULL
);

-- 预约索引
CREATE INDEX idx_appointments_patient_id ON appointments(patient_id);
CREATE INDEX idx_appointments_doctor_id ON appointments(doctor_id);
CREATE INDEX idx_appointments_department_id ON appointments(department_id);
CREATE INDEX idx_appointments_date ON appointments(appointment_date);
CREATE INDEX idx_appointments_status ON appointments(status);
CREATE INDEX idx_appointments_doctor_date ON appointments(doctor_id, appointment_date);

-- 复诊提醒表
CREATE TABLE IF NOT EXISTS follow_ups (
    id UUID PRIMARY KEY,
    patient_id UUID NOT NULL,
    doctor_id UUID NOT NULL,
    record_id UUID NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    priority VARCHAR(20) NOT NULL DEFAULT 'normal',
    follow_up_date DATE NOT NULL,
    reminder_date DATE NOT NULL,
    reminder_type VARCHAR(20) NOT NULL DEFAULT 'sms',
    reason TEXT,
    instructions TEXT,
    notes TEXT,
    appointment_id UUID,
    reminder_sent_at TIMESTAMP,
    reminder_count INTEGER DEFAULT 0,
    patient_confirmed BOOLEAN DEFAULT FALSE,
    confirmed_at TIMESTAMP,
    completed_at TIMESTAMP,
    cancelled_at TIMESTAMP,
    cancel_reason TEXT,
    created_by UUID NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT fk_follow_ups_patient FOREIGN KEY (patient_id) REFERENCES patients(id) ON DELETE CASCADE,
    CONSTRAINT fk_follow_ups_doctor FOREIGN KEY (doctor_id) REFERENCES doctors(id) ON DELETE CASCADE,
    CONSTRAINT fk_follow_ups_record FOREIGN KEY (record_id) REFERENCES medical_records(id) ON DELETE CASCADE,
    CONSTRAINT fk_follow_ups_appointment FOREIGN KEY (appointment_id) REFERENCES appointments(id) ON DELETE SET NULL,
    CONSTRAINT fk_follow_ups_created_by FOREIGN KEY (created_by) REFERENCES doctors(id) ON DELETE CASCADE
);

-- 复诊提醒索引
CREATE INDEX idx_follow_ups_patient_id ON follow_ups(patient_id);
CREATE INDEX idx_follow_ups_doctor_id ON follow_ups(doctor_id);
CREATE INDEX idx_follow_ups_record_id ON follow_ups(record_id);
CREATE INDEX idx_follow_ups_status ON follow_ups(status);
CREATE INDEX idx_follow_ups_follow_up_date ON follow_ups(follow_up_date);
CREATE INDEX idx_follow_ups_reminder_date ON follow_ups(reminder_date);
CREATE INDEX idx_follow_ups_priority ON follow_ups(priority);

-- 预约类型约束
ALTER TABLE appointments ADD CONSTRAINT chk_appointment_type 
    CHECK (type IN ('first_visit', 'follow_up', 'recheck', 'consultation', 'emergency'));

-- 预约状态约束
ALTER TABLE appointments ADD CONSTRAINT chk_appointment_status 
    CHECK (status IN ('pending', 'confirmed', 'checked_in', 'completed', 'cancelled', 'no_show'));

-- 复诊状态约束
ALTER TABLE follow_ups ADD CONSTRAINT chk_follow_up_status 
    CHECK (status IN ('pending', 'sent', 'scheduled', 'completed', 'cancelled', 'expired'));

-- 复诊优先级约束
ALTER TABLE follow_ups ADD CONSTRAINT chk_follow_up_priority 
    CHECK (priority IN ('low', 'normal', 'high', 'urgent'));

-- 提醒类型约束
ALTER TABLE follow_ups ADD CONSTRAINT chk_reminder_type 
    CHECK (reminder_type IN ('sms', 'call', 'app', 'wechat'));

-- 添加注释
COMMENT ON TABLE appointments IS '预约表';
COMMENT ON COLUMN appointments.type IS '预约类型: first_visit-初诊, follow_up-复诊, recheck-复查, consultation-会诊, emergency-急诊';
COMMENT ON COLUMN appointments.status IS '状态: pending-待确认, confirmed-已确认, checked_in-已签到, completed-已完成, cancelled-已取消, no_show-爽约';
COMMENT ON COLUMN appointments.time_slot IS '时间段，如 09:00-09:30';
COMMENT ON COLUMN appointments.queue_number IS '排队号';

COMMENT ON TABLE follow_ups IS '复诊提醒表';
COMMENT ON COLUMN follow_ups.priority IS '优先级: low-低, normal-普通, high-高, urgent-紧急';
COMMENT ON COLUMN follow_ups.status IS '状态: pending-待提醒, sent-已发送, scheduled-已预约, completed-已完成, cancelled-已取消, expired-已过期';
COMMENT ON COLUMN follow_ups.reminder_type IS '提醒方式: sms-短信, call-电话, app-APP推送, wechat-微信';
