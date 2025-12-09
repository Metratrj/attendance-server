# Data Model: Attendance Login Server

## Conceptual Model

### Entities

#### Student

Represents a student authorized to log in.

- **Identity**: Unique `ID` (UUID) and `Username`.
- **Security**: Stores `PasswordHash` (not plain text).
- **Audit**: `CreatedAt`, `UpdatedAt`.

#### AttendanceRecord

Represents a single login event.

- **Identity**: Unique `ID` (UUID).
- **Association**: Linked to `Student` via `StudentID`.
- **Data**: `LoginTime` (Timestamp), `Status` (Enum: Present, Late).
- **Metadata**: `IsReLogin` (Boolean) - true if student already had a record for this day. `SessionToken` (Hash/ID) -
  for audit correlation.

#### DailyConfiguration

Configuration for attendance rules per day.

- **Identity**: `Date` (Date - PK).
- **Rules**: `LateCutoffTime` (TimeWithTimeZone).

## Database Schema (PostgreSQL)

```sql
CREATE TABLE students (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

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

CREATE TABLE daily_configurations (
    date DATE PRIMARY KEY,
    late_cutoff_time TIMETZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```
