-- ============================================================
-- 002_functions_triggers.sql  —  Функции, триггеры, представления
-- ============================================================

-- ═══════════════════════════════════════════════════════════
--  ФУНКЦИИ
-- ═══════════════════════════════════════════════════════════

-- ─── 1. Расчёт Match Score (% совпадения навыков) ─────────
CREATE OR REPLACE FUNCTION calculate_match_score(
    p_vacancy_id   INTEGER,
    p_candidate_id INTEGER
) RETURNS NUMERIC AS $$
DECLARE
    v_required_count INTEGER;
    v_matched_count  INTEGER;
BEGIN
    -- Количество ОБЯЗАТЕЛЬНЫХ навыков вакансии
    SELECT COUNT(*) INTO v_required_count
    FROM vacancy_skills
    WHERE vacancy_id = p_vacancy_id AND is_required = TRUE;

    IF v_required_count = 0 THEN
        RETURN 0;
    END IF;

    -- Сколько обязательных навыков совпало с кандидатом
    SELECT COUNT(*) INTO v_matched_count
    FROM vacancy_skills vs
    INNER JOIN candidate_skills cs
           ON cs.skill_id = vs.skill_id
          AND cs.candidate_id = p_candidate_id
    WHERE vs.vacancy_id = p_vacancy_id
      AND vs.is_required = TRUE;

    RETURN ROUND((v_matched_count::NUMERIC / v_required_count) * 100, 2);
END;
$$ LANGUAGE plpgsql STABLE;


-- ─── 2. Обновить match_score в кэш-таблице ────────────────
CREATE OR REPLACE FUNCTION refresh_match_score(
    p_vacancy_id   INTEGER,
    p_candidate_id INTEGER
) RETURNS VOID AS $$
DECLARE
    v_score NUMERIC;
BEGIN
    v_score := calculate_match_score(p_vacancy_id, p_candidate_id);
    INSERT INTO match_scores (vacancy_id, candidate_id, score, updated_at)
    VALUES (p_vacancy_id, p_candidate_id, v_score, NOW())
    ON CONFLICT (vacancy_id, candidate_id)
    DO UPDATE SET score = EXCLUDED.score, updated_at = NOW();
END;
$$ LANGUAGE plpgsql;


-- ─── 3. Процедура перевода кандидата на следующий этап ────
CREATE OR REPLACE PROCEDURE advance_application_stage(
    p_application_id INTEGER,
    p_new_stage      VARCHAR,
    p_changed_by     INTEGER,
    p_comment        TEXT DEFAULT NULL
) LANGUAGE plpgsql AS $$
DECLARE
    v_old_stage VARCHAR;
    v_app       applications%ROWTYPE;
BEGIN
    SELECT * INTO v_app FROM applications WHERE id = p_application_id FOR UPDATE;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'Application % not found', p_application_id;
    END IF;

    v_old_stage := v_app.stage;

    -- Запрет возврата из финальных статусов
    IF v_old_stage IN ('hired','rejected') THEN
        RAISE EXCEPTION 'Cannot change stage from final status "%"', v_old_stage;
    END IF;

    -- Обновляем основную запись
    UPDATE applications
    SET stage      = p_new_stage,
        updated_at = NOW()
    WHERE id = p_application_id;

    -- Пишем в историю
    INSERT INTO application_history (application_id, old_stage, new_stage, changed_by, comment)
    VALUES (p_application_id, v_old_stage, p_new_stage, p_changed_by, p_comment);
END;
$$;


-- ─── 4. Принудительное закрытие вакансии ─────────────────
CREATE OR REPLACE PROCEDURE close_vacancy(
    p_vacancy_id  INTEGER,
    p_closed_by   INTEGER,
    p_reason      TEXT DEFAULT 'closed manually'
) LANGUAGE plpgsql AS $$
BEGIN
    -- Закрываем вакансию
    UPDATE vacancies
    SET status    = 'closed',
        closed_at = NOW(),
        updated_at = NOW()
    WHERE id = p_vacancy_id;

    -- Отклоняем всех не-hired кандидатов
    UPDATE applications
    SET stage            = 'rejected',
        rejection_reason = p_reason,
        updated_at       = NOW()
    WHERE vacancy_id = p_vacancy_id
      AND stage NOT IN ('hired','rejected');

    -- Пишем в аудит
    INSERT INTO audit_log (entity_type, entity_id, action, performed_by, details)
    VALUES ('vacancy', p_vacancy_id, 'close_vacancy', p_closed_by,
            jsonb_build_object('reason', p_reason));
END;
$$;


-- ═══════════════════════════════════════════════════════════
--  ТРИГГЕРЫ
-- ═══════════════════════════════════════════════════════════

-- ─── T1. Аудит переходов по воронке ──────────────────────
-- (вызов процедуры не нужен — прямая запись в историю)
CREATE OR REPLACE FUNCTION trg_application_stage_audit()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.stage <> OLD.stage THEN
        INSERT INTO application_history (application_id, old_stage, new_stage, changed_by, changed_at)
        VALUES (NEW.id, OLD.stage, NEW.stage, NULL, NOW());
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_after_application_stage_update
    AFTER UPDATE OF stage ON applications
    FOR EACH ROW
    EXECUTE FUNCTION trg_application_stage_audit();


-- ─── T2. При найме кандидата — закрыть вакансию ──────────
CREATE OR REPLACE FUNCTION trg_on_candidate_hired()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.stage = 'hired' AND OLD.stage <> 'hired' THEN
        -- Закрываем вакансию
        UPDATE vacancies
        SET status    = 'closed',
            closed_at = NOW(),
            updated_at = NOW()
        WHERE id = NEW.vacancy_id
          AND status <> 'closed';

        -- Отклоняем остальных кандидатов по этой вакансии
        UPDATE applications
        SET stage            = 'rejected',
            rejection_reason = 'Вакансия закрыта — найден подходящий кандидат',
            updated_at       = NOW()
        WHERE vacancy_id = NEW.vacancy_id
          AND id <> NEW.id
          AND stage NOT IN ('hired','rejected');

        -- Аудит
        INSERT INTO audit_log (entity_type, entity_id, action, details)
        VALUES ('application', NEW.id, 'candidate_hired',
                jsonb_build_object('vacancy_id', NEW.vacancy_id, 'candidate_id', NEW.candidate_id));
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_after_candidate_hired
    AFTER UPDATE OF stage ON applications
    FOR EACH ROW
    EXECUTE FUNCTION trg_on_candidate_hired();


-- ─── T3. Пересчёт match_score при изменении навыков ──────
CREATE OR REPLACE FUNCTION trg_refresh_scores_on_candidate_skill_change()
RETURNS TRIGGER AS $$
DECLARE
    v_vacancy_id INTEGER;
    cand_id      INTEGER;
BEGIN
    -- Определяем candidate_id из любой из операций
    IF TG_OP = 'DELETE' THEN
        cand_id := OLD.candidate_id;
    ELSE
        cand_id := NEW.candidate_id;
    END IF;

    FOR v_vacancy_id IN SELECT id FROM vacancies WHERE status IN ('open','in_progress') LOOP
        PERFORM refresh_match_score(v_vacancy_id, cand_id);
    END LOOP;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_candidate_skills_refresh_score
    AFTER INSERT OR DELETE ON candidate_skills
    FOR EACH ROW
    EXECUTE FUNCTION trg_refresh_scores_on_candidate_skill_change();


-- ─── T4. Запрет двойного бронирования рекрутера ──────────
CREATE OR REPLACE FUNCTION trg_check_interview_conflict()
RETURNS TRIGGER AS $$
DECLARE
    v_recruiter_id INTEGER;
    v_conflict     INTEGER;
BEGIN
    SELECT created_by INTO v_recruiter_id FROM interviews WHERE id = NEW.id;
    -- Для новой записи берём NEW.created_by
    v_recruiter_id := NEW.created_by;

    SELECT COUNT(*) INTO v_conflict
    FROM interviews i
    JOIN applications a ON a.id = i.application_id
    WHERE i.created_by = v_recruiter_id
      AND i.id <> COALESCE(NEW.id, -1)
      AND i.result = 'pending'
      AND tstzrange(NEW.scheduled_at, NEW.scheduled_at + (NEW.duration_min || ' minutes')::INTERVAL)
       && tstzrange(i.scheduled_at,   i.scheduled_at   + (i.duration_min   || ' minutes')::INTERVAL);

    IF v_conflict > 0 THEN
        RAISE EXCEPTION 'Конфликт: у рекрутера уже назначено собеседование в это время';
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_before_interview_insert
    BEFORE INSERT ON interviews
    FOR EACH ROW
    EXECUTE FUNCTION trg_check_interview_conflict();


-- ─── T5. Автообновление updated_at ───────────────────────
CREATE OR REPLACE FUNCTION trg_set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_users_updated_at       BEFORE UPDATE ON users        FOR EACH ROW EXECUTE FUNCTION trg_set_updated_at();
CREATE TRIGGER trg_candidates_updated_at  BEFORE UPDATE ON candidates   FOR EACH ROW EXECUTE FUNCTION trg_set_updated_at();
CREATE TRIGGER trg_recruiters_updated_at  BEFORE UPDATE ON recruiters   FOR EACH ROW EXECUTE FUNCTION trg_set_updated_at();
CREATE TRIGGER trg_employers_updated_at   BEFORE UPDATE ON employers    FOR EACH ROW EXECUTE FUNCTION trg_set_updated_at();
CREATE TRIGGER trg_vacancies_updated_at   BEFORE UPDATE ON vacancies    FOR EACH ROW EXECUTE FUNCTION trg_set_updated_at();
CREATE TRIGGER trg_applications_updated_at BEFORE UPDATE ON applications FOR EACH ROW EXECUTE FUNCTION trg_set_updated_at();
CREATE TRIGGER trg_resumes_updated_at     BEFORE UPDATE ON resumes      FOR EACH ROW EXECUTE FUNCTION trg_set_updated_at();


-- ═══════════════════════════════════════════════════════════
--  ПРЕДСТАВЛЕНИЯ (VIEWS)
-- ═══════════════════════════════════════════════════════════

-- ─── V1. Воронка по вакансии ─────────────────────────────
CREATE OR REPLACE VIEW vw_vacancy_pipeline AS
SELECT
    v.id            AS vacancy_id,
    v.title         AS vacancy_title,
    v.status        AS vacancy_status,
    a.stage,
    COUNT(a.id)     AS candidates_count
FROM vacancies v
LEFT JOIN applications a ON a.vacancy_id = v.id
GROUP BY v.id, v.title, v.status, a.stage;


-- ─── V2. KPI рекрутеров ──────────────────────────────────
CREATE OR REPLACE VIEW vw_recruiter_kpi AS
SELECT
    r.id                                        AS recruiter_id,
    r.full_name                                 AS recruiter_name,
    COUNT(DISTINCT v.id)                        AS total_vacancies,
    COUNT(DISTINCT v.id) FILTER (WHERE v.status = 'closed')  AS closed_vacancies,
    COALESCE(ROUND(AVG(
        EXTRACT(EPOCH FROM (v.closed_at - v.created_at)) / 86400
    ) FILTER (WHERE v.status = 'closed'), 1), 0)   AS avg_days_to_close,
    COUNT(DISTINCT a.id) FILTER (WHERE a.stage = 'hired')    AS total_hires
FROM recruiters r
LEFT JOIN vacancies v  ON v.recruiter_id = r.id
LEFT JOIN applications a ON a.vacancy_id = v.id
GROUP BY r.id, r.full_name;


-- ─── V3. Публичные резюме с навыками ─────────────────────
CREATE OR REPLACE VIEW vw_public_resumes AS
SELECT
    r.id                AS resume_id,
    r.title             AS resume_title,
    r.file_path,
    r.file_format,
    r.experience_years,
    r.summary,
    r.created_at,
    s.name              AS specialty,
    c.id                AS candidate_id,
    c.first_name,
    c.last_name,
    c.location,
    c.desired_salary,
    c.status            AS candidate_status,
    COALESCE(
        ARRAY_AGG(sk.name ORDER BY sk.name) FILTER (WHERE sk.id IS NOT NULL),
        ARRAY[]::VARCHAR[]
    )                   AS skills
FROM resumes r
JOIN candidates c    ON c.id = r.candidate_id
LEFT JOIN specialties s ON s.id = r.specialty_id
LEFT JOIN candidate_skills cs ON cs.candidate_id = c.id
LEFT JOIN skills sk  ON sk.id = cs.skill_id
WHERE r.is_public = TRUE
GROUP BY r.id, r.title, r.file_path, r.file_format, r.experience_years,
         r.summary, r.created_at, s.name,
         c.id, c.first_name, c.last_name, c.location, c.desired_salary, c.status;


-- ─── V4. Полная информация об откликах ───────────────────
CREATE OR REPLACE VIEW vw_applications_full AS
SELECT
    a.id                AS application_id,
    a.stage,
    a.source,
    a.created_at        AS applied_at,
    a.updated_at,
    -- Вакансия
    v.id                AS vacancy_id,
    v.title             AS vacancy_title,
    v.salary_min,
    v.salary_max,
    v.work_format,
    -- Соискатель
    c.id                AS candidate_id,
    c.first_name,
    c.last_name,
    -- Работодатель
    e.company_name,
    -- Рекрутер
    r.full_name         AS recruiter_name,
    -- Ближайшее собеседование
    (SELECT scheduled_at FROM interviews i
     WHERE i.application_id = a.id AND i.result = 'pending'
     ORDER BY scheduled_at LIMIT 1) AS next_interview_at
FROM applications a
JOIN vacancies   v ON v.id = a.vacancy_id
JOIN candidates  c ON c.id = a.candidate_id
JOIN employers   e ON e.id = v.employer_id
LEFT JOIN recruiters r ON r.id = v.recruiter_id;


-- ─── V5. Дашборд статистики (для главной страницы) ───────
CREATE OR REPLACE VIEW vw_dashboard_stats AS
SELECT
    (SELECT COUNT(*) FROM vacancies WHERE status = 'open')       AS open_vacancies,
    (SELECT COUNT(*) FROM candidates WHERE status = 'active')    AS active_candidates,
    (SELECT COUNT(*) FROM applications WHERE stage = 'hired'
     AND updated_at >= DATE_TRUNC('month', NOW()))               AS hires_this_month,
    (SELECT COUNT(*) FROM resumes WHERE is_public = TRUE)        AS public_resumes;
