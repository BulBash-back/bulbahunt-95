(function () {
  'use strict';

  var STORAGE_KEY = 'win95_lang';
  var currentLang = localStorage.getItem(STORAGE_KEY) === 'en' ? 'en' : 'ru';

  // Original Russian values cached losslessly so RU <-> EN <-> RU never degrades
  var origTextMap = new WeakMap();
  var origAttrMap = new WeakMap();
  var origHtmlMap = new WeakMap();
  var origDocTitle = null;

  // HTML menu items with underlined Win95 accelerator keys
  var HTML_DICT = {
    'Файл': '<u>F</u>ile',
    'Правка': '<u>E</u>dit',
    'Вид': '<u>V</u>iew',
    'Вакансии': '<u>V</u>acancies',
    'Резюме': '<u>R</u>esumes',
    'Отклики': '<u>A</u>pplications',
    'Воронка': '<u>P</u>ipeline',
    'Интервью': '<u>I</u>nterviews',
    'Заявка': '<u>R</u>equest',
    'Пользователи': '<u>U</u>sers',
    'Аудит': '<u>A</u>udit',
    'Скоринг': '<u>S</u>coring',
    'Справка': '<u>H</u>elp',
    'Кандидаты': '<u>C</u>andidates'
  };

  // Exhaustive RU -> EN UI dictionary
  var DICT = {
    // App & Window Titles
    'BulBaHunt 95 — Автоматизированная ИС Рекрутинга': 'BulBaHunt 95 — Automated Recruitment IS',
    'LOGIN.EXE — Авторизация пользователя [BulBaHunt 95]': 'LOGIN.EXE — User Authentication [BulBaHunt 95]',
    'SETUP.EXE — Мастер регистрации BulBaHunt 95': 'SETUP.EXE — BulBaHunt 95 Registration Wizard',
    'SETUP.EXE — Мастер создания новой учетной записи': 'SETUP.EXE — New Account Setup Wizard',
    'THEMES_CONFIG.EXE — Выбор темы рабочего стола': 'THEMES_CONFIG.EXE — Desktop Theme Selector',
    'THEMES_CONFIG.EXE — Свойства: Темы и Звук': 'THEMES_CONFIG.EXE — Properties: Themes & Sound',
    'KPI и аналитика — Админ-панель — BulBaHunt 95': 'KPI & Analytics — Admin Panel — BulBaHunt 95',
    'Все заявки — Админ-панель — BulBaHunt 95': 'All Applications — Admin Panel — BulBaHunt 95',
    'Модерация резюме — Админ-панель — BulBaHunt 95': 'Resume Moderation — Admin Panel — BulBaHunt 95',
    'Справочник навыков — Админ-панель — BulBaHunt 95': 'Skills Directory — Admin Panel — BulBaHunt 95',
    'Специализации — Админ-панель — BulBaHunt 95': 'Specialties — Admin Panel — BulBaHunt 95',
    'Мои навыки — BulBaHunt 95': 'My Skills — BulBaHunt 95',
    'Наши вакансии — BulBaHunt 95': 'Our Vacancies — BulBaHunt 95',
    'Подать заявку на подбор — BulBaHunt 95': 'Submit Hiring Request — BulBaHunt 95',
    'Назначить собеседование — BulBaHunt 95': 'Schedule Interview — BulBaHunt 95',
    'Новая вакансия — BulBaHunt 95': 'New Vacancy — BulBaHunt 95',
    'Редактирование вакансии — BulBaHunt 95': 'Edit Vacancy — BulBaHunt 95',

    // Window Headers & Banners
    'ADMIN_DASHBOARD.EXE — [МОНИТОРИНГ БД, KPI РЕКРУТЕРОВ И СИСТЕМНЫЙ СТАТУС // v4.2 PROD]': 'ADMIN_DASHBOARD.EXE — [DB MONITORING, RECRUITER KPI & SYSTEM STATUS // v4.2 PROD]',
    'APPLICATIONS_LEDGER.EXE — История откликов кандидата [v4.0 PROD]': 'APPLICATIONS_LEDGER.EXE — Candidate Application History [v4.0 PROD]',
    'APPLICATIONS_MASTER_LEDGER.EXE — Полный реестр откликов и воронки': 'APPLICATIONS_MASTER_LEDGER.EXE — Full Applications & Funnel Registry',
    'AUDIT_TRAIL.EXE — [Журнал аудита действий // SYS_AUDIT_LOG]': 'AUDIT_TRAIL.EXE — [Action Audit Log // SYS_AUDIT_LOG]',
    'CANDIDATES_DIRECTORY.EXE — База публичных резюме IT-специалистов [v4.2 PROD]': 'CANDIDATES_DIRECTORY.EXE — Public IT Resume Directory [v4.2 PROD]',
    'DICTIONARY_SKILLS.EXE — Глобальный справочник профессиональных навыков': 'DICTIONARY_SKILLS.EXE — Global Professional Skills Dictionary',
    'DICTIONARY_SPECIALTIES.EXE — Категории специализаций': 'DICTIONARY_SPECIALTIES.EXE — Specialty Categories',
    'EMPLOYER_DESKTOP.EXE — [КАБИНЕТ КОМПАНИИ // СТАТУС ПОДБОРА v4.2 PROD]': 'EMPLOYER_DESKTOP.EXE — [COMPANY WORKSPACE // HIRING STATUS v4.2 PROD]',
    'EMPLOYER_VACANCIES.EXE — Реестр вакансий компании [v4.2 PROD]': 'EMPLOYER_VACANCIES.EXE — Company Vacancy Registry [v4.2 PROD]',
    'HIRING_PIPELINE_DESK — Мои открытые вакансии': 'HIRING_PIPELINE_DESK — My Open Vacancies',
    'INTERVIEW_DISPATCH.EXE — Назначить дату и слот интервью': 'INTERVIEW_DISPATCH.EXE — Schedule Interview Date & Slot',
    'INTERVIEW_SCHEDULER.EXE — Расписание и результаты собеседований [v4.2 PROD]': 'INTERVIEW_SCHEDULER.EXE — Interview Schedule & Results [v4.2 PROD]',
    'JOB_CATALOG_EXPLORER.EXE — Поиск и сопоставление вакансий [v4.0 PROD]': 'JOB_CATALOG_EXPLORER.EXE — Vacancy Search & Matching [v4.0 PROD]',
    'KPI_ANALYTICS.EXE — SQL-представления и метрики эффективности': 'KPI_ANALYTICS.EXE — SQL Views & Performance Metrics',
    'KPI И ЭФФЕКТИВНОСТЬ РЕКРУТЕРОВ (VIEW: vw_recruiter_kpi)': 'RECRUITER KPI & EFFICIENCY (VIEW: vw_recruiter_kpi)',
    'RESUME_MODERATION.EXE — Реестр и управление видимостью резюме': 'RESUME_MODERATION.EXE — Resume Registry & Visibility Control',
    'RESUME_STORAGE.EXE — Управление резюме соискателя [v4.0 PROD]': 'RESUME_STORAGE.EXE — Candidate Resume Storage [v4.0 PROD]',
    'RESUME_UPLOAD_WIZARD.EXE — Загрузка резюме [PDF / DOCX]': 'RESUME_UPLOAD_WIZARD.EXE — Resume Upload [PDF / DOCX]',
    'SKILLS_MANAGER.EXE — Сведения об управлении навыками': 'SKILLS_MANAGER.EXE — Skills Management Info',
    'SUBMIT_VACANCY.EXE — Подача заявки на подбор персонала в агентство': 'SUBMIT_VACANCY.EXE — Submit Agency Hiring Request',
    'USER_PROFILE_CONFIG.EXE — [Настройки профиля соискателя]': 'USER_PROFILE_CONFIG.EXE — [Candidate Profile Settings]',
    'USER_REGISTRY.EXE — [Управление учетными записями // SYS_USERS]': 'USER_REGISTRY.EXE — [User Account Management // SYS_USERS]',
    'VACANCY_LEDGER.EXE — Реестр вакансий в работе [v4.2 PROD]': 'VACANCY_LEDGER.EXE — Active Vacancies Ledger [v4.2 PROD]',
    'VACANCY_REGISTRY.EXE — [Реестр всех вакансий системы // PROCEDURE close_vacancy]': 'VACANCY_REGISTRY.EXE — [All System Vacancies // PROCEDURE close_vacancy]',
    'SYSTEM_ALERT: Ошибка операции': 'SYSTEM_ALERT: Operation Error',
    'SYSTEM_INFO: Операция выполнена успешно': 'SYSTEM_INFO: Operation Completed Successfully',
    'SYSTEM_INFO': 'SYSTEM_INFO',

    // Navigation & Sidebar
    'БЫСТРЫЙ ДОСТУП': 'QUICK ACCESS',
    'Рабочий стол': 'Desktop',
    'Рабочий стол [F1]': 'Desktop [F1]',
    'Главный дашборд': 'Main Dashboard',
    'Каталог вакансий': 'Vacancy Catalog',
    'Мои резюме': 'My Resumes',
    'Мои резюме [F3]': 'My Resumes [F3]',
    'Мои отклики': 'My Applications',
    'Профиль соискателя': 'Candidate Profile',
    'Вакансии и воронка': 'Vacancies & Funnel',
    'База резюме': 'Resume Database',
    'Собеседования': 'Interviews',
    'Наши вакансии': 'Our Vacancies',
    'Наши вакансии [F2]': 'Our Vacancies [F2]',
    'Подать заявку': 'Submit Request',
    'Пользователи': 'Users',
    'Пользователи [F2]': 'Users [F2]',
    'Все вакансии': 'All Vacancies',
    'Все вакансии →': 'All Vacancies →',
    'Всего вакансий': 'Total Vacancies',
    '+ Заявка': '+ Request',
    '// Кандидаты]': '// Candidates]',
    'Мастер регистрации профиля': 'Profile Registration Wizard',
    'НАВЫКИ И СТЕК В ЭТОМ РЕЗЮМЕ (ДЛЯ MATCH SCORE):': 'SKILLS & STACK IN THIS RESUME (FOR MATCH SCORE):',
    'Общее': 'General',
    'Подбор персонала': 'Recruitment',
    'Публичные резюме': 'Public Resumes',
    'Рекрутер не оставил дополнительного комментария.': 'Recruiter left no additional comment.',
    'Скачать резюме': 'Download Resume',
    'db (Базы данных)': 'db (Databases)',
    'Все заявки': 'All Applications',
    'Справочники': 'Dictionaries',
    'Справочники системы': 'System Dictionaries',
    'KPI и отчеты': 'KPI & Reports',
    'Аудит-лог': 'Audit Log',
    'Аудит-лог [F8]': 'Audit Log [F8]',
    'Выход': 'Log Out',
    'Войти': 'Sign In',
    'Регистрация': 'Register',
    'Пуск': 'Start',
    'Завершение работы': 'Shut Down',
    'Завершить сессию': 'End Session',
    'Сменить аккаунт': 'Switch Account',
    'Темы оформления...': 'Appearance Themes...',
    'Бульба-Советник (Alt+C)': 'BulBa Assistant (Alt+C)',
    'Бульба-Советник системы [Alt+C]': 'System Assistant BulBa [Alt+C]',
    'Звук: ВКЛ': 'Sound: ON',
    'Звук: ВЫКЛ': 'Sound: OFF',
    'Сеть подключена: 100 Мбит/с': 'Network connected: 100 Mbps',
    'Настройка темы оформления [Палитра]': 'Configure Theme [Palette]',
    'Звуковые эффекты Windows 95': 'Windows 95 Sound Effects',
    'Звуки системы Win95': 'Win95 System Sounds',
    'Свернуть': 'Minimize',
    'Развернуть': 'Maximize',
    'Закрыть': 'Close',

    // Theme Modal & Themes
    'ЦВЕТОВАЯ СХЕМА РАБОЧЕГО СТОЛА': 'DESKTOP COLOR SCHEME',
    'ЗВУКОВАЯ СХЕМА (WEB AUDIO PCM)': 'SOUND SCHEME (WEB AUDIO PCM)',
    'Включить ретро-звуки Windows 95 (клики, Tada!, фанфары)': 'Enable Windows 95 retro sounds (clicks, Tada!, chords)',
    '🎵 Тест: Tada!': '🎵 Test: Tada!',
    '🔔 Тест: Аккорд': '🔔 Test: Chord',
    '🔘 Тест: Клик': '🔘 Test: Click',
    'Схема:': 'Scheme:',
    'Выберите цветовую схему оформления и шейдера:': 'Select interface and shader color theme:',
    'Выбор цветовой темы рабочего стола': 'Select desktop color theme',
    'Сменить тему...': 'Change theme...',
    '🎨 Темы': '🎨 Themes',
    'Применить': 'Apply',
    'Отмена': 'Cancel',
    '[ OK ] Закрыть': '[ OK ] Close',
    'Teal 95 (Классический Windows 95)': 'Teal 95 (Classic Windows 95)',
    'Matrix Hacker (Зелёный терминал)': 'Matrix Hacker (Green Terminal)',
    'Cyberpunk Neon 2077 (Синтвейв)': 'Cyberpunk Neon 2077 (Synthwave)',
    'Desert Sand (Пустынный пергамент)': 'Desert Sand (Warm Parchment)',
    'Windows NT Cobalt (Индустриальный синий)': 'Windows NT Cobalt (Industrial Blue)',
    'Burgundy Royale (Винтаж бордо)': 'Burgundy Royale (Vintage Burgundy)',
    'Slate Monochrome (Тёмный графит)': 'Slate Monochrome (Dark Graphite)',
    '🌊 Authentic Teal (Стандартная Windows 95)': '🌊 Authentic Teal (Classic Windows 95)',
    '🟢 Matrix Terminal (Зеленый люминофор)': '🟢 Matrix Terminal (Green Phosphor)',
    '🌆 Neon Cyberpunk (Синтвейв / Неон)': '🌆 Neon Cyberpunk (Synthwave / Neon)',
    '🏜️ Desert 256 (Теплый песок / Винтаж)': '🏜️ Desert 256 (Warm Sand / Vintage)',
    '🔵 Windows NT Cobalt (Синий лед)': '🔵 Windows NT Cobalt (Ice Blue)',
    '🍷 Royal Burgundy (Бордовый бархат)': '🍷 Royal Burgundy (Velvet Burgundy)',
    '🌑 Dark Slate (Темный графит)': '🌑 Dark Slate (Dark Graphite)',

    // Clippy Widget
    '💡 BULBA.EXE — Советник': '💡 BULBA.EXE — Advisor',
    '💡 BULBA.EXE — Советник системы': '💡 BULBA.EXE — System Advisor',
    'BULBA.EXE — Нажмите для совета!': 'BULBA.EXE — Click for a tip!',
    'Закрыть облачко совета': 'Close tip bubble',
    'Показать следующий совет': 'Show next tip',
    'Полностью убрать советника (можно вызвать кнопкой 🥔 в трее или через Пуск)': 'Hide assistant completely (summon via 🥔 in tray or Start)',
    'Дальше ❯': 'Next ❯',
    'Убрать ✕': 'Hide ✕',

    // Auth (Login & Register)
    'Введите учетные данные для авторизации в системе': 'Enter your credentials to sign in to the system',
    'ОШИБКА АВТОРИЗАЦИИ': 'AUTHENTICATION ERROR',
    'Email пользователя:': 'User Email:',
    'Email пользователя': 'User Email',
    'Email адрес *': 'Email Address *',
    'Email (системный логин):': 'Email (system login):',
    'Пароль доступа:': 'Access Password:',
    'Пароль (минимум 6 символов) *': 'Password (min 6 characters) *',
    'Мастер регистрации...': 'Registration Wizard...',
    'Регистрация профиля': 'Register Profile',
    'Вход в систему': 'Sign In',
    'Вход': 'Login',
    '[ OK ] Вход': '[ OK ] Sign In',
    '[ Регистрация → ]': '[ Register → ]',
    'C:\\README.TXT — Тестовые профили для демонстрации:': 'C:\\README.TXT — Demo test profiles:',
    'Быстрый вход': 'Quick fill',
    'Администратор': 'Administrator',
    'Рекрутер (Анна)': 'Recruiter (Anna)',
    'Компания (ТехКорп)': 'Company (TechCorp)',
    'Соискатель (Иван)': 'Candidate (Ivan)',
    'Пароль для всех:': 'Password for all:',
    '(подставляется в 1 клик)': '(1-click autofill)',
    'Перезагрузка...': 'Reboot...',
    'Шаг 1 из 1: выберите тип учетной записи и заполните реквизиты': 'Step 1 of 1: choose account type and fill in details',
    '👤 Профиль соискателя (IT)': '👤 Candidate Profile (IT)',
    '🏢 Профиль компании (Работодатель)': '🏢 Company Profile (Employer)',
    'Имя *': 'First Name *',
    'Фамилия *': 'Last Name *',
    'Название компании / юрлица *': 'Company / Legal Name *',
    'Контактное лицо:': 'Contact Person:',
    'Телефон:': 'Phone:',
    'ИНН организации (необязательно):': 'Tax ID / INN (optional):',
    '← Отмена [Вход]': '← Cancel [Sign In]',
    '[ Далее > ] Зарегистрироваться': '[ Next > ] Register',
    '[ Далее > ] Зарегистрироваться как соискатель': '[ Next > ] Register as Candidate',
    '[ Далее > ] Зарегистрировать компанию': '[ Next > ] Register Company',

    // BSOD
    'Нажмите любую клавишу или кликните для возврата на рабочий стол BulBaHunt 95': 'Press any key or click to return to the BulBaHunt 95 desktop',
    'BulBaHunt 95 v4.0 Build 950 (C) 1995-2026 Агентство': 'BulBaHunt 95 v4.0 Build 950 (C) 1995-2026 Agency',

    // Stages & Statuses
    '01. НОВЫЕ': '01. NEW',
    '02. СКРИНИНГ': '02. SCREENING',
    '03. ИНТЕРВЬЮ': '03. INTERVIEW',
    '04. ТЕХ. ЭТАП': '04. TECH STAGE',
    '05. ОФФЕР': '05. OFFER',
    '06. НАНЯТ 🎉': '06. HIRED 🎉',
    '07. ОТКАЗ ✕': '07. REJECTED ✕',
    'Новый': 'New',
    'Скрининг': 'Screening',
    'Интервью': 'Interview',
    'Собеседование': 'Interview',
    'Тех. интервью': 'Tech Interview',
    'Тех. этап': 'Tech Stage',
    'Оффер': 'Offer',
    'Нанят': 'Hired',
    'Принят ✅': 'Hired ✅',
    'Отклонён': 'Rejected',
    'Отказ ❌': 'Rejected ❌',
    'Открыта': 'Open',
    'Открытые': 'Open',
    'Закрыта': 'Closed',
    'Закрыто': 'Closed',
    'Закрытые': 'Closed',
    '[ЗАКРЫТА]': '[CLOSED]',
    'В работе': 'In Progress',
    'в работе': 'in progress',
    'В процессе': 'In Progress',
    'в процессе': 'in progress',
    'Черновик': 'Draft',
    'Пройдено ✅': 'Passed ✅',
    'Пройдено': 'Passed',
    'Не пройдено ❌': 'Failed ❌',
    'Не прошёл': 'Failed',
    'Ожидает проведения': 'Pending',
    'Ожидает': 'Pending',
    'Успешно': 'Passed',
    'Успешно закрыто': 'Successfully Closed',
    'Не явился': 'No Show',
    'Онлайн': 'Online',
    'Очно': 'On-site',
    'Удаленно': 'Remote',
    '🌐 Удаленно': '🌐 Remote',
    'Гибрид': 'Hybrid',
    'Гибридный': 'Hybrid',
    'Гибридный график': 'Hybrid schedule',
    '🏢 Гибрид': '🏢 Hybrid',
    'Офис': 'Office',
    '🏢 Офис': '🏢 Office',
    'Публичное': 'Public',
    '● Публичное': '● Public',
    'Скрыто': 'Hidden',
    '○ Скрыто': '○ Hidden',
    '● Активен': '● Active',
    '✕ Заблокирован': '✕ Blocked',
    'Заблокировать': 'Block',
    'Разблокировать': 'Unblock',
    '● АКТИВНО ИЩУ РАБОТУ': '● ACTIVELY LOOKING',
    '🟢 Активно ищу работу': '🟢 Actively looking for a job',
    'РАССМАТРИВАЮ ПРЕДЛОЖЕНИЯ': 'OPEN TO OFFERS',
    '🟡 Рассматриваю предложения': '🟡 Open to offers',
    'НЕ ИЩУ': 'NOT LOOKING',
    '⚪ Не ищу работу': '⚪ Not looking for a job',
    '● АКТИВНЫЙ ПОДБОР': '● ACTIVE HIRING',
    '● ДОГОВОР ПОДБОРА АКТИВЕН': '● HIRING CONTRACT ACTIVE',
    'СТАТУС: ONLINE': 'STATUS: ONLINE',
    'СЛОТЫ_НАЗНАЧЕНЫ': 'SLOTS_ASSIGNED',

    // Common UI Buttons, Labels & Table Headers
    'Название вакансии': 'Vacancy Title',
    'Вакансия': 'Vacancy',
    'Вакансия:': 'Vacancy:',
    'Компания': 'Company',
    'Позиция': 'Position',
    'Кандидат': 'Candidate',
    'Кандидаты': 'Candidates',
    'Зарплата': 'Salary',
    'Зарплатная вилка': 'Salary Range',
    'Зарплатная вилка:': 'Salary range:',
    'Зарплата от (руб.):': 'Salary from (RUB):',
    'Зарплата до (руб.):': 'Salary to (RUB):',
    'до (руб.):': 'to (RUB):',
    'Специализация': 'Specialty',
    'Специализация:': 'Specialty:',
    'Специализация / Направление': 'Specialty / Track',
    'Специализация (категория):': 'Specialty (category):',
    'Специализации →': 'Specialties →',
    'Формат работы': 'Work Format',
    'Формат работы:': 'Work Format:',
    'Формат': 'Format',
    'Формат:': 'Format:',
    'Формат проведения:': 'Interview format:',
    'Город': 'City',
    'Город:': 'City:',
    'Город / Локация:': 'City / Location:',
    'Город проживания:': 'City of residence:',
    'Локация:': 'Location:',
    'Опыт': 'Experience',
    'Опыт:': 'Experience:',
    'Опыт работы:': 'Work experience:',
    'Опыт работы (лет):': 'Work experience (years):',
    'Опыт от (лет):': 'Min experience (years):',
    'Лет': 'Yrs',
    'лет': 'yrs',
    'Статус': 'Status',
    'Статус вакансии:': 'Vacancy status:',
    'Статус поиска:': 'Job search status:',
    'Статус поиска работы:': 'Job search status:',
    'Действие': 'Action',
    'Действия': 'Actions',
    'Детали': 'Details',
    'Детали [F4]': 'Details [F4]',
    'Детали и отклик →': 'Details & Apply →',
    'Подробнее →': 'More details →',
    'Карточка': 'Card',
    'Карточка кандидата →': 'Candidate Profile →',
    'Профиль': 'Profile',
    'Профиль резюме': 'Resume Profile',
    'Дата создания': 'Created At',
    'Дата регистрации': 'Registered At',
    'Дата заявки': 'Applied At',
    'Дата отклика': 'Application Date',
    'Дата отклика / добавления': 'Applied / Added Date',
    'Дата и время': 'Date & Time',
    'Дата и время *': 'Date & Time *',
    'Создана': 'Created',
    'СОЗДАНА:': 'CREATED:',
    'Загружено:': 'Uploaded:',
    'Категория': 'Category',
    'Категория:': 'Category:',
    'Ключ': 'Key',
    'Объект': 'Entity',
    'Операция': 'Operation',
    'Детали события (JSON)': 'Event Details (JSON)',
    'Ответственный (User)': 'Actor (User)',
    'Ответственный рекрутер': 'Assigned Recruiter',
    'Рекрутер': 'Recruiter',
    'Рекрутер агентства': 'Agency Recruiter',
    'Рекрутер агентства:': 'Agency Recruiter:',
    'Работодатель': 'Employer',
    'Соискатель': 'Candidate',
    'Роль в системе': 'System Role',
    'Новый пароль': 'New Password',
    'Удаление': 'Delete',
    'Удалить': 'Delete',
    'Скрыть': 'Hide',
    'Редактировать': 'Edit',
    '📥 Заявки компаний': '📥 Company Requests',
    'Входящие заявки от компаний в общем пуле:': 'Incoming company requests in shared pool:',
    'Открыть общие заявки →': 'Open Shared Requests →',
    'Заявка (Черновик)': 'Request (Draft)',
    'На модерации (Заявка)': 'Pending Review (Request)',
    'Опубликована': 'Published',
    '📥 В общем пуле': '📥 Shared Pool',
    '✋ Взять': '✋ Claim',
    '✋ Взять себе': '✋ Claim Request',
    'Взять заявку себе в работу': 'Claim this request',
    '🚀 Опубликовать': '🚀 Publish',
    '🚀 Опубликовать вакансию': '🚀 Publish Vacancy',
    'Опубликовать для соискателей': 'Publish for candidates',
    'Маршрутизация заявки: Общий пул заявок агентства': 'Request Routing: Shared Agency Pool',
    'Заявка попадёт в общий список для всех рекрутеров агентства. Свободный рекрутер возьмёт её в работу, при необходимости дополнит требования и опубликует вакансию.': 'Your request goes to the shared list visible to all agency recruiters. A recruiter will claim it, refine requirements if needed, and publish the vacancy.',
    'Неверный формат даты/времени': 'Invalid date/time format',
    '⬇ Экспорт JSON': '⬇ Export JSON',
    '⬆ Импорт JSON': '⬆ Import JSON',
    '⬇ Экспорт отчёта (JSON)': '⬇ Export Report (JSON)',
    'Скачать вакансии в формате JSON': 'Download vacancies as JSON',
    'Загрузить вакансии из JSON': 'Import vacancies from JSON',
    'Выгрузить все вакансии в JSON': 'Export all vacancies to JSON',
    'Импортировать вакансии из JSON': 'Import vacancies from JSON',
    'Выгрузить отчёт KPI и воронки в JSON': 'Export KPI & pipeline report as JSON',
    'JSON_IMPORT.EXE — Импорт вакансий из JSON': 'JSON_IMPORT.EXE — Import Vacancies from JSON',
    'JSON_IMPORT.EXE — Импорт вакансий в реестр агентства': 'JSON_IMPORT.EXE — Import Vacancies to Agency Registry',
    '1. Выберите JSON-файл с вакансиями:': '1. Select JSON file with vacancies:',
    '2. Или вставьте JSON-текст напрямую:': '2. Or paste JSON text directly:',
    '📄 Пример JSON': '📄 Sample JSON',
    '⬇ Шаблон': '⬇ Template',
    '[ OK ] Импортировать': '[ OK ] Import',
    'Опубликовать': 'Publish',
    'Применить': 'Apply',
    'Сбросить': 'Reset',
    'Сбросить все': 'Reset All',
    'Сбросить все фильтры': 'Reset all filters',
    '✕ Сброс': '✕ Reset',
    'Фильтр [Enter]': 'Filter [Enter]',
    'Найти [Enter]': 'Search [Enter]',
    'Добавить [Enter]': 'Add [Enter]',
    'Создать [Enter]': 'Create [Enter]',
    'Загрузка…': 'Loading…',
    'Назад': 'Back',
    'Все →': 'All →',
    'Все отклики →': 'All Applications →',
    'Аналитика →': 'Analytics →',
    'Полный лог →': 'Full Log →',
    'Кандидаты →': 'Candidates →',
    'Кандидаты и детали →': 'Candidates & Details →',
    '← Все вакансии': '← All Vacancies',
    '← К навыкам': '← To Skills',
    '← Назад к базе резюме': '← Back to Resume DB',
    '← Назад к вакансиям компании': '← Back to Company Vacancies',
    '← Назад к воронке:': '← Back to Pipeline:',
    '← Назад к каталогу вакансий': '← Back to Vacancy Catalog',
    '← Назад к списку вакансий': '← Back to Vacancies List',
    '← Назад ко всем откликам': '← Back to All Applications',
    '← Отмена': '← Cancel',
    'Не указан': 'Not specified',
    'Не указана': 'Not specified',
    'Любой': 'Any',
    'Все специализации': 'All Specialties',
    'Все специальности / стеки': 'All Specialties / Stacks',
    'ВСЕГО ВАКАНСИЙ:': 'TOTAL VACANCIES:',
    'ВСЕГО ЗАЯВОК:': 'TOTAL APPLICATIONS:',
    'АККАУНТОВ В СИСТЕМЕ:': 'SYSTEM ACCOUNTS:',
    'АКТИВНЫХ АНКЕТ:': 'ACTIVE RESUMES:',
    'АКТИВНЫХ ПРОЕКТОВ:': 'ACTIVE PROJECTS:',
    'ЗАПИСЕЙ АУДИТА:': 'AUDIT RECORDS:',
    'ЗАПЛАНИРОВАНО ВСТРЕЧ:': 'SCHEDULED INTERVIEWS:',
    'ФАЙЛОВ В БАЗЕ:': 'FILES IN STORAGE:',
    'НАЙДЕНО:': 'FOUND:',
    'ПОЗИЦИЙ': 'POSITIONS',
    'ФИЛЬТР:': 'FILTER:',
    'ДИРЕКТОРИЯ:': 'DIRECTORY:',
    'СЕССИЯ: #REC-0': 'SESSION: #REC-0',

    // Candidate Pages
    'Здравствуйте,': 'Hello,',
    'Загружено резюме': 'Uploaded Resumes',
    'Активных откликов': 'Active Applications',
    'Интервью в расписании': 'Scheduled Interviews',
    'Ключевых навыков': 'Key Skills',
    '+ Загрузить резюме (PDF/DOCX)': '+ Upload Resume (PDF/DOCX)',
    '+ Загрузить первое резюме': '+ Upload First Resume',
    '+ Загрузить': '+ Upload',
    '+ Найти новые вакансии': '+ Find New Vacancies',
    'Перейти к откликам [F4]': 'Go to Applications [F4]',
    'Перейти в каталог вакансий': 'Go to Vacancy Catalog',
    'Перейти к вакансиям': 'Go to Vacancies',
    'Навыки настраиваются внутри Ваших резюме': 'Skills are configured inside your resumes',
    'В актуальной версии системы профессиональные компетенции и уровень владения стеком привязываются непосредственно к каждому загружаемому файлу резюме.': 'In the current version, professional skills and stack proficiency are attached directly to each uploaded resume file.',
    'При загрузке резюме (.PDF / .DOCX) вы выбираете ваши ключевые технологии. Алгоритм агентства автоматически рассчитывает': 'When uploading a resume (.PDF / .DOCX), you select your key technologies. The agency algorithm automatically calculates',
    'с требованиями открытых вакансий.': 'against open vacancy requirements.',
    'Навыки привязываются к вашим резюме для расчета Match Score.': 'Skills are attached to your resumes to calculate Match Score.',
    'Загрузите файл формата PDF или DOCX, чтобы откликаться на вакансии и попадать в базу специалистов.': 'Upload a PDF or DOCX file to apply for vacancies and appear in the specialist directory.',
    'Заголовок резюме': 'Resume Title',
    'Сделать резюме публичным для рекрутеров агентства': 'Make resume public for agency recruiters',
    'Рекрутеры смогут находить ваше резюме в общей базе и приглашать на релевантные вакансии.': 'Recruiters will be able to find your resume in the shared database and invite you to relevant jobs.',
    'Файл резюме * (PDF или DOCX, до 5 МБ):': 'Resume file * (PDF or DOCX, max 5 MB):',
    'Название / Желаемая позиция в резюме *': 'Title / Desired Position *',
    'Краткое резюме / Сопроводительный текст:': 'Short Summary / Cover Text:',
    'Расскажите о ключевых проектах, архитектурных решениях и достижениях...': 'Describe key projects, architecture decisions, and achievements...',
    'Отметьте технологии, которыми вы владеете. Они будут сопоставляться с вакансиями алгоритмом скоринга:': 'Select technologies you know. They will be matched against vacancies by the scoring algorithm:',
    'Загрузить резюме [OK]': 'Upload Resume [OK]',
    'Загрузить резюме': 'Upload Resume',
    'Загрузить резюме...': 'Upload Resume...',
    'Загрузить новое резюме': 'Upload New Resume',
    'Мастер загрузки резюме соискателя': 'Candidate Resume Upload Wizard',
    'Заполните метаданные, выберите навыки и прикрепите файл резюме (до 5 МБ)': 'Fill metadata, select skills, and attach resume file (up to 5 MB)',
    'Удалить резюме': 'Delete Resume',
    'Резюме не загружены. Загрузите PDF или DOCX файл.': 'No resumes uploaded. Upload a PDF or DOCX file.',
    'У вас пока нет загруженных резюме': 'You have no uploaded resumes yet',
    'У вас ещё нет загруженных резюме': 'You have no uploaded resumes yet',
    'У вас пока нет активных откликов': 'You have no active applications yet',
    'У вас ещё нет активных откликов': 'You have no active applications yet',
    'Выберите подходящую позицию в каталоге вакансий и отправьте резюме.': 'Choose a suitable position in the vacancy catalog and send your resume.',
    'Перейдите в каталог вакансий и выберите подходящую позицию.': 'Go to the vacancy catalog and select a suitable position.',
    'Каталог с Match Score': 'Catalog with Match Score',
    'Поисковый запрос (стек, роль, компания):': 'Search query (stack, role, company):',
    'Например: Go, PostgreSQL, DevOps...': 'e.g. Go, PostgreSQL, DevOps...',
    'Сортировка:': 'Sort by:',
    '🎯 По совпадению навыков (Match Score)': '🎯 By Skill Match (Match Score)',
    'Сначала новые': 'Newest First',
    'Сначала старые': 'Oldest First',
    '🎯 Режим сортировки: Match Score (наивысшее совпадение стека сверху)': '🎯 Sort mode: Match Score (highest stack match on top)',
    'Вакансий по заданным фильтрам не найдено': 'No vacancies found matching these filters',
    'Попробуйте изменить поисковый запрос или сбросить фильтрацию.': 'Try changing your search query or resetting the filters.',
    'ОПИСАНИЕ ПОЗИЦИИ И УСЛОВИЯ:': 'POSITION DESCRIPTION & CONDITIONS:',
    'ОПИСАНИЕ ПОЗИЦИИ И ЗАДАЧИ:': 'POSITION DESCRIPTION & TASKS:',
    'ОПИСАНИЕ ПОЗИЦИИ:': 'POSITION DESCRIPTION:',
    'ТЕХНОЛОГИЧЕСКИЙ СТЕК И ТРЕБОВАНИЯ:': 'TECH STACK & REQUIREMENTS:',
    'ТРЕБОВАНИЯ К НАВЫКАМ:': 'SKILL REQUIREMENTS:',
    'ТРЕБУЕМЫЕ НАВЫКИ ДЛЯ MATCH SCORE:': 'REQUIRED SKILLS FOR MATCH SCORE:',
    '[ОБЯЗАТЕЛЬНО]': '[REQUIRED]',
    '[БУДЕТ ПЛЮСОМ]': '[NICE TO HAVE]',
    'Вы уже откликнулись на данную вакансию': 'You have already applied for this vacancy',
    'Текущий статус и приглашения на интервью доступны в разделе «Мои отклики».': 'Current status and interview invitations are available in "My Applications".',
    'Подать отклик на позицию:': 'Apply for position:',
    'Выберите резюме, которое будет прикреплено к заявке и сопоставлено алгоритмом Match Score:': 'Choose a resume to attach and score via Match Score algorithm:',
    '-- Выберите ваше резюме из базы --': '-- Select your resume --',
    'Отправить отклик [OK]': 'Submit Application [OK]',
    'Отклик на:': 'Application for:',
    'Источник заявки:': 'Application Source:',
    'Инвайт рекрутера': 'Recruiter Invite',
    'Прямой отклик': 'Direct Application',
    'Текущий этап воронки': 'Current Pipeline Stage',
    'Отклик зарегистрирован и ожидает первого рассмотрения рекрутером.': 'Application registered and awaiting initial recruiter screening.',
    'Рекрутеры агентства в данный момент ведут активный скрининг кандидатов под эту позицию.': 'Agency recruiters are currently screening candidates for this position.',
    'Поздравляем с успешным трудоустройством! 🎉': 'Congratulations on your successful placement! 🎉',
    'Вы успешно прошли все этапы подбора и приняты на позицию. Вакансия закрыта в базе агентства.': 'You have passed all hiring stages and been hired. The vacancy is now closed in the agency database.',
    'По данному отклику получен отказ': 'This application was rejected',
    'Предстоящих интервью не запланировано.': 'No upcoming interviews scheduled.',
    'ИСТОРИЯ ПЕРЕХОДОВ В ВОРОНКЕ:': 'FUNNEL TRANSITION HISTORY:',
    'ИСТОРИЯ ПЕРЕХОДОВ В ВОРОНКЕ (AUDIT_TRAIL):': 'FUNNEL TRANSITION HISTORY (AUDIT_TRAIL):',
    'Нет истории переходов.': 'No transition history.',
    'АВАТАР ПРОФИЛЯ И ЦИФРОВОЙ ОБРАЗ:': 'PROFILE AVATAR & DIGITAL ICON:',
    'Выберите системный аватар или загрузите изображение': 'Select a system avatar or upload an image',
    'Загрузить свой файл изображения:': 'Upload custom image file:',
    'Поддерживаются PNG, JPG, SVG до 2 МБ': 'PNG, JPG, SVG up to 2 MB supported',
    'Сохранить профиль [OK]': 'Save Profile [OK]',
    'Стиль 1': 'Style 1',
    'Стиль 2': 'Style 2',
    'Стиль 3': 'Style 3',
    'Стиль 4': 'Style 4',
    'Стиль 5': 'Style 5',
    'Стиль 6': 'Style 6',

    // Employer Pages
    'Кабинет заказчика': 'Employer Console',
    'Отслеживание статуса подбора сотрудников IT-рекрутерами агентства BulBaHunt': 'Tracking IT candidate recruitment progress by BulBaHunt agency recruiters',
    '+ Подать заявку на подбор [F3]': '+ Submit Hiring Request [F3]',
    '+ Подать заявку на подбор': '+ Submit Hiring Request',
    'Открытые вакансии': 'Open Vacancies',
    'Активных кандидатов': 'Active Candidates',
    'Скрининг и интервью': 'Screening & Interviews',
    'Трудоустроено': 'Hired',
    'Мои открытые вакансии': 'My Open Vacancies',
    'У вас пока нет открытых заявок на подбор': 'You have no open hiring requests yet',
    'Подайте первую заявку, и рекрутеры агентства немедленно возьмут её в работу.': 'Submit your first request and agency recruiters will pick it up immediately.',
    'Кандидаты и воронка': 'Candidates & Pipeline',
    'Кандидатов на согласовании': 'Candidates in Review',
    'Назначен агентством': 'Assigned by agency',
    'Назначается агентством': 'To be assigned by agency',
    'У вас пока нет открытых вакансий': 'You have no open vacancies yet',
    'Список вакансий компании пуст': 'Company vacancy list is empty',
    'Кандидатов пока нет': 'No candidates yet',
    'Заявка на поиск и отбор специалистов': 'Specialist Recruitment Request',
    'Опишите требования, и рекрутеры агентства сформируют пул релевантных кандидатов': 'Describe requirements and agency recruiters will assemble a pool of relevant candidates',
    'Кого мы ищем (должность/позиция) *': 'Target role / position *',
    'например: Senior Frontend React разработчик': 'e.g. Senior Frontend React Developer',
    'Опишите задачи, проект и условия...': 'Describe tasks, project, and benefits...',
    'Описание вакансии и обязанностей:': 'Vacancy description and responsibilities:',
    'Отметьте ключевые навыки, необходимые для кандидата:': 'Select key skills required for the candidate:',
    'Назначить персонального рекрутера агентства:': 'Assign a dedicated agency recruiter:',
    '-- Общий список агентства (любой свободный ведущий рекрутер) --': '-- Shared agency pool (any available lead recruiter) --',
    'Вы можете адресовать заявку конкретному специалисту либо передать в общий пул агентства.': 'You can address the request to a specific specialist or send it to the shared agency pool.',
    'Как это работает:': 'How it works:',
    'ПОСТОПЛАТА': 'POST-PAYMENT',
    'По факту выхода кандидата': 'Upon candidate start date',
    'БЕСПЛАТНО': 'FREE',
    'Гарантия замены': 'Replacement guarantee',
    '90 ДНЕЙ': '90 DAYS',
    'АВТОМАТ': 'AUTO',
    'Всего заявок': 'Total Requests',
    'проекты': 'projects',
    '● Профиль компании': '● Company Profile',
    'На модерации': 'Pending Review',
    'Ожидают рекрутера': 'Awaiting Recruiter',
    'Кандидатов в работе': 'Active Candidates',
    'Опубликовано': 'Published',
    'Условия оплаты': 'Payment Terms',
    'Отправить заявку рекрутерам [OK]': 'Send Request to Recruiters [OK]',

    // Recruiter Pages
    'Управление воронками IT-вакансий, подбор и технический скрининг кандидатов': 'Manage IT vacancy pipelines, sourcing, and technical candidate screening',
    '+ Создать вакансию': '+ Create Vacancy',
    'Канбан [F2]': 'Kanban [F2]',
    'Канбан воронки [F2]': 'Pipeline Kanban [F2]',
    'Вакансий в работе': 'Active Vacancies',
    'Активные кандидаты': 'Active Candidates',
    'Открыть воронку (Канбан)': 'Open Pipeline (Kanban)',
    'Нет активных вакансий в воронке': 'No active vacancies in pipeline',
    'Вакансий в данном статусе не найдено': 'No vacancies found in this status',
    '+ Интервью': '+ Interview',
    'Этап воронки': 'Pipeline Stage',
    'Этап воронки отбора': 'Selection Funnel Stage',
    'Текущий этап': 'Current Stage',
    '→ Скрининг': '→ Screening',
    '→ Тех. этап': '→ Tech Stage',
    '→ Оффер': '→ Offer',
    '🎉 Нанять!': '🎉 Hire!',
    '↺ На скрининг': '↺ Back to Screening',
    '→ Перевести на Скрининг': '→ Move to Screening',
    '→ Пропустить на этап Интервью': '→ Skip to Interview',
    '→ Перевести на Тех. этап': '→ Move to Tech Stage',
    '→ Выставить Оффер': '→ Send Offer',
    '🎉 Подтвердить наём (Hired)': '🎉 Confirm Hire (Hired)',
    '✕ Отклонить кандидата': '✕ Reject Candidate',
    'Отклонить': 'Reject',
    '↺ Восстановить на этап скрининга': '↺ Restore to Screening',
    'Назначить скрининг кандидату из отказа': 'Move rejected candidate to screening',
    'Назначить интервью': 'Schedule Interview',
    'Назначить интервью [OK]': 'Schedule Interview [OK]',
    'О СОИСКАТЕЛЕ (SUMMARY):': 'CANDIDATE SUMMARY:',
    'ПОДТВЕРЖДЕННЫЕ НАВЫКИ И УРОВЕНЬ:': 'VERIFIED SKILLS & LEVEL:',
    'ПЕРЕВОД ПО ЭТАПАМ ВОРОНКИ НАЙМА:': 'HIRING PIPELINE TRANSITIONS:',
    'Вызвать хранимую процедуру advance_application_stage': 'Call stored procedure advance_application_stage',
    'Прикрепленное резюме соискателя': 'Attached Candidate Resume',
    'Резюме': 'Resume',
    'Назад': 'Back',
    'Онлайн (Google Meet / Zoom / Telegram)': 'Online (Google Meet / Zoom / Telegram)',
    'Очно в офисе работодателя': 'On-site at employer office',
    'Длительность (мин):': 'Duration (min):',
    'Ссылка на звонок или адрес офиса:': 'Call link or office address:',
    'https://meet.google.com/... или Москва, ул. Ленина, д. 1': 'https://meet.google.com/... or 123 Main St, Office 4',
    'DB триггер check_interview_conflict проверит пересечения.': 'DB trigger check_interview_conflict checks for schedule overlaps.',
    'Заметка / фидбек...': 'Note / feedback...',
    'Фидбек:': 'Feedback:',
    'Сохранить результат': 'Save Result',
    'Нет запланированных собеседований': 'No scheduled interviews',
    'Назначить интервью можно прямо из Канбан-воронки конкретной вакансии.': 'You can schedule an interview directly from any vacancy Kanban pipeline.',
    '📅 Календарь': '📅 Calendar',
    '📋 Список': '📋 List',
    'График на сегодня': "Today's Schedule",
    'Клик по дню — фильтр карточек': 'Click a day to filter cards',
    'Предыдущий месяц': 'Previous month',
    'Сегодня': 'Today',
    'Следующий месяц': 'Next month',
    'Пн': 'Mon', 'Вт': 'Tue', 'Ср': 'Wed', 'Чт': 'Thu', 'Пт': 'Fri', 'Сб': 'Sat', 'Вс': 'Sun',
    'Ключевые слова (стек, роль):': 'Keywords (stack, role):',
    'Например: Go, Python, Lead, Architect...': 'e.g. Go, Python, Lead, Architect...',
    'Опыт (убыв.)': 'Experience (desc)',
    'Опыт (возр.)': 'Experience (asc)',
    'По алфавиту (А–Я)': 'Alphabetical (A–Z)',
    'Параметры поиска соискателей в базе агентства:': 'Search criteria in agency resume database:',
    'Параметры фильтрации и поиска по базе:': 'Database filter & search parameters:',
    'Резюме по заданным критериям не найдены': 'No resumes found matching criteria',
    'Попробуйте изменить поисковый запрос или фильтр опыта.': 'Try changing your search query or experience filter.',
    'Telegram связь:': 'Telegram contact:',
    'Пригласить соискателя на вакансию:': 'Invite candidate to vacancy:',
    '-- Выберите вакансию для приглашения --': '-- Select vacancy for invitation --',
    'Отправить инвайт [F2]': 'Send Invite [F2]',
    'Нет открытых вакансий для инвайта.': 'No open vacancies available for invite.',
    'При инвайте кандидат сразу попадает в воронку отбора на выбранную вакансию:': 'Upon invitation, the candidate enters the hiring funnel for the selected vacancy:',
    'Подобрать резюме': 'Find Resumes',
    'Создание новой вакансии': 'Create New Vacancy',
    'Компания-работодатель *': 'Employer Company *',
    '-- Выберите компанию --': '-- Select company --',
    '-- Выберите специализацию --': '-- Select specialty --',
    'Название позиции *': 'Position Title *',
    'например: Senior Go Backend Developer': 'e.g. Senior Go Backend Developer',
    'например: Senior Go Developer': 'e.g. Senior Go Developer',
    'Описание задач, требований и условий:': 'Tasks, requirements & conditions:',
    'Опишите стек технологий, опыт, задачи и условия...': 'Describe tech stack, experience, tasks & conditions...',
    'Сохранить вакансию [OK]': 'Save Vacancy [OK]',

    // Admin Pages
    'Вакансий в агентстве': 'Agency Vacancies',
    'в агентстве': 'in agency',
    'Кандидатов на этапе': 'Candidates in stage',
    'Успешно закрыто': 'Successfully Closed',
    'Трудоустройств': 'Placements',
    'Трудоустройств в месяце': 'Monthly Placements',
    'Трудоустройств за месяц': 'Placements per Month',
    'Среднее время закрытия': 'Avg Time to Fill',
    'Ср. время закрытия': 'Avg Close Time',
    'дн.': 'days',
    'чел': 'ppl',
    'шт': 'pcs',
    'Обновить метрики': 'Refresh Metrics',
    'РАСПРЕДЕЛЕНИЕ ВОРОНКИ ПО ОТКРЫТЫМ ВАКАНСИЯМ (VIEW: vw_vacancy_pipeline)': 'FUNNEL DISTRIBUTION BY OPEN VACANCY (VIEW: vw_vacancy_pipeline)',
    'Воронка и действия': 'Funnel & Actions',
    'Управление доступом': 'Access Control',
    'Управление (Хранимая процедура)': 'Action (Stored Procedure)',
    'Закрыть (PROCEDURE)': 'Close (PROCEDURE)',
    'Сменить этап [PROC]': 'Advance Stage [PROC]',
    'Видимость': 'Visibility',
    'В базе нет загруженных резюме': 'No resumes in database',
    'Нет зарегистрированных заявок': 'No registered applications',
    'Нет данных по KPI рекрутеров': 'No recruiter KPI data available',
    'Записей пока нет': 'No records yet',
    'Нет записей': 'No records',
    'Нет кандидатов': 'No candidates',
    'ДОБАВИТЬ НАВЫК В СПРАВОЧНИК': 'ADD SKILL TO DICTIONARY',
    'Название навыка': 'Skill Name',
    'Название навыка (например: Docker, Go, Kubernetes, Redis)': 'Skill name (e.g. Docker, Go, Kubernetes, Redis)',
    'В справочнике нет навыков': 'No skills in dictionary',
    'СОЗДАТЬ КАТЕГОРИЮ СПЕЦИАЛИЗАЦИИ': 'CREATE SPECIALTY CATEGORY',
    'например: Backend Go, DevOps / SRE, Data Engineer, QA Automation': 'e.g. Backend Go, DevOps / SRE, Data Engineer, QA Automation',

    // Confirmation prompts & server error messages
    'Удалить навык? Он также удалится у кандидатов и вакансий.': 'Delete skill? It will also be removed from candidates and vacancies.',
    'Принудительно закрыть вакансию через процедуру close_vacancy? Все непринятые кандидаты будут отклонены.': 'Force close vacancy via close_vacancy procedure? All non-hired candidates will be rejected.',
    'Удалить резюме?': 'Delete resume?',
    'Нанять кандидата? Вакансия будет закрыта, остальные кандидаты отклонены.': 'Hire candidate? The vacancy will be closed and other candidates rejected.',
    'Нанять кандидата? Вакансия будет закрыта триггером, остальные кандидаты отклонены.': 'Hire candidate? The vacancy will be closed by DB trigger and other candidates rejected.',
    'Отклонить кандидата?': 'Reject candidate?',
    'доступ запрещён': 'Access denied',
    'неверный email или пароль': 'Invalid email or password',
    'объект не найден': 'Object not found',
    'пароль должен быть минимум 6 символов': 'Password must be at least 6 characters',
    'заполните все обязательные поля': 'Please fill in all required fields',
    'пользователь с таким email уже существует': 'A user with this email already exists',
    'учётная запись деактивирована': 'Account is deactivated',
    'резюме скрыто автором': 'Resume is hidden by the author',
    'время собеседования не может быть в прошлом': 'Interview time cannot be in the past',
    'вы уже подали заявку на эту вакансию': 'You have already applied for this vacancy',
    'не указан этап воронки': 'Pipeline stage is not specified',
    'допустимы только форматы PDF и DOCX': 'Only PDF and DOCX formats are allowed',
    'недопустимый путь к файлу': 'Invalid file path'
  };

  // Regex rules for dynamic strings containing numbers, titles, IDs, etc.
  var PATTERNS = [
    [/^APPLICATIONS_REGISTRY\.DAT — Мои отклики \((\d+)\)$/, 'APPLICATIONS_REGISTRY.DAT — My Applications ($1)'],
    [/^APPLICATIONS_REGISTRY\.DAT — Мои отклики \($/, 'APPLICATIONS_REGISTRY.DAT — My Applications ('],
    [/^APPLICATION_VIEWER\.EXE — \[Отклик #(\d+)\]$/, 'APPLICATION_VIEWER.EXE — [Application #$1]'],
    [/^APPLICATION_VIEWER\.EXE — \[Отклик #$/, 'APPLICATION_VIEWER.EXE — [Application #'],
    [/^COMPANY_VACANCIES_TABLE — Проекты подбора компании \((.+)\)$/, 'COMPANY_VACANCIES_TABLE — Hiring Projects ($1)'],
    [/^COMPANY_VACANCIES_TABLE — Проекты подбора компании \($/, 'COMPANY_VACANCIES_TABLE — Hiring Projects ('],
    [/^CANDIDATE_DESKTOP\.EXE — \[Рабочий стол соискателя: (.+)\]$/, 'CANDIDATE_DESKTOP.EXE — [Candidate Desktop: $1]'],
    [/^CANDIDATE_DESKTOP\.EXE — \[Рабочий стол соискателя:$/, 'CANDIDATE_DESKTOP.EXE — [Candidate Desktop:'],
    [/^CANDIDATE_REVIEW\.EXE — \[Карточка кандидата: (.+)\]$/, 'CANDIDATE_REVIEW.EXE — [Candidate Card: $1]'],
    [/^CANDIDATE_REVIEW\.EXE — \[Карточка кандидата:$/, 'CANDIDATE_REVIEW.EXE — [Candidate Card:'],
    [/^RECRUITER_DESKTOP\.EXE — \[РАБОЧИЙ СТОЛ РЕКРУТЕРА: (.+)\]$/, 'RECRUITER_DESKTOP.EXE — [RECRUITER DESKTOP: $1]'],
    [/^RECRUITER_DESKTOP\.EXE — \[РАБОЧИЙ СТОЛ РЕКРУТЕРА:$/, 'RECRUITER_DESKTOP.EXE — [RECRUITER DESKTOP:'],
    [/^HIRING_FUNNEL_KANBAN\.EXE — Воронка найма: (.+)$/, 'HIRING_FUNNEL_KANBAN.EXE — Hiring Funnel: $1'],
    [/^HIRING_FUNNEL_KANBAN\.EXE — Воронка найма:$/, 'HIRING_FUNNEL_KANBAN.EXE — Hiring Funnel:'],
    [/^Отклик: (.+) — BulBaHunt 95$/, 'Application: $1 — BulBaHunt 95'],
    [/^Кандидат: (.+) — BulBaHunt 95$/, 'Candidate: $1 — BulBaHunt 95'],
    [/^Воронка: (.+) — BulBaHunt 95$/, 'Pipeline: $1 — BulBaHunt 95'],
    [/^(.+) — Кандидаты — BulBaHunt 95$/, '$1 — Candidates — BulBaHunt 95'],
    [/^Редактирование вакансии #(\d+)$/, 'Edit Vacancy #$1'],
    [/^Редактирование вакансии #$/, 'Edit Vacancy #'],
    [/^КАНДИДАТЫ В ПРОЦЕССЕ ПОДБОРА \((\d+)\)$/, 'CANDIDATES IN PROGRESS ($1)'],
    [/^КАНДИДАТЫ В ПРОЦЕССЕ ПОДБОРА \($/, 'CANDIDATES IN PROGRESS ('],
    [/^Канбан-воронка кандидатов \((\d+)\)$/, 'Candidate Kanban Funnel ($1)'],
    [/^Канбан-воронка кандидатов \($/, 'Candidate Kanban Funnel ('],
    [/^РЕЕСТР НАВЫКОВ \(ВСЕГО: (\d+)\)$/, 'SKILLS REGISTRY (TOTAL: $1)'],
    [/^РЕЕСТР НАВЫКОВ \(ВСЕГО:$/, 'SKILLS REGISTRY (TOTAL:'],
    [/^РЕЕСТР СПЕЦИАЛИЗАЦИЙ \(ВСЕГО: (\d+)\)$/, 'SPECIALTIES REGISTRY (TOTAL: $1)'],
    [/^РЕЕСТР СПЕЦИАЛИЗАЦИЙ \(ВСЕГО:$/, 'SPECIALTIES REGISTRY (TOTAL:'],
    [/^Все \((\d+)\)$/, 'All ($1)'],
    [/^Все \($/, 'All ('],
    [/^Скачать \.([a-zA-Z0-9]+)$/, 'Download .$1'],
    [/^Скачать файл \(\.([a-zA-Z0-9]+)\)$/, 'Download file (.$1)'],
    [/^\((\d+) мин\)$/, '($1 min)'],
    [/^(\d+) мин\)$/, '$1 min)'],
    [/^(\d+) лет$/, '$1 yrs'],
    [/^(\d+) дн\.$/, '$1 d.'],
    [/^ЗАПЛАНИРОВАНО ВСТРЕЧ: (\d+)$/, 'SCHEDULED INTERVIEWS: $1'],
    [/^СЕССИЯ: #REC-(\d+)$/, 'SESSION: #REC-$1'],
    [/^\[Компания: (.+)\]$/, '[Company: $1]'],
    [/^\[Компания:$/, '[Company:'],
    [/^· КАНДИДАТОВ В ВОРОНКЕ:$/, '· CANDIDATES IN PIPELINE:'],
    [/^· Вилка:$/, '· Salary:'],
    [/^\| Процедура:$/, '| Procedure:'],
    [/^График на сегодня — (.+)$/, "Today's Schedule — $1"],
    [/^ФИЛЬТР: (.+)$/, 'FILTER: $1'],
    [/^📥 Заявки компаний \((\d+)\)$/, '📥 Company Requests ($1)'],
    [/^📥 Заявки компаний \($/, '📥 Company Requests ('],
    [/^Идёт подбор · Закрыто: (\d+)$/, 'Hiring Active · Closed: $1'],
    [/^Нанято сотрудников: (\d+)$/, 'Employees Hired: $1'],
    [/^Успешно импортировано вакансий из JSON: (\d+)$/, 'Successfully imported vacancies from JSON: $1'],
    [/^STATUS: LOADED_АДМИНИСТРАТОР$/, 'STATUS: LOADED_ADMIN'],
    [/^STATUS: LOADED_РЕКРУТЕР$/, 'STATUS: LOADED_RECRUITER'],
    [/^STATUS: LOADED_ТЕХКОРП$/, 'STATUS: LOADED_TECHCORP'],
    [/^STATUS: LOADED_СОИСКАТЕЛЬ$/, 'STATUS: LOADED_CANDIDATE'],
    [/^файл превышает максимальный размер (\d+) МБ$/, 'File exceeds maximum size of $1 MB'],
    [/^недопустимый тип содержимого файла \((.+)\)$/, 'Invalid file content type ($1)']
  ];

  function translateString(raw) {
    if (!raw || typeof raw !== 'string') return raw;
    if (currentLang !== 'en') return raw;

    var lead = raw.match(/^\s*/)[0];
    var trail = raw.match(/\s*$/)[0];
    var core = raw.trim().replace(/\s+/g, ' ');
    if (!core) return raw;

    if (Object.prototype.hasOwnProperty.call(DICT, core)) {
      return lead + DICT[core] + trail;
    }

    for (var i = 0; i < PATTERNS.length; i++) {
      var re = PATTERNS[i][0];
      if (re.test(core)) {
        return lead + core.replace(re, PATTERNS[i][1]) + trail;
      }
    }

    // Handle multi-sentence strings separated by · or spaces in small badges
    return raw;
  }

  function processTextNode(node) {
    if (!node || !node.parentElement) return;
    var tag = node.parentElement.tagName;
    if (tag === 'SCRIPT' || tag === 'STYLE' || tag === 'TEXTAREA') return;
    if (node.parentElement.closest && node.parentElement.closest('[data-i18n], .win95-lang-toggle, .win95-lang-menu-label, #bulba-speech-text')) return;

    if (!origTextMap.has(node)) {
      origTextMap.set(node, node.nodeValue);
    }
    var orig = origTextMap.get(node);
    var next = currentLang === 'en' ? translateString(orig) : orig;
    if (node.nodeValue !== next) {
      node.nodeValue = next;
    }
  }

  function processElement(el) {
    if (!el || el.nodeType !== 1) return;

    // 1. Explicit HTML-accelerated elements ([data-i18n="Файл"])
    if (el.hasAttribute('data-i18n')) {
      var key = el.getAttribute('data-i18n');
      if (!origHtmlMap.has(el)) {
        origHtmlMap.set(el, el.innerHTML);
      }
      var nextHtml = (currentLang === 'en' && HTML_DICT[key]) ? HTML_DICT[key] : origHtmlMap.get(el);
      if (el.innerHTML !== nextHtml) {
        el.innerHTML = nextHtml;
      }
    }

    // 2. Attributes (title, placeholder, alt, aria-label, button/submit value)
    var attrs = ['title', 'placeholder', 'alt', 'aria-label'];
    if (el.tagName === 'INPUT' && (el.type === 'submit' || el.type === 'button')) {
      attrs.push('value');
    }

    var saved = origAttrMap.get(el);
    if (!saved) {
      saved = {};
      origAttrMap.set(el, saved);
    }

    for (var i = 0; i < attrs.length; i++) {
      var attr = attrs[i];
      if (!el.hasAttribute(attr)) continue;
      if (!(attr in saved)) {
        saved[attr] = el.getAttribute(attr);
      }
      var origVal = saved[attr];
      var nextVal = currentLang === 'en' ? translateString(origVal) : origVal;
      if (el.getAttribute(attr) !== nextVal) {
        el.setAttribute(attr, nextVal);
      }
    }
  }

  var isApplying = false;
  var obs = null;
  var obsTimer = null;

  function startObserving() {
    if (obs && document.body) {
      obs.observe(document.body, { childList: true, subtree: true });
    }
  }

  function applySubtree(root) {
    if (!root || isApplying) return;
    isApplying = true;
    if (obs) {
      obs.disconnect();
    }
    try {
      document.documentElement.lang = currentLang;

      if (origDocTitle === null) {
        origDocTitle = document.title;
      }
      var nextTitle = currentLang === 'en' ? translateString(origDocTitle) : origDocTitle;
      if (document.title !== nextTitle) {
        document.title = nextTitle;
      }

      if (root.nodeType === 1) {
        processElement(root);
        var els = root.querySelectorAll('*');
        for (var i = 0; i < els.length; i++) {
          processElement(els[i]);
        }
      }

      var walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT, null, false);
      var textNode;
      while ((textNode = walker.nextNode())) {
        processTextNode(textNode);
      }

      updateToggleButtons();
    } finally {
      if (obs) {
        obs.takeRecords();
        startObserving();
      }
      isApplying = false;
    }
  }

  function updateToggleButtons() {
    var nextBtn = currentLang === 'en' ? '🌐 EN' : '🌐 RU';
    var btns = document.querySelectorAll('.win95-lang-toggle');
    for (var i = 0; i < btns.length; i++) {
      if (btns[i].textContent.trim() !== nextBtn) {
        btns[i].textContent = nextBtn;
      }
    }
    var nextLbl = currentLang === 'en' ? 'Language: English (EN)' : 'Язык: Русский (RU)';
    var menuLbls = document.querySelectorAll('.win95-lang-menu-label');
    for (var j = 0; j < menuLbls.length; j++) {
      if (menuLbls[j].textContent.trim() !== nextLbl) {
        menuLbls[j].textContent = nextLbl;
      }
    }
  }

  // Wrap native confirm() so delete/action dialogs also appear in active language
  var nativeConfirm = window.confirm;
  window.confirm = function (msg) {
    return nativeConfirm.call(window, translateString(msg));
  };

  window.Win95I18n = {
    getLang: function () {
      return currentLang;
    },
    t: translateString,
    apply: function (root) {
      applySubtree(root || document.body);
    },
    setLang: function (lang) {
      currentLang = lang === 'en' ? 'en' : 'ru';
      localStorage.setItem(STORAGE_KEY, currentLang);
      if (document.body) {
        applySubtree(document.body);
      }
      window.dispatchEvent(new CustomEvent('win95:langchange', { detail: { lang: currentLang } }));
    },
    toggle: function () {
      this.setLang(currentLang === 'en' ? 'ru' : 'en');
      try {
        if (typeof Win95Audio !== 'undefined' && typeof Win95Audio.playClick === 'function') {
          Win95Audio.playClick();
        } else if (typeof playRetroSound === 'function') {
          playRetroSound('click');
        }
      } catch (e) {}
    }
  };

  function initObserver() {
    if (!document.body || typeof MutationObserver === 'undefined') return;
    obs = new MutationObserver(function (mutations) {
      if (isApplying || currentLang !== 'en') return;
      var hasNewElements = false;
      for (var i = 0; i < mutations.length; i++) {
        var m = mutations[i];
        if (m.target && m.target.closest && m.target.closest('#bulba-speech-text, .win95-lang-toggle, .win95-lang-menu-label')) continue;
        if (m.addedNodes && m.addedNodes.length > 0) {
          for (var k = 0; k < m.addedNodes.length; k++) {
            if (m.addedNodes[k].nodeType === 1) {
              hasNewElements = true;
              break;
            }
          }
        }
        if (hasNewElements) break;
      }
      if (hasNewElements) {
        if (obsTimer) clearTimeout(obsTimer);
        obsTimer = setTimeout(function () {
          obsTimer = null;
          if (!isApplying && currentLang === 'en' && document.body) {
            applySubtree(document.body);
          }
        }, 60);
      }
    });
    startObserving();
  }

  document.addEventListener('DOMContentLoaded', function () {
    applySubtree(document.body);
    initObserver();
  });

  document.addEventListener('htmx:afterSwap', function (evt) {
    if (evt && evt.detail && evt.detail.target) {
      applySubtree(evt.detail.target);
    } else if (document.body) {
      applySubtree(document.body);
    }
  });
})();
