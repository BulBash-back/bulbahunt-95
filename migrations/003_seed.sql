-- ============================================================
-- 003_seed.sql  —  Тестовые данные
-- ============================================================

-- ─── Навыки ───────────────────────────────────────────────
INSERT INTO skills (name, category) VALUES
    ('Go',           'backend'),
    ('Python',       'backend'),
    ('Java',         'backend'),
    ('C#',           'backend'),
    ('Node.js',      'backend'),
    ('PostgreSQL',   'db'),
    ('MySQL',        'db'),
    ('Redis',        'db'),
    ('MongoDB',      'db'),
    ('React',        'frontend'),
    ('Vue.js',       'frontend'),
    ('TypeScript',   'frontend'),
    ('Docker',       'devops'),
    ('Kubernetes',   'devops'),
    ('CI/CD',        'devops'),
    ('Linux',        'devops'),
    ('REST API',     'backend'),
    ('gRPC',         'backend'),
    ('Git',          'other'),
    ('SQL',          'db');

-- ─── Специальности ────────────────────────────────────────
INSERT INTO specialties (name) VALUES
    ('Backend Go'),
    ('Backend Python'),
    ('Backend Java'),
    ('Frontend React'),
    ('Frontend Vue'),
    ('Fullstack'),
    ('DevOps / SRE'),
    ('Database Administrator'),
    ('QA Engineer'),
    ('Team Lead');

-- ─── Пользователи (пароль: password123) ──────────────────
-- Хеш сгенерирован через bcrypt, cost=10
INSERT INTO users (email, password_hash, role_id) VALUES
    -- Администратор
    ('admin@agency.ru',     '$2a$10$FsjZBy/cYoDHC5Zd7.1R6u0opmuauASpa710hOGPXvbQlqoQmDo1C', 1),
    -- Рекрутеры
    ('recruiter1@agency.ru','$2a$10$FsjZBy/cYoDHC5Zd7.1R6u0opmuauASpa710hOGPXvbQlqoQmDo1C', 2),
    ('recruiter2@agency.ru','$2a$10$FsjZBy/cYoDHC5Zd7.1R6u0opmuauASpa710hOGPXvbQlqoQmDo1C', 2),
    -- Работодатели
    ('hr@techcorp.ru',      '$2a$10$FsjZBy/cYoDHC5Zd7.1R6u0opmuauASpa710hOGPXvbQlqoQmDo1C', 3),
    ('hr@startup.ru',       '$2a$10$FsjZBy/cYoDHC5Zd7.1R6u0opmuauASpa710hOGPXvbQlqoQmDo1C', 3),
    -- Соискатели
    ('ivan@mail.ru',        '$2a$10$FsjZBy/cYoDHC5Zd7.1R6u0opmuauASpa710hOGPXvbQlqoQmDo1C', 4),
    ('maria@gmail.com',     '$2a$10$FsjZBy/cYoDHC5Zd7.1R6u0opmuauASpa710hOGPXvbQlqoQmDo1C', 4),
    ('alex@yandex.ru',      '$2a$10$FsjZBy/cYoDHC5Zd7.1R6u0opmuauASpa710hOGPXvbQlqoQmDo1C', 4);

-- ─── Профили рекрутеров ───────────────────────────────────
INSERT INTO recruiters (user_id, full_name, phone) VALUES
    (2, 'Анна Смирнова',   '+7-900-111-11-11'),
    (3, 'Дмитрий Козлов',  '+7-900-222-22-22');

-- ─── Профили работодателей ────────────────────────────────
INSERT INTO employers (user_id, company_name, inn, website, contact_person, contact_phone) VALUES
    (4, 'ТехКорп ООО',    '7701234567', 'https://techcorp.ru',  'Ольга Петрова', '+7-495-111-22-33'),
    (5, 'Startup Inc.',   '7709876543', 'https://startup.ru',   'Алексей Иванов', '+7-495-444-55-66');

-- ─── Профили соискателей ─────────────────────────────────
INSERT INTO candidates (user_id, first_name, last_name, phone, location, desired_salary, status) VALUES
    (6, 'Иван',   'Петров',   '+7-901-111-11-11', 'Москва',           150000, 'active'),
    (7, 'Мария',  'Сидорова', '+7-902-222-22-22', 'Санкт-Петербург',  120000, 'active'),
    (8, 'Алексей','Новиков',  '+7-903-333-33-33', 'Удалённо',         200000, 'passive');

-- ─── Навыки соискателей ───────────────────────────────────
-- Иван: Go, PostgreSQL, Docker, REST API
INSERT INTO candidate_skills (candidate_id, skill_id, level) VALUES
    (1, 1,  'mid'),    -- Go mid
    (1, 6,  'mid'),    -- PostgreSQL mid
    (1, 13, 'junior'), -- Docker junior
    (1, 17, 'mid'),    -- REST API mid
    (1, 19, 'mid');    -- Git mid

-- Мария: Python, PostgreSQL, React, TypeScript
INSERT INTO candidate_skills (candidate_id, skill_id, level) VALUES
    (2, 2,  'senior'), -- Python senior
    (2, 6,  'mid'),    -- PostgreSQL mid
    (2, 10, 'mid'),    -- React mid
    (2, 12, 'mid'),    -- TypeScript mid
    (2, 19, 'senior'); -- Git senior

-- Алексей: Go, Kubernetes, Docker, gRPC, Linux
INSERT INTO candidate_skills (candidate_id, skill_id, level) VALUES
    (3, 1,  'senior'), -- Go senior
    (3, 14, 'mid'),    -- Kubernetes mid
    (3, 13, 'senior'), -- Docker senior
    (3, 18, 'mid'),    -- gRPC mid
    (3, 16, 'senior'); -- Linux senior

-- ─── Вакансии ─────────────────────────────────────────────
INSERT INTO vacancies (employer_id, recruiter_id, specialty_id, title, description,
                       salary_min, salary_max, location, work_format, status) VALUES
    (1, 1, 1,
     'Backend-разработчик Go',
     'Разрабатываем высоконагруженные сервисы на Go. Нужен опытный разработчик с пониманием PostgreSQL и Docker.',
     120000, 180000, 'Москва', 'hybrid', 'open'),

    (1, 1, 7,
     'DevOps Engineer',
     'Инфраструктурная команда. Kubernetes, Docker, CI/CD, мониторинг. Опыт от 3 лет.',
     150000, 220000, 'Удалённо', 'remote', 'open'),

    (2, 2, 2,
     'Python-разработчик (FastAPI)',
     'Небольшой стартап, быстрый рост. Python, FastAPI, PostgreSQL, Redis.',
     100000, 150000, 'Санкт-Петербург', 'office', 'open'),

    (2, 2, 4,
     'Frontend-разработчик React',
     'React, TypeScript, современный стек. Работа в команде 5 человек.',
     90000, 130000, 'Санкт-Петербург', 'hybrid', 'draft');

-- ─── Требования к навыкам вакансий ───────────────────────
-- Вакансия 1: Backend Go — обязательные: Go, PostgreSQL, Docker; желательный: gRPC
INSERT INTO vacancy_skills (vacancy_id, skill_id, is_required) VALUES
    (1, 1,  TRUE),   -- Go
    (1, 6,  TRUE),   -- PostgreSQL
    (1, 13, TRUE),   -- Docker
    (1, 17, TRUE),   -- REST API
    (1, 18, FALSE),  -- gRPC (желательно)
    (1, 19, FALSE);  -- Git (желательно)

-- Вакансия 2: DevOps
INSERT INTO vacancy_skills (vacancy_id, skill_id, is_required) VALUES
    (2, 13, TRUE),   -- Docker
    (2, 14, TRUE),   -- Kubernetes
    (2, 15, TRUE),   -- CI/CD
    (2, 16, TRUE),   -- Linux
    (2, 1,  FALSE);  -- Go (желательно)

-- Вакансия 3: Python
INSERT INTO vacancy_skills (vacancy_id, skill_id, is_required) VALUES
    (3, 2,  TRUE),   -- Python
    (3, 6,  TRUE),   -- PostgreSQL
    (3, 8,  FALSE),  -- Redis (желательно)
    (3, 17, TRUE),   -- REST API
    (3, 19, FALSE);  -- Git (желательно)

-- Вакансия 4: Frontend
INSERT INTO vacancy_skills (vacancy_id, skill_id, is_required) VALUES
    (4, 10, TRUE),   -- React
    (4, 12, TRUE),   -- TypeScript
    (4, 19, TRUE),   -- Git
    (4, 17, FALSE);  -- REST API (желательно)

-- ─── Заявки (Applications) ────────────────────────────────
-- Иван подал на вакансию 1 (Backend Go) — на этапе интервью
INSERT INTO applications (vacancy_id, candidate_id, source, stage, recruiter_note) VALUES
    (1, 1, 'self_apply', 'interview', 'Хороший кандидат, есть опыт с Go и PostgreSQL');

-- Алексей приглашён на вакансию 2 (DevOps) — на скрининге
INSERT INTO applications (vacancy_id, candidate_id, source, stage) VALUES
    (2, 3, 'recruiter_invite', 'screening');

-- Мария подала на вакансию 3 (Python) — новая заявка
INSERT INTO applications (vacancy_id, candidate_id, source, stage) VALUES
    (3, 2, 'self_apply', 'new');

-- История переходов для заявки Ивана
INSERT INTO application_history (application_id, old_stage, new_stage, changed_by, comment) VALUES
    (1, 'new',        'screening', 2, 'Принят на скрининг'),
    (1, 'screening',  'interview', 2, 'Прошёл скрининг, назначено собеседование');

-- ─── Собеседования ────────────────────────────────────────
INSERT INTO interviews (application_id, scheduled_at, duration_min, format, link_or_addr, result, created_by) VALUES
    (1, NOW() + INTERVAL '2 days', 60, 'online', 'https://meet.google.com/abc-defg-hij', 'pending', 1);

-- ─── Пересчёт всех match_scores ───────────────────────────
DO $$
DECLARE
    v_row vacancies%ROWTYPE;
    c_row candidates%ROWTYPE;
BEGIN
    FOR v_row IN SELECT * FROM vacancies LOOP
        FOR c_row IN SELECT * FROM candidates LOOP
            PERFORM refresh_match_score(v_row.id, c_row.id);
        END LOOP;
    END LOOP;
END;
$$;
