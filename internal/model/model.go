package model

import "time"

// ─── Роли ────────────────────────────────────────────────

const (
	RoleAdmin     = "admin"
	RoleRecruiter = "recruiter"
	RoleEmployer  = "employer"
	RoleCandidate = "candidate"
)

// ─── Статусы воронки ─────────────────────────────────────

const (
	StageNew          = "new"
	StageScreening    = "screening"
	StageInterview    = "interview"
	StageTechInterview = "tech_interview"
	StageOffer        = "offer"
	StageHired        = "hired"
	StageRejected     = "rejected"
)

var StageOrder = []string{
	StageNew, StageScreening, StageInterview,
	StageTechInterview, StageOffer, StageHired,
}

var StageLabels = map[string]string{
	StageNew:           "Новый",
	StageScreening:     "Скрининг",
	StageInterview:     "Собеседование",
	StageTechInterview: "Тех. интервью",
	StageOffer:         "Оффер",
	StageHired:         "Принят ✅",
	StageRejected:      "Отказ ❌",
}

// ─── Пользователь ────────────────────────────────────────

type User struct {
	ID           int       `db:"id"`
	Email        string    `db:"email"`
	PasswordHash string    `db:"password_hash"`
	RoleID       int       `db:"role_id"`
	RoleName     string    `db:"role_name"` // из JOIN roles
	IsActive     bool      `db:"is_active"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}

// ─── Соискатель ───────────────────────────────────────────

type Candidate struct {
	ID            int       `db:"id"`
	UserID        int       `db:"user_id"`
	FirstName     string    `db:"first_name"`
	LastName      string    `db:"last_name"`
	Phone         string    `db:"phone"`
	Telegram      string    `db:"telegram"`
	AvatarURL     string    `db:"avatar_url"`
	Location      string    `db:"location"`
	DesiredSalary *int      `db:"desired_salary"`
	Status        string    `db:"status"`
	CreatedAt     time.Time `db:"created_at"`
	UpdatedAt     time.Time `db:"updated_at"`
	// Дополнительные поля из JOIN (не всегда заполнены)
	Email  string  `db:"email"`
	Skills []Skill `db:"-"`
}

func (c Candidate) FullName() string {
	return c.FirstName + " " + c.LastName
}

// ─── Навык ────────────────────────────────────────────────

type Skill struct {
	ID       int    `db:"id"`
	Name     string `db:"name"`
	Category string `db:"category"`
	Level    string `db:"level"` // при join с candidate_skills
}

// ─── Специальность ────────────────────────────────────────

type Specialty struct {
	ID   int    `db:"id"`
	Name string `db:"name"`
}

// ─── Резюме ───────────────────────────────────────────────

type Resume struct {
	ID              int        `db:"id"`
	CandidateID     int        `db:"candidate_id"`
	SpecialtyID     *int       `db:"specialty_id"`
	SpecialtyName   string     `db:"specialty_name"` // из JOIN
	Title           string     `db:"title"`
	FilePath        string     `db:"file_path"`
	FileName        string     `db:"file_name"`
	FileFormat      string     `db:"file_format"`
	FileSizeBytes   *int       `db:"file_size_bytes"`
	IsPublic        bool       `db:"is_public"`
	ExperienceYears int        `db:"experience_years"`
	Summary         string     `db:"summary"`
	CreatedAt       time.Time  `db:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at"`
	// Из JOIN
	CandidateName string  `db:"candidate_name"`
	Skills        []Skill `db:"-"`
}

// ─── Работодатель ─────────────────────────────────────────

type Employer struct {
	ID            int       `db:"id"`
	UserID        int       `db:"user_id"`
	CompanyName   string    `db:"company_name"`
	INN           string    `db:"inn"`
	Website       string    `db:"website"`
	Description   string    `db:"description"`
	ContactPerson string    `db:"contact_person"`
	ContactPhone  string    `db:"contact_phone"`
	CreatedAt     time.Time `db:"created_at"`
	UpdatedAt     time.Time `db:"updated_at"`
	Email         string    `db:"email"` // из JOIN users
}

// ─── Рекрутер ─────────────────────────────────────────────

type Recruiter struct {
	ID        int       `db:"id"`
	UserID    int       `db:"user_id"`
	FullName  string    `db:"full_name"`
	Phone     string    `db:"phone"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
	Email     string    `db:"email"` // из JOIN users
}

// ─── Вакансия ─────────────────────────────────────────────

type Vacancy struct {
	ID           int        `db:"id"`
	EmployerID   int        `db:"employer_id"`
	RecruiterID  *int       `db:"recruiter_id"`
	SpecialtyID  *int       `db:"specialty_id"`
	Title        string     `db:"title"`
	Description  string     `db:"description"`
	SalaryMin    *int       `db:"salary_min"`
	SalaryMax    *int       `db:"salary_max"`
	Location     string     `db:"location"`
	WorkFormat   string     `db:"work_format"`
	Status       string     `db:"status"`
	CreatedAt    time.Time  `db:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at"`
	ClosedAt     *time.Time `db:"closed_at"`
	// Из JOIN
	CompanyName    string  `db:"company_name"`
	RecruiterName  string  `db:"recruiter_name"`
	SpecialtyName  string  `db:"specialty_name"`
	Skills         []Skill `db:"-"`
	MatchScore     float64 `db:"match_score"` // при выборке для кандидата
}

// ─── Заявка (Application) ────────────────────────────────

type Application struct {
	ID              int        `db:"id"`
	VacancyID       int        `db:"vacancy_id"`
	CandidateID     int        `db:"candidate_id"`
	ResumeID        *int       `db:"resume_id"`
	Source          string     `db:"source"`
	Stage           string     `db:"stage"`
	RejectionReason string     `db:"rejection_reason"`
	RecruiterNote   string     `db:"recruiter_note"`
	CreatedAt       time.Time  `db:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at"`
	// Из JOIN
	VacancyTitle    string     `db:"vacancy_title"`
	CandidateName   string     `db:"candidate_name"`
	CompanyName     string     `db:"company_name"`
	RecruiterName   string     `db:"recruiter_name"`
	SalaryMin       *int       `db:"salary_min"`
	SalaryMax       *int       `db:"salary_max"`
	WorkFormat      string     `db:"work_format"`
	NextInterviewAt *time.Time `db:"next_interview_at"`
	StageLabel      string     `db:"-"`
}

func (a *Application) FillStageLabel() {
	a.StageLabel = StageLabels[a.Stage]
}

// ─── История этапов ───────────────────────────────────────

type ApplicationHistory struct {
	ID            int       `db:"id"`
	ApplicationID int       `db:"application_id"`
	OldStage      string    `db:"old_stage"`
	NewStage      string    `db:"new_stage"`
	ChangedBy     *int      `db:"changed_by"`
	ChangedByName string    `db:"changed_by_name"` // из JOIN
	ChangedAt     time.Time `db:"changed_at"`
	Comment       string    `db:"comment"`
}

// ─── Собеседование ────────────────────────────────────────

type Interview struct {
	ID            int       `db:"id"`
	ApplicationID int       `db:"application_id"`
	ScheduledAt   time.Time `db:"scheduled_at"`
	DurationMin   int       `db:"duration_min"`
	Format        string    `db:"format"`
	LinkOrAddr    string    `db:"link_or_addr"`
	Feedback      string    `db:"feedback"`
	Result        string    `db:"result"`
	CreatedBy     *int      `db:"created_by"`
	CreatedAt     time.Time `db:"created_at"`
	// Из JOIN
	CandidateName string `db:"candidate_name"`
	VacancyTitle  string `db:"vacancy_title"`
	CompanyName   string `db:"company_name"`
}

// ─── Аудит-лог ───────────────────────────────────────────

type AuditLog struct {
	ID          int64     `db:"id"`
	EntityType  string    `db:"entity_type"`
	EntityID    *int      `db:"entity_id"`
	Action      string    `db:"action"`
	PerformedBy *int      `db:"performed_by"`
	PerformedAt time.Time `db:"performed_at"`
	Details     string    `db:"details"` // JSONB → строка
	UserEmail   string    `db:"user_email"` // из JOIN
}

// ─── Статистика (для дашборда) ────────────────────────────

type DashboardStats struct {
	OpenVacancies   int `db:"open_vacancies"`
	ActiveCandidates int `db:"active_candidates"`
	HiresThisMonth  int `db:"hires_this_month"`
	PublicResumes   int `db:"public_resumes"`
}

// ─── KPI рекрутера ────────────────────────────────────────

type RecruiterKPI struct {
	RecruiterID     int     `db:"recruiter_id"`
	RecruiterName   string  `db:"recruiter_name"`
	TotalVacancies  int     `db:"total_vacancies"`
	ClosedVacancies int     `db:"closed_vacancies"`
	AvgDaysToClose  float64 `db:"avg_days_to_close"`
	TotalHires      int     `db:"total_hires"`
}

// ─── Сессия ───────────────────────────────────────────────

type Session struct {
	Token     string    `db:"token"`
	UserID    int       `db:"user_id"`
	CreatedAt time.Time `db:"created_at"`
	ExpiresAt time.Time `db:"expires_at"`
}

// ─── Данные сессии (хранятся в cookie, не в БД) ──────────

type SessionData struct {
	UserID    int
	Email     string
	Role      string
	ProfileID int // ID в таблице candidates/recruiters/employers
}
