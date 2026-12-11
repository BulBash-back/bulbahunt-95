-- ============================================================
-- 005_populate_rich_data.sql — Наполнение реалистичными данными
-- ============================================================

-- 1. Новые рекрутеры
INSERT INTO users (id, email, password_hash, role_id, is_active)
VALUES (11, 'recruiter3@agency.ru', '$2a$10$FsjZBy/cYoDHC5Zd7.1R6u0opmuauASpa710hOGPXvbQlqoQmDo1C', 2, true)
ON CONFLICT (id) DO NOTHING;

INSERT INTO recruiters (id, user_id, full_name, phone)
VALUES (3, 11, 'Екатерина Соколова', '+7-903-555-55-55')
ON CONFLICT (id) DO NOTHING;

-- 2. Новые работодатели
INSERT INTO users (id, email, password_hash, role_id, is_active)
VALUES 
  (12, 'hr@dataplat.ru', '$2a$10$FsjZBy/cYoDHC5Zd7.1R6u0opmuauASpa710hOGPXvbQlqoQmDo1C', 3, true),
  (13, 'hr@cybersec.ru', '$2a$10$FsjZBy/cYoDHC5Zd7.1R6u0opmuauASpa710hOGPXvbQlqoQmDo1C', 3, true)
ON CONFLICT (id) DO NOTHING;

INSERT INTO employers (id, user_id, company_name, inn, website, description, contact_person, contact_phone)
VALUES
  (3, 12, 'АО «ДатаПлатформа»', '7701234567', 'https://dataplat.ru', 'Разработка высоконагруженной распределённой аналитической платформы и сервисов обработки больших данных.', 'Максим Белов', '+7 (495) 789-01-23'),
  (4, 13, 'ООО «КиберЗащита»', '7707654321', 'https://cybersec.agency', 'Центр мониторинга и противодействия киберугрозам (SOC), разработка решений информационной безопасности.', 'Татьяна Ильина', '+7 (495) 321-45-67')
ON CONFLICT (id) DO UPDATE SET
  company_name = EXCLUDED.company_name,
  description = EXCLUDED.description;

-- 3. Новые соискатели
INSERT INTO users (id, email, password_hash, role_id, is_active)
VALUES 
  (14, 'dmitry.k@mail.ru', '$2a$10$FsjZBy/cYoDHC5Zd7.1R6u0opmuauASpa710hOGPXvbQlqoQmDo1C', 4, true),
  (15, 'daria.s@yandex.ru', '$2a$10$FsjZBy/cYoDHC5Zd7.1R6u0opmuauASpa710hOGPXvbQlqoQmDo1C', 4, true),
  (16, 'artem.v@gmail.com', '$2a$10$FsjZBy/cYoDHC5Zd7.1R6u0opmuauASpa710hOGPXvbQlqoQmDo1C', 4, true),
  (17, 'ksenia.r@mail.ru', '$2a$10$FsjZBy/cYoDHC5Zd7.1R6u0opmuauASpa710hOGPXvbQlqoQmDo1C', 4, true),
  (18, 'pavel.m@gmail.com', '$2a$10$FsjZBy/cYoDHC5Zd7.1R6u0opmuauASpa710hOGPXvbQlqoQmDo1C', 4, true)
ON CONFLICT (id) DO NOTHING;

INSERT INTO candidates (id, user_id, first_name, last_name, phone, telegram, avatar_url, location, status)
VALUES
  (4, 14, 'Дмитрий', 'Ковалёв', '+7-905-444-44-44', 'dmitry_py', '/static/avatars/avatar_4.svg', 'Москва / Удаленно', 'active'),
  (5, 15, 'Дарья', 'Смирнова', '+7-906-555-55-55', 'daria_qa', '/static/avatars/avatar_5.svg', 'Санкт-Петербург / Удаленно', 'active'),
  (6, 16, 'Артём', 'Васильев', '+7-907-666-66-66', 'artem_data', '/static/avatars/avatar_6.svg', 'Новосибирск / Удаленно', 'active'),
  (7, 17, 'Ксения', 'Романова', '+7-908-777-77-77', 'ksenia_web', '/static/avatars/avatar_2.svg', 'Москва', 'passive'),
  (8, 18, 'Павел', 'Морозов', '+7-909-888-88-88', 'pavel_java', '/static/avatars/avatar_1.svg', 'Екатеринбург / Удаленно', 'active')
ON CONFLICT (id) DO UPDATE SET
  first_name = EXCLUDED.first_name,
  last_name  = EXCLUDED.last_name,
  phone      = EXCLUDED.phone,
  telegram   = EXCLUDED.telegram,
  avatar_url = EXCLUDED.avatar_url,
  location   = EXCLUDED.location,
  status     = EXCLUDED.status;

UPDATE candidates SET telegram = 'ivandev', avatar_url = '/static/avatars/avatar_3.svg', location = 'Москва' WHERE id = 1;
UPDATE candidates SET telegram = 'maria_frontend', avatar_url = '/static/avatars/avatar_2.svg', location = 'Санкт-Петербург' WHERE id = 2;
UPDATE candidates SET telegram = 'alex_sre', avatar_url = '/static/avatars/avatar_1.svg', location = 'Удаленно' WHERE id = 3;

-- 4. Дополнительные ключевые навыки
INSERT INTO skills (id, name, category) VALUES
  (21, 'Kafka', 'backend'),
  (22, 'ClickHouse', 'db'),
  (23, 'FastAPI', 'backend'),
  (24, 'Playwright', 'qa'),
  (25, 'Terraform', 'devops'),
  (26, 'Spring Boot', 'backend'),
  (27, 'Nginx', 'devops')
ON CONFLICT (id) DO NOTHING;

-- 5. Резюме соискателей
INSERT INTO resumes (id, candidate_id, specialty_id, title, file_path, file_name, file_format, file_size_bytes, is_public, experience_years, summary)
VALUES
  (1, 1, 1, 'Middle+ Go Backend Developer (Микросервисы)', 'uploads/resumes/1/Go_Developer_CV.pdf', 'Go_Developer_CV.pdf', 'pdf', 14250, true, 3,
   'Разработка отказоустойчивых REST и gRPC микросервисов на Go. Опыт проектирования схем БД в PostgreSQL, кэширования через Redis и контейнеризации в Docker. Покрытие кода юнит-тестами и интеграционное тестирование.'),
  (2, 1, 7, 'Junior+ DevOps & Cloud Engineer', 'uploads/resumes/1/Cloud_Engineer_CV.pdf', 'Cloud_Engineer_CV.pdf', 'pdf', 15800, true, 1,
   'Настройка CI/CD пайплайнов (GitLab CI, GitHub Actions), мониторинг Prometheus/Grafana, автоматизация рутинных задач на Go и Bash. Базовое администрирование Linux и Docker Swarm.'),
  (3, 2, 4, 'Senior Frontend Engineer (React / TypeScript)', 'uploads/resumes/2/React_Frontend_CV.pdf', 'React_Frontend_CV.pdf', 'pdf', 16400, true, 5,
   '5 лет разработки сложных SPA и SSR интерфейсов на React, TypeScript и Next.js. Опыт оптимизации Web Vitals, построения UI-kit библиотек и интеграции с GraphQL и REST API. Наставничество джуниоров.'),
  (4, 3, 7, 'Lead DevOps / SRE Инженер (K8s & Observability)', 'uploads/resumes/3/Lead_DevOps_CV.pdf', 'Lead_DevOps_CV.pdf', 'pdf', 18200, true, 7,
   'Построение инфраструктуры с нуля на Kubernetes (Bare-metal и Managed Cloud). Внедрение GitOps (ArgoCD), Terraform, Helm, OpenTelemetry, ELK. Опыт выстраивания процессов отказоустойчивости SLA 99.95%.'),
  (5, 4, 2, 'Senior Python / AsyncIO Developer', 'uploads/resumes/4/Python_Developer_CV.pdf', 'Python_Developer_CV.pdf', 'pdf', 14900, true, 4,
   'Экспертиза в разработке асинхронных веб-приложений на FastAPI и SQLAlchemy. Опыт проектирования очередей задач (Celery, RabbitMQ), профилирования сложных SQL-запросов и построения API-шлюзов.'),
  (6, 5, 9, 'QA Automation Engineer (Python & API)', 'uploads/resumes/5/QA_Automation_CV.pdf', 'QA_Automation_CV.pdf', 'pdf', 13700, true, 3,
   'Автоматизация функционального, регрессионного и интеграционного тестирования на Python (Pytest, Requests, Playwright). Встраивание автотестов в CI/CD контур. Опыт нагрузочного тестирования (k6).'),
  (7, 6, 8, 'Data Platform & Infrastructure Engineer', 'uploads/resumes/6/Data_Engineer_CV.pdf', 'Data_Engineer_CV.pdf', 'pdf', 17100, true, 6,
   'Построение корпоративного хранилища данных (DWH) и аналитических пайплайнов. Опыт работы с Apache Spark, Kafka, ClickHouse, Airflow и PostgreSQL. Оптимизация обработки потоковых данных.'),
  (8, 7, 4, 'Middle Frontend React / Next.js Developer', 'uploads/resumes/7/Frontend_CV.pdf', 'Frontend_CV.pdf', 'pdf', 13200, true, 2,
   'Разработка адаптивных интерфейсов и клиентской логики на React 18, Redux Toolkit, Tailwind CSS. Внимание к деталям дизайн-систем в Figma, доступности (a11y) и кроссбраузерности.'),
  (9, 8, 3, 'Senior Java / Spring Boot Developer', 'uploads/resumes/8/Java_Developer_CV.pdf', 'Java_Developer_CV.pdf', 'pdf', 18900, true, 6,
   'Разработка банковских процессинговых систем на Java 17, Spring Boot, Spring Security, Hibernate. Проектирование event-driven архитектуры на Kafka, распределённые транзакции (Saga pattern).')
ON CONFLICT (id) DO UPDATE SET
  title = EXCLUDED.title,
  summary = EXCLUDED.summary,
  experience_years = EXCLUDED.experience_years;

-- 6. Связка резюме с навыками (resume_skills)
DELETE FROM resume_skills;
INSERT INTO resume_skills (resume_id, skill_id, level) VALUES
  -- Resume 1 (Go Dev): Go, Postgres, Docker, gRPC, Git
  (1, 1, 'senior'), (1, 6, 'mid'), (1, 13, 'mid'), (1, 18, 'mid'), (1, 19, 'senior'),
  -- Resume 2 (Cloud / DevOps Jr): Linux, Docker, CI/CD, Go
  (2, 16, 'mid'), (2, 13, 'mid'), (2, 15, 'junior'), (2, 1, 'mid'), (2, 19, 'mid'),
  -- Resume 3 (React Sr): React, TypeScript, REST API, Git
  (3, 10, 'senior'), (3, 12, 'senior'), (3, 17, 'senior'), (3, 19, 'senior'),
  -- Resume 4 (DevOps Lead): K8s, Docker, Linux, CI/CD, Go
  (4, 14, 'senior'), (4, 13, 'senior'), (4, 16, 'senior'), (4, 15, 'senior'), (4, 1, 'mid'),
  -- Resume 5 (Python Sr): Python, Postgres, Redis, Docker, REST
  (5, 2, 'senior'), (5, 6, 'senior'), (5, 8, 'mid'), (5, 13, 'mid'), (5, 17, 'senior'),
  -- Resume 6 (QA Auto): Python, REST, SQL, Git, Docker
  (6, 2, 'senior'), (6, 17, 'senior'), (6, 20, 'mid'), (6, 19, 'mid'), (6, 13, 'junior'),
  -- Resume 7 (Data Eng): Python, Go, Postgres, Docker, Linux
  (7, 2, 'senior'), (7, 1, 'mid'), (7, 6, 'senior'), (7, 13, 'senior'), (7, 16, 'senior'),
  -- Resume 8 (React Mid): React, TypeScript, REST API, Git
  (8, 10, 'mid'), (8, 12, 'mid'), (8, 17, 'mid'), (8, 19, 'mid'),
  -- Resume 9 (Java Sr): Java, Postgres, Docker, REST API
  (9, 3, 'senior'), (9, 6, 'senior'), (9, 13, 'mid'), (9, 17, 'senior')
ON CONFLICT (resume_id, skill_id) DO UPDATE SET level = EXCLUDED.level;

-- 7. Вакансии агентства
INSERT INTO vacancies (id, employer_id, recruiter_id, specialty_id, title, description, salary_min, salary_max, location, work_format, status)
VALUES
  (1, 1, NULL, 1, 'Backend-разработчик Go', 'Разработка сервисов взаимодействия с провайдерами связи и биллинга.', 220000, 300000, 'Москва', 'remote', 'closed'),
  (2, 1, 1, 7, 'DevOps Engineer (Kubernetes & CI/CD)', 'Ищем опытного инженера в команду облачной платформы. Задачи: поддержка высоконагруженных k8s кластеров, построение zero-downtime CI/CD процессов, мониторинг и логирование.', 250000, 320000, 'Москва', 'hybrid', 'open'),
  (3, 2, 2, 2, 'Python-разработчик (FastAPI & AsyncIO)', 'В финтех-сервис требуется разработчик платежного шлюза. Стек: Python 3.11, FastAPI, SQLAlchemy, PostgreSQL, Redis, Kafka, Docker.', 180000, 250000, 'Удаленно', 'remote', 'open'),
  (4, 2, 2, 4, 'Frontend-разработчик React / Next.js', 'Разработка личного кабинета инвестора и аналитических дашбордов. Стек: React 18, TypeScript, Next.js, Redux Toolkit, Tailwind CSS.', 170000, 240000, 'Удаленно', 'remote', 'open'),
  (5, 2, 1, 1, 'Senior Go Developer (Highload платформа платежей)', 'Проектирование и разработка процессинга мгновенных переводов. Высокие требования к отказоустойчивости, скорости отклика (p99 < 15ms) и тестируемости.', 280000, 380000, 'Удаленно', 'remote', 'open'),
  (6, 1, 1, 7, 'Lead DevOps / SRE (Kubernetes & Multi-Cloud)', 'Руководство практикой SRE в компании. Обеспечение стабильности инфраструктуры на 500+ узлов, внедрение Service Mesh, автоматизация Disaster Recovery.', 320000, 430000, 'Москва', 'remote', 'open'),
  (7, 3, 2, 2, 'Senior Python / ML Platform Engineer', 'Разработка внутренней MLOps платформы для обучения и выкатки ML-моделей в прод. Интеграция с Airflow, Triton Server, оптимизация инференса.', 300000, 420000, 'Удаленно', 'remote', 'open'),
  (8, 4, 3, 9, 'Senior QA Automation Engineer (Python)', 'Автоматизация тестирования SOC-платформы: API тесты, контрактное тестирование, проверка производительности и безопасности веб-интерфейсов.', 210000, 290000, 'Удаленно', 'remote', 'open'),
  (9, 3, 3, 8, 'Data Platform Engineer (Kafka, ClickHouse)', 'Создание корпоративного озера данных. Настройка потоковых ETL/ELT конвейеров на Kafka и Flink, администрирование аналитических кластеров ClickHouse.', 270000, 370000, 'Москва', 'remote', 'open'),
  (10, 1, 3, 3, 'Java Backend Developer (Spring Boot, Kafka)', 'Разработка распределённой системы документооборота и корпоративного портала на Spring Boot 3, Kafka и PostgreSQL.', 240000, 330000, 'Москва', 'hybrid', 'open'),
  (11, 1, NULL, 7, 'Инфраструктурный инженер / Linux SysAdmin', 'Поддержка офисной и серверной ИТ-инфраструктуры, настройка VPN, Nginx, мониторинга Zabbix/Prometheus, резервного копирования.', 140000, 190000, 'Москва', 'office', 'open'),
  (12, 4, NULL, 4, 'Junior+/Middle Web Frontend Developer', 'Верстка и разработка интерактивных модулей для сайта компании и веб-консоли операторов безопасности на React и TypeScript.', 120000, 170000, 'Москва', 'office', 'open')
ON CONFLICT (id) DO UPDATE SET
  title = EXCLUDED.title,
  description = EXCLUDED.description,
  salary_min = EXCLUDED.salary_min,
  salary_max = EXCLUDED.salary_max,
  status = EXCLUDED.status,
  recruiter_id = EXCLUDED.recruiter_id;

-- 8. Навыки вакансий (vacancy_skills)
DELETE FROM vacancy_skills;
INSERT INTO vacancy_skills (vacancy_id, skill_id, is_required) VALUES
  -- Vacancy 1: Go (req), Postgres (req), Docker (opt)
  (1, 1, true), (1, 6, true), (1, 13, false),
  -- Vacancy 2: Kubernetes (req), Docker (req), Linux (req), CI/CD (req), Go (opt)
  (2, 14, true), (2, 13, true), (2, 16, true), (2, 15, true), (2, 1, false),
  -- Vacancy 3: Python (req), PostgreSQL (req), Redis (opt), Docker (opt), REST API (req)
  (3, 2, true), (3, 6, true), (3, 8, false), (3, 13, false), (3, 17, true),
  -- Vacancy 4: React (req), TypeScript (req), REST API (req), Git (opt)
  (4, 10, true), (4, 12, true), (4, 17, true), (4, 19, false),
  -- Vacancy 5: Go (req), PostgreSQL (req), gRPC (req), Docker (opt), Redis (opt)
  (5, 1, true), (5, 6, true), (5, 18, true), (5, 13, false), (5, 8, false),
  -- Vacancy 6: Kubernetes (req), Linux (req), Docker (req), CI/CD (req), Go (opt)
  (6, 14, true), (6, 16, true), (6, 13, true), (6, 15, true), (6, 1, false),
  -- Vacancy 7: Python (req), Docker (req), PostgreSQL (opt), Linux (opt)
  (7, 2, true), (7, 13, true), (7, 6, false), (7, 16, false),
  -- Vacancy 8: Python (req), REST API (req), SQL (opt), Docker (opt)
  (8, 2, true), (8, 17, true), (8, 20, false), (8, 13, false),
  -- Vacancy 9: Python (opt), Go (opt), PostgreSQL (req), Linux (req), Docker (req)
  (9, 2, false), (9, 1, false), (9, 6, true), (9, 16, true), (9, 13, true),
  -- Vacancy 10: Java (req), PostgreSQL (req), Docker (opt), REST API (req)
  (10, 3, true), (10, 6, true), (10, 13, false), (10, 17, true),
  -- Vacancy 11: Linux (req), Docker (opt), CI/CD (opt)
  (11, 16, true), (11, 13, false), (11, 15, false),
  -- Vacancy 12: React (req), TypeScript (req), Git (opt)
  (12, 10, true), (12, 12, true), (12, 19, false);

-- 9. Заявки кандидатов по этапам воронки (Applications)
DELETE FROM application_history;
DELETE FROM interviews;
DELETE FROM applications;

INSERT INTO applications (id, vacancy_id, candidate_id, resume_id, source, stage, recruiter_note)
VALUES
  -- Вакансия 2 (DevOps Engineer, Recruiter 1)
  (1, 2, 3, 4, 'self_apply', 'interview', 'Сильный кандидат с опытом k8s в банке, запросил 300к. Назначено интервью с техлидом.'),
  (2, 2, 1, 2, 'self_apply', 'new', 'Откликнулся самостоятельно на junior/middle позицию в cloud-команду.'),
  (3, 2, 4, 5, 'recruiter_invite', 'screening', 'Приглашен по результатам поиска в базе резюме. Обсудили переквалификацию в SRE.'),
  (4, 2, 6, 7, 'recruiter_invite', 'tech_interview', 'Успешно прошел скрининг, выполнил тестовое задание по Terraform/Helm.'),
  (5, 2, 5, 6, 'self_apply', 'rejected', 'Недостаточный практический опыт с кластерами Kubernetes.'),

  -- Вакансия 3 (Python FastAPI, Recruiter 2)
  (6, 3, 4, 5, 'self_apply', 'offer', 'Идеальное совпадение по стеку FastAPI и базам данных. Выставлен оффер на 240 000 руб.'),
  (7, 3, 6, 7, 'recruiter_invite', 'interview', 'Опыт высоконагруженных очередей, хорошее впечатление после скрининга.'),
  (8, 3, 5, 6, 'self_apply', 'screening', 'Первичный контакт состоялся, запрошено портфолио pet-проектов на Python.'),
  (9, 3, 7, 8, 'self_apply', 'rejected', 'Профиль фронтенд-разработчика, подача заявки была ошибочной.'),

  -- Вакансия 5 (Senior Go Developer, Recruiter 1)
  (10, 5, 1, 1, 'self_apply', 'tech_interview', 'Отличное прохождение скрининга, приглашён на live coding сессию с архитектором.'),
  (11, 5, 8, 9, 'self_apply', 'new', 'Новый отклик кандидата с сильным бэкграундом в многопоточности.'),

  -- Вакансия 6 (Lead DevOps, Recruiter 1)
  (12, 6, 3, 4, 'recruiter_invite', 'offer', 'Финальный этап согласования компенсационного пакета с вице-президентом по ИТ.'),

  -- Вакансия 8 (QA Automation, Recruiter 3)
  (13, 8, 5, 6, 'recruiter_invite', 'interview', 'Прекрасный опыт автоматизации на Python, назначена встреча с QA Lead.'),

  -- Вакансия 9 (Data Platform, Recruiter 3)
  (14, 9, 6, 7, 'self_apply', 'screening', 'Кандидат подтвердил опыт построения DWH и готовность к гибридному графику.'),

  -- Вакансия 10 (Java Backend, Recruiter 3)
  (15, 10, 8, 9, 'recruiter_invite', 'interview', 'Согласована дата онлайн-интервью с командой биллинга.'),

  -- Вакансия 11 (Общий пул)
  (16, 11, 1, 2, 'self_apply', 'new', 'Отклик в общем списке, ожидает назначения рекрутера агентства.'),

  -- Вакансия 12 (Общий пул)
  (17, 12, 2, 3, 'self_apply', 'new', 'Отклик по направлению фронтенд, ожидает распределения в работу.');

-- 10. История движения по этапам (Application History)
INSERT INTO application_history (application_id, old_stage, new_stage, changed_by, comment, changed_at)
VALUES
  (1, 'new', 'screening', 2, 'Кандидат приглашён на скрининг', '2026-11-05 10:00:00+03'),
  (1, 'screening', 'interview', 2, 'Скрининг пройден успешно, назначена встреча с работодателем', '2026-11-06 14:30:00+03'),
  (3, 'new', 'screening', 2, 'Инвайт рекрутера из публичной базы резюме', '2026-11-06 11:15:00+03'),
  (4, 'new', 'screening', 2, 'Первичный созвон 15 минут', '2026-11-04 16:00:00+03'),
  (4, 'screening', 'interview', 2, 'Интервью с нанимающим менеджером', '2026-11-05 12:00:00+03'),
  (4, 'interview', 'tech_interview', 2, 'Техническое задание выполнено отлично, приглашен на live-coding', '2026-11-07 10:00:00+03'),
  (5, 'new', 'screening', 2, 'Первичный скоринг профиля', '2026-11-06 15:00:00+03'),
  (5, 'screening', 'rejected', 2, 'Недостаточный практический опыт с кластерами Kubernetes', '2026-11-07 11:00:00+03'),
  (6, 'new', 'screening', 3, 'Скрининг по телефону 20 минут', '2026-11-03 11:00:00+03'),
  (6, 'screening', 'interview', 3, 'Интервью с командой стартапа', '2026-11-04 15:30:00+03'),
  (6, 'interview', 'tech_interview', 3, 'Решение алгоритмических задач', '2026-11-05 16:00:00+03'),
  (6, 'tech_interview', 'offer', 3, 'Оффер согласован с СЕО компании на 240к', '2026-11-07 12:00:00+03'),
  (10, 'new', 'screening', 2, 'Скрининг пройден на 100%', '2026-11-06 16:00:00+03'),
  (10, 'screening', 'tech_interview', 2, 'Перевод на тех. секцию в обход общего интервью по согласованию', '2026-11-07 13:45:00+03'),
  (12, 'new', 'screening', 2, 'Инвайт рекрутера', '2026-11-02 10:00:00+03'),
  (12, 'screening', 'interview', 2, 'Интервью с CTO', '2026-11-03 14:00:00+03'),
  (12, 'interview', 'tech_interview', 2, 'Защита архитектурного проекта', '2026-11-05 11:00:00+03'),
  (12, 'tech_interview', 'offer', 2, 'Согласован оффер на 400 000 руб.', '2026-11-06 17:00:00+03');

-- 11. Назначенные собеседования (Interviews)
INSERT INTO interviews (id, application_id, scheduled_at, duration_min, format, link_or_addr, result, feedback, created_by)
VALUES
  (1, 1, '2026-11-12 11:00:00+03', 60, 'online', 'https://meet.google.com/xyz-rec-pro', 'pending', '', 1),
  (2, 7, '2026-11-14 15:00:00+03', 45, 'online', 'https://zoom.us/j/9876543210', 'pending', '', 2),
  (3, 13, '2026-11-15 16:30:00+03', 60, 'online', 'https://telemost.yandex.ru/j/12345678', 'pending', '', 3),
  (4, 15, '2026-11-18 14:00:00+03', 60, 'offline', 'г. Москва, ул. Лесная 5, БЦ Белая Площадь, переговорная 402', 'pending', '', 3),
  (5, 4, '2026-11-05 12:00:00+03', 60, 'online', 'https://meet.google.com/tech-int-done', 'passed', 'Кандидат продемонстрировал глубокое понимание устройства Kubernetes, CNI и CSI драйверов. Рекомендуем к тех. интервью.', 1);

-- 12. Аудит-лог (Audit Log)
DELETE FROM audit_log;
INSERT INTO audit_log (id, entity_type, entity_id, action, performed_by, performed_at, details)
VALUES
  (1, 'user', 1, 'user_registered', 1, '2026-11-01 09:00:00+03', '{"role":"admin","email":"admin@agency.ru"}'),
  (2, 'user', 2, 'user_registered', 1, '2026-11-01 09:15:00+03', '{"role":"recruiter","name":"Елена Васильева"}'),
  (3, 'user', 4, 'employer_registered', 4, '2026-11-01 10:30:00+03', '{"company":"ООО ТехКорп","inn":"7701234567"}'),
  (4, 'vacancy', 2, 'vacancy_created', 2, '2026-11-01 11:00:00+03', '{"title":"DevOps Engineer (Kubernetes & CI/CD)","employer_id":1}'),
  (5, 'user', 6, 'user_registered', 6, '2026-11-02 12:00:00+03', '{"role":"candidate","name":"Иван Иванов"}'),
  (6, 'resume', 1, 'resume_created', 6, '2026-11-02 12:20:00+03', '{"title":"Middle+ Go Backend Developer","format":"pdf"}'),
  (7, 'vacancy', 5, 'vacancy_created', 2, '2026-11-03 14:00:00+03', '{"title":"Senior Go Developer (Highload)","salary_min":280000}'),
  (8, 'application', 1, 'application_created', 8, '2026-11-05 09:50:00+03', '{"vacancy_id":2,"candidate":"Алексей Новиков"}'),
  (9, 'application', 1, 'stage_changed', 2, '2026-11-05 10:00:00+03', '{"old_stage":"new","new_stage":"screening"}'),
  (10, 'interview', 1, 'interview_scheduled', 2, '2026-11-06 14:30:00+03', '{"format":"online","date":"12.11.2026 11:00"}'),
  (11, 'user', 12, 'employer_registered', 12, '2026-11-06 15:00:00+03', '{"company":"АО ДатаПлатформа","email":"hr@dataplat.ru"}'),
  (12, 'vacancy', 7, 'vacancy_created', 3, '2026-11-06 15:30:00+03', '{"title":"Senior Python / ML Platform Engineer"}'),
  (13, 'application', 6, 'stage_changed', 3, '2026-11-07 12:00:00+03', '{"old_stage":"tech_interview","new_stage":"offer","comment":"Оффер 240к"}'),
  (14, 'vacancy', 11, 'vacancy_created', 4, '2026-11-07 13:00:00+03', '{"title":"Инженер инфраструктуры / Linux SysAdmin","pool":"general"}'),
  (15, 'application', 5, 'stage_changed', 2, '2026-11-07 13:30:00+03', '{"old_stage":"screening","new_stage":"rejected","comment":"Недостаточный опыт k8s"}');

-- 13. Синхронизация генераторов последовательностей
SELECT setval('users_id_seq', (SELECT MAX(id) FROM users));
SELECT setval('recruiters_id_seq', (SELECT MAX(id) FROM recruiters));
SELECT setval('employers_id_seq', (SELECT MAX(id) FROM employers));
SELECT setval('candidates_id_seq', (SELECT MAX(id) FROM candidates));
SELECT setval('skills_id_seq', (SELECT MAX(id) FROM skills));
SELECT setval('vacancies_id_seq', (SELECT MAX(id) FROM vacancies));
SELECT setval('resumes_id_seq', (SELECT MAX(id) FROM resumes));
SELECT setval('applications_id_seq', (SELECT MAX(id) FROM applications));
SELECT setval('application_history_id_seq', (SELECT MAX(id) FROM application_history));
SELECT setval('interviews_id_seq', (SELECT MAX(id) FROM interviews));
SELECT setval('audit_log_id_seq', (SELECT MAX(id) FROM audit_log));
