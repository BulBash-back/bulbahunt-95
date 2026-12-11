-- ============================================================
-- 001_schema.sql  —  Схема базы данных рекрутерского агентства
-- ============================================================

-- ─── Расширения ───────────────────────────────────────────
CREATE EXTENSION IF NOT EXISTS "pgcrypto";  -- gen_random_uuid, crypt

-- ─── Справочники ──────────────────────────────────────────

CREATE TABLE roles (
    id   SERIAL PRIMARY KEY,
    name VARCHAR(20) UNIQUE NOT NULL  -- admin | recruiter | employer | candidate
);

INSERT INTO roles (name) VALUES ('admin'), ('recruiter'), ('employer'), ('candidate');

CREATE TABLE skills (
    id       SERIAL PRIMARY KEY,
    name     VARCHAR(100) UNIQUE NOT NULL,
    category VARCHAR(50) NOT NULL DEFAULT 'other'  -- backend|frontend|db|devops|other
);

CREATE TABLE specialties (
    id   SERIAL PRIMARY KEY,
    name VARCHAR(100) UNIQUE NOT NULL   -- Backend Go, Frontend React, DevOps, QA …
);

-- ─── Пользователи ─────────────────────────────────────────

CREATE TABLE users (
    id            SERIAL PRIMARY KEY,
    email         VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role_id       INTEGER NOT NULL REFERENCES roles(id),
    is_active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_email   ON users(email);
CREATE INDEX idx_users_role_id ON users(role_id);

-- ─── Профиль: Соискатель ──────────────────────────────────

CREATE TABLE candidates (
    id              SERIAL PRIMARY KEY,
    user_id         INTEGER UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    first_name      VARCHAR(100) NOT NULL,
    last_name       VARCHAR(100) NOT NULL,
    phone           VARCHAR(20),
    location        VARCHAR(200),
    desired_salary  INTEGER,                 -- в рублях
    status          VARCHAR(20) NOT NULL DEFAULT 'active'  -- active|passive|not_looking
                    CHECK (status IN ('active','passive','not_looking')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE candidate_skills (
    candidate_id INTEGER NOT NULL REFERENCES candidates(id) ON DELETE CASCADE,
    skill_id     INTEGER NOT NULL REFERENCES skills(id) ON DELETE CASCADE,
    level        VARCHAR(10) NOT NULL DEFAULT 'junior'
                 CHECK (level IN ('junior','mid','senior')),
    PRIMARY KEY (candidate_id, skill_id)
);

-- ─── Резюме ───────────────────────────────────────────────

CREATE TABLE resumes (
    id               SERIAL PRIMARY KEY,
    candidate_id     INTEGER NOT NULL REFERENCES candidates(id) ON DELETE CASCADE,
    specialty_id     INTEGER REFERENCES specialties(id),
    title            VARCHAR(200) NOT NULL,
    file_path        VARCHAR(500) NOT NULL,
    file_name        VARCHAR(255) NOT NULL,  -- оригинальное имя файла
    file_format      VARCHAR(10) NOT NULL CHECK (file_format IN ('pdf','docx')),
    file_size_bytes  INTEGER,
    is_public        BOOLEAN NOT NULL DEFAULT FALSE,
    experience_years INTEGER NOT NULL DEFAULT 0,
    summary          TEXT,                   -- краткое описание от соискателя
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_resumes_candidate_id ON resumes(candidate_id);
CREATE INDEX idx_resumes_public       ON resumes(is_public) WHERE is_public = TRUE;
CREATE INDEX idx_resumes_specialty    ON resumes(specialty_id);

-- ─── Профиль: Работодатель ────────────────────────────────

CREATE TABLE employers (
    id              SERIAL PRIMARY KEY,
    user_id         INTEGER UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    company_name    VARCHAR(255) NOT NULL,
    inn             VARCHAR(20),
    website         VARCHAR(255),
    description     TEXT,
    contact_person  VARCHAR(200),
    contact_phone   VARCHAR(20),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ─── Профиль: Рекрутер ────────────────────────────────────

CREATE TABLE recruiters (
    id         SERIAL PRIMARY KEY,
    user_id    INTEGER UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    full_name  VARCHAR(200) NOT NULL,
    phone      VARCHAR(20),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ─── Вакансии ─────────────────────────────────────────────

CREATE TABLE vacancies (
    id            SERIAL PRIMARY KEY,
    employer_id   INTEGER NOT NULL REFERENCES employers(id),
    recruiter_id  INTEGER REFERENCES recruiters(id),
    specialty_id  INTEGER REFERENCES specialties(id),
    title         VARCHAR(255) NOT NULL,
    description   TEXT,
    salary_min    INTEGER,
    salary_max    INTEGER,
    location      VARCHAR(200),
    work_format   VARCHAR(20) DEFAULT 'office' CHECK (work_format IN ('office','remote','hybrid')),
    status        VARCHAR(20) NOT NULL DEFAULT 'draft'
                  CHECK (status IN ('draft','open','in_progress','closed')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    closed_at     TIMESTAMPTZ
);

CREATE INDEX idx_vacancies_status      ON vacancies(status);
CREATE INDEX idx_vacancies_employer    ON vacancies(employer_id);
CREATE INDEX idx_vacancies_recruiter   ON vacancies(recruiter_id);
CREATE INDEX idx_vacancies_specialty   ON vacancies(specialty_id);

CREATE TABLE vacancy_skills (
    vacancy_id  INTEGER NOT NULL REFERENCES vacancies(id) ON DELETE CASCADE,
    skill_id    INTEGER NOT NULL REFERENCES skills(id) ON DELETE CASCADE,
    is_required BOOLEAN NOT NULL DEFAULT TRUE,
    PRIMARY KEY (vacancy_id, skill_id)
);

-- ─── Воронка: Заявки (Applications) ──────────────────────

CREATE TABLE applications (
    id               SERIAL PRIMARY KEY,
    vacancy_id       INTEGER NOT NULL REFERENCES vacancies(id),
    candidate_id     INTEGER NOT NULL REFERENCES candidates(id),
    resume_id        INTEGER REFERENCES resumes(id),
    source           VARCHAR(20) NOT NULL DEFAULT 'self_apply'
                     CHECK (source IN ('self_apply','recruiter_invite')),
    stage            VARCHAR(20) NOT NULL DEFAULT 'new'
                     CHECK (stage IN ('new','screening','interview','tech_interview','offer','hired','rejected')),
    rejection_reason TEXT,
    recruiter_note   TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (vacancy_id, candidate_id)   -- нельзя подать дважды на одну вакансию
);

CREATE INDEX idx_applications_vacancy   ON applications(vacancy_id);
CREATE INDEX idx_applications_candidate ON applications(candidate_id);
CREATE INDEX idx_applications_stage     ON applications(stage);

-- История переходов между этапами (аудит воронки)
CREATE TABLE application_history (
    id             SERIAL PRIMARY KEY,
    application_id INTEGER NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
    old_stage      VARCHAR(20),
    new_stage      VARCHAR(20) NOT NULL,
    changed_by     INTEGER REFERENCES users(id),
    changed_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    comment        TEXT
);

CREATE INDEX idx_app_history_application ON application_history(application_id);

-- ─── Собеседования ────────────────────────────────────────

CREATE TABLE interviews (
    id             SERIAL PRIMARY KEY,
    application_id INTEGER NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
    scheduled_at   TIMESTAMPTZ NOT NULL,
    duration_min   INTEGER NOT NULL DEFAULT 60,
    format         VARCHAR(10) NOT NULL DEFAULT 'online' CHECK (format IN ('online','offline')),
    link_or_addr   VARCHAR(500),
    feedback       TEXT,
    result         VARCHAR(10) NOT NULL DEFAULT 'pending'
                   CHECK (result IN ('pending','passed','failed','no_show')),
    created_by     INTEGER REFERENCES recruiters(id),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_interviews_application ON interviews(application_id);
CREATE INDEX idx_interviews_scheduled   ON interviews(scheduled_at);

-- ─── Скоринг (Match Score) ────────────────────────────────

CREATE TABLE match_scores (
    vacancy_id   INTEGER NOT NULL REFERENCES vacancies(id) ON DELETE CASCADE,
    candidate_id INTEGER NOT NULL REFERENCES candidates(id) ON DELETE CASCADE,
    score        NUMERIC(5,2) NOT NULL DEFAULT 0,  -- 0.00 – 100.00
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (vacancy_id, candidate_id)
);

-- ─── Общий аудит-лог ──────────────────────────────────────

CREATE TABLE audit_log (
    id           BIGSERIAL PRIMARY KEY,
    entity_type  VARCHAR(50) NOT NULL,
    entity_id    INTEGER,
    action       VARCHAR(50) NOT NULL,
    performed_by INTEGER REFERENCES users(id),
    performed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    details      JSONB
);

CREATE INDEX idx_audit_log_entity   ON audit_log(entity_type, entity_id);
CREATE INDEX idx_audit_log_user     ON audit_log(performed_by);
CREATE INDEX idx_audit_log_time     ON audit_log(performed_at DESC);

-- ─── Сессии пользователей ─────────────────────────────────

CREATE TABLE sessions (
    token      VARCHAR(64) PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL DEFAULT NOW() + INTERVAL '24 hours'
);

CREATE INDEX idx_sessions_user_id    ON sessions(user_id);
CREATE INDEX idx_sessions_expires_at ON sessions(expires_at);
