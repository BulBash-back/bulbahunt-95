-- ============================================================
-- 004_refinements.sql  —  Улучшения и исправления замечаний
-- ============================================================

-- 1. Добавляем поля в candidates: telegram и avatar_url
ALTER TABLE candidates ADD COLUMN IF NOT EXISTS telegram VARCHAR(100);
ALTER TABLE candidates ADD COLUMN IF NOT EXISTS avatar_url VARCHAR(500) DEFAULT '/static/avatars/avatar_1.png';

-- 2. Связка навыков с конкретным резюме (resume_skills)
CREATE TABLE IF NOT EXISTS resume_skills (
    resume_id INTEGER NOT NULL REFERENCES resumes(id) ON DELETE CASCADE,
    skill_id  INTEGER NOT NULL REFERENCES skills(id) ON DELETE CASCADE,
    level     VARCHAR(10) NOT NULL DEFAULT 'junior' CHECK (level IN ('junior','mid','senior')),
    PRIMARY KEY (resume_id, skill_id)
);

CREATE INDEX IF NOT EXISTS idx_resume_skills_resume ON resume_skills(resume_id);
CREATE INDEX IF NOT EXISTS idx_resume_skills_skill  ON resume_skills(skill_id);

-- Переносим существующие навыки кандидатов в их резюме (если есть)
INSERT INTO resume_skills (resume_id, skill_id, level)
SELECT r.id, cs.skill_id, cs.level
FROM resumes r
JOIN candidate_skills cs ON cs.candidate_id = r.candidate_id
ON CONFLICT DO NOTHING;

-- 3. Разрешаем вакансиям быть без назначенного рекрутера (общий пул)
ALTER TABLE vacancies ALTER COLUMN recruiter_id DROP NOT NULL;

-- 4. Исправляем процедуру advance_application_stage:
--    РАЗРЕШАЕМ возвращать кандидата из статуса 'rejected' обратно в 'screening' или 'new'!
--    Запрет остаётся только для 'hired'.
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

    -- Запрет перехода ТОЛЬКО из 'hired'
    IF v_old_stage = 'hired' THEN
        RAISE EXCEPTION 'Кандидат уже нанят (hired), изменение статуса невозможно';
    END IF;

    -- Не пишем дубликат, если статус не меняется
    IF v_old_stage = p_new_stage THEN
        RETURN;
    END IF;

    -- Обновляем основную запись
    UPDATE applications
    SET stage      = p_new_stage,
        updated_at = NOW()
    WHERE id = p_application_id;

    -- Пишем в историю ТОЛЬКО здесь (триггер не должен дублировать запись процедуры!)
    INSERT INTO application_history (application_id, old_stage, new_stage, changed_by, comment, changed_at)
    VALUES (p_application_id, v_old_stage, p_new_stage, p_changed_by, p_comment, NOW());

    -- Логируем действие в audit_log
    INSERT INTO audit_log (entity_type, entity_id, action, performed_by, details)
    VALUES ('application', p_application_id, 'stage_changed', p_changed_by,
            jsonb_build_object('old_stage', v_old_stage, 'new_stage', p_new_stage, 'comment', p_comment));
END;
$$;

-- 5. Отключаем дублирующий триггер trg_after_application_stage_update,
--    так как процедура advance_application_stage уже пишет в историю с автором и комментарием!
--    Либо заменяем триггер так, чтобы он срабатывал ТОЛЬКО если обновление произошло вне процедуры
DROP TRIGGER IF EXISTS trg_after_application_stage_update ON applications;

-- 6. Обновляем расчет calculate_match_score с учетом навыков из резюме или профиля кандидата
CREATE OR REPLACE FUNCTION calculate_match_score(
    p_vacancy_id   INTEGER,
    p_candidate_id INTEGER
) RETURNS NUMERIC AS $$
DECLARE
    v_required_count INTEGER;
    v_matched_count  INTEGER;
BEGIN
    SELECT COUNT(*) INTO v_required_count
    FROM vacancy_skills
    WHERE vacancy_id = p_vacancy_id AND is_required = TRUE;

    IF v_required_count = 0 THEN
        RETURN 0;
    END IF;

    -- Совпадение обязательных навыков либо из резюме кандидата, либо из candidate_skills
    SELECT COUNT(DISTINCT vs.skill_id) INTO v_matched_count
    FROM vacancy_skills vs
    WHERE vs.vacancy_id = p_vacancy_id
      AND vs.is_required = TRUE
      AND (
          EXISTS (
              SELECT 1 FROM candidate_skills cs
              WHERE cs.skill_id = vs.skill_id AND cs.candidate_id = p_candidate_id
          )
          OR EXISTS (
              SELECT 1 FROM resumes r
              JOIN resume_skills rs ON rs.resume_id = r.id
              WHERE rs.skill_id = vs.skill_id AND r.candidate_id = p_candidate_id
          )
      );

    RETURN ROUND((v_matched_count::NUMERIC / v_required_count) * 100, 2);
END;
$$ LANGUAGE plpgsql STABLE;
