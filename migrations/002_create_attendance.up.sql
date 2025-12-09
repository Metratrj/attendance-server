CREATE TYPE attendance_status AS ENUM ('PRESENT', 'LATE');

CREATE TABLE attendance_records (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    student_id UUID NOT NULL REFERENCES students(id),
    login_time TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    status attendance_status NOT NULL,
    is_relogin BOOLEAN NOT NULL DEFAULT FALSE,
    session_token VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_attendance_student_date ON attendance_records(student_id, login_time);
