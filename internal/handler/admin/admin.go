package admin

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"recruitment-agency/internal/middleware"
	"recruitment-agency/internal/model"
	"recruitment-agency/internal/repository"
	"recruitment-agency/internal/service"
	"recruitment-agency/internal/view"
)

type Handler struct {
	admin        *service.AdminService
	vacancies    *service.VacancyService
	applications *service.ApplicationService
	resumes      *service.ResumeService
	db           *pgxpool.Pool
	renderer     *view.Renderer
}

func New(
	admin *service.AdminService,
	vacancies *service.VacancyService,
	applications *service.ApplicationService,
	resumes *service.ResumeService,
	db *pgxpool.Pool,
) *Handler {
	funcMap := template.FuncMap{
		"salary":     formatSalary,
		"date":       func(t time.Time) string { return t.In(time.Local).Format("02.01.2006") },
		"datetime":   func(t time.Time) string { return t.In(time.Local).Format("02.01.2006 15:04") },
		"stageLabel": func(s string) string { return model.StageLabels[s] },
	}

	renderer, err := view.NewRenderer("templates/admin", funcMap)
	if err != nil {
		log.Fatalf("admin templates: %v", err)
	}

	return &Handler{
		admin:        admin,
		vacancies:    vacancies,
		applications: applications,
		resumes:      resumes,
		db:           db,
		renderer:     renderer,
	}
}

// ─── Dashboard ────────────────────────────────────────────

func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	stats, _ := h.admin.GetDashboardStats(r.Context())
	kpis, _ := h.admin.GetRecruiterKPIs(r.Context())
	logs, _ := h.admin.GetAuditLog(r.Context(), 10)

	h.render(w, "dashboard.html", map[string]any{
		"Session":    sess,
		"Stats":      stats,
		"KPIs":       kpis,
		"RecentLogs": logs,
	})
}

// ─── Пользователи ─────────────────────────────────────────

func (h *Handler) UsersPage(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	users, _ := h.admin.ListUsers(r.Context())
	h.render(w, "users.html", map[string]any{"Session": sess, "Users": users})
}

func (h *Handler) ToggleUserActive(w http.ResponseWriter, r *http.Request) {
	userID, _ := strconv.Atoi(r.PathValue("id"))
	_ = h.admin.ToggleUserActive(r.Context(), userID)
	http.Redirect(w, r, "/admin/users", http.StatusSeeOther)
}

func (h *Handler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	userID, _ := strconv.Atoi(r.PathValue("id"))
	newPassword := r.FormValue("new_password")

	if err := h.admin.ResetPassword(r.Context(), userID, newPassword); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, "/admin/users", http.StatusSeeOther)
}

// ─── Вакансии ─────────────────────────────────────────────

func (h *Handler) VacanciesPage(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	status := r.URL.Query().Get("status")
	vacancies, _ := h.vacancies.List(r.Context(), repository.VacancyFilter{Status: status})
	h.render(w, "vacancies.html", map[string]any{
		"Session":   sess,
		"Vacancies": vacancies,
		"Filter":    status,
		"Success":   r.URL.Query().Get("success"),
		"Error":     r.URL.Query().Get("error"),
	})
}

func (h *Handler) ExportVacanciesJSON(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	data, err := h.vacancies.ExportJSON(r.Context(), repository.VacancyFilter{Status: status}, "BulBaHunt 95 (Admin Registry)")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="all_vacancies_export.json"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (h *Handler) ImportVacanciesJSON(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
	_ = r.ParseMultipartForm(2 << 20)

	var rawData []byte
	if file, _, err := r.FormFile("json_file"); err == nil && file != nil {
		defer file.Close()
		rawData, _ = io.ReadAll(file)
	}
	if len(strings.TrimSpace(string(rawData))) == 0 {
		rawData = []byte(r.FormValue("json_text"))
	}

	count, err := h.vacancies.ImportJSON(r.Context(), rawData, nil, sess.UserID)
	if err != nil {
		http.Redirect(w, r, "/admin/vacancies?error="+url.QueryEscape(err.Error()), http.StatusSeeOther)
		return
	}

	msg := fmt.Sprintf("Успешно импортировано вакансий из JSON: %d", count)
	http.Redirect(w, r, "/admin/vacancies?success="+url.QueryEscape(msg), http.StatusSeeOther)
}

func (h *Handler) CloseVacancy(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	vacID, _ := strconv.Atoi(r.PathValue("id"))
	_ = h.vacancies.CloseVacancy(r.Context(), vacID, sess.UserID)
	http.Redirect(w, r, "/admin/vacancies", http.StatusSeeOther)
}

// ─── Резюме ───────────────────────────────────────────────

func (h *Handler) ResumesPage(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	specID, _ := strconv.Atoi(r.URL.Query().Get("specialty_id"))
	resumeList, _ := h.resumes.ListPublic(r.Context(), repository.ResumeFilter{SpecialtyID: specID})
	specs, _ := h.admin.ListSpecialties(r.Context())

	h.render(w, "resumes.html", map[string]any{
		"Session":     sess,
		"Resumes":     resumeList,
		"Specialties": specs,
	})
}

func (h *Handler) ToggleResumePublic(w http.ResponseWriter, r *http.Request) {
	resumeID, _ := strconv.Atoi(r.PathValue("id"))
	_ = h.admin.ToggleResumePublic(r.Context(), resumeID)
	http.Redirect(w, r, "/admin/resumes", http.StatusSeeOther)
}

// ─── Навыки ───────────────────────────────────────────────

func (h *Handler) SkillsPage(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	skills, _ := h.admin.ListSkills(r.Context())
	h.render(w, "skills.html", map[string]any{"Session": sess, "Skills": skills})
}

func (h *Handler) CreateSkill(w http.ResponseWriter, r *http.Request) {
	_, _ = h.admin.CreateSkill(r.Context(), r.FormValue("name"), r.FormValue("category"))
	http.Redirect(w, r, "/admin/skills", http.StatusSeeOther)
}

func (h *Handler) DeleteSkill(w http.ResponseWriter, r *http.Request) {
	skillID, _ := strconv.Atoi(r.PathValue("id"))
	_ = h.admin.DeleteSkill(r.Context(), skillID)
	http.Redirect(w, r, "/admin/skills", http.StatusSeeOther)
}

// ─── Специальности ────────────────────────────────────────

func (h *Handler) SpecialtiesPage(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	specs, _ := h.admin.ListSpecialties(r.Context())
	h.render(w, "specialties.html", map[string]any{"Session": sess, "Specialties": specs})
}

func (h *Handler) CreateSpecialty(w http.ResponseWriter, r *http.Request) {
	_, _ = h.admin.CreateSpecialty(r.Context(), r.FormValue("name"))
	http.Redirect(w, r, "/admin/specialties", http.StatusSeeOther)
}

// ─── Аналитика ────────────────────────────────────────────

func (h *Handler) AnalyticsPage(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	kpis, _ := h.admin.GetRecruiterKPIs(r.Context())
	stats, _ := h.admin.GetDashboardStats(r.Context())

	rows, _ := h.db.Query(r.Context(), `SELECT vacancy_id, vacancy_title, stage, candidates_count FROM vw_vacancy_pipeline WHERE vacancy_status = 'open'`)
	type pipelineRow struct {
		VacancyID    int
		VacancyTitle string
		Stage        *string
		Count        int
	}
	var pipeline []pipelineRow
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var p pipelineRow
			_ = rows.Scan(&p.VacancyID, &p.VacancyTitle, &p.Stage, &p.Count)
			pipeline = append(pipeline, p)
		}
	}

	h.render(w, "analytics.html", map[string]any{
		"Session":     sess,
		"KPIs":        kpis,
		"Stats":       stats,
		"Pipeline":    pipeline,
		"StageLabels": model.StageLabels,
		"StageOrder":  model.StageOrder,
	})
}

func (h *Handler) ExportAnalyticsJSON(w http.ResponseWriter, r *http.Request) {
	kpis, _ := h.admin.GetRecruiterKPIs(r.Context())
	stats, _ := h.admin.GetDashboardStats(r.Context())

	rows, _ := h.db.Query(r.Context(), `SELECT vacancy_id, vacancy_title, stage, candidates_count FROM vw_vacancy_pipeline WHERE vacancy_status = 'open'`)
	type pipelineRow struct {
		VacancyID    int     `json:"vacancy_id"`
		VacancyTitle string  `json:"vacancy_title"`
		Stage        *string `json:"stage"`
		Count        int     `json:"candidates_count"`
	}
	var pipeline []pipelineRow
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var p pipelineRow
			_ = rows.Scan(&p.VacancyID, &p.VacancyTitle, &p.Stage, &p.Count)
			pipeline = append(pipeline, p)
		}
	}

	report := map[string]any{
		"generated_at":     time.Now().Format(time.RFC3339),
		"system":           "BulBaHunt 95",
		"dashboard_stats":  stats,
		"recruiter_kpi":    kpis,
		"vacancy_pipeline": pipeline,
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="bulbahunt_kpi_analytics.json"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// ─── Аудит-лог ───────────────────────────────────────────

func (h *Handler) AuditLogPage(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit == 0 {
		limit = 100
	}
	logs, _ := h.admin.GetAuditLog(r.Context(), limit)
	h.render(w, "audit_log.html", map[string]any{"Session": sess, "Logs": logs})
}

// ─── Заявки ───────────────────────────────────────────────

func (h *Handler) ApplicationsPage(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	rows, err := h.db.Query(r.Context(),
		`SELECT application_id, stage, source, applied_at, updated_at,
		        vacancy_id, vacancy_title, salary_min, salary_max, work_format,
		        candidate_id, first_name || ' ' || last_name AS candidate_name,
		        company_name, COALESCE(recruiter_name, ''), next_interview_at
		 FROM vw_applications_full ORDER BY updated_at DESC LIMIT 100`,
	)
	if err != nil {
		log.Printf("applications admin: %v", err)
	}

	var apps []*model.Application
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var a model.Application
			_ = rows.Scan(&a.ID, &a.Stage, &a.Source, &a.CreatedAt, &a.UpdatedAt,
				&a.VacancyID, &a.VacancyTitle, &a.SalaryMin, &a.SalaryMax, &a.WorkFormat,
				&a.CandidateID, &a.CandidateName, &a.CompanyName, &a.RecruiterName,
				&a.NextInterviewAt,
			)
			a.FillStageLabel()
			apps = append(apps, &a)
		}
	}

	h.render(w, "applications.html", map[string]any{
		"Session":      sess,
		"Applications": apps,
		"StageLabels":  model.StageLabels,
		"StageOrder":   model.StageOrder,
	})
}

func (h *Handler) AdvanceStage(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	appID, _ := strconv.Atoi(r.PathValue("id"))
	newStage := r.FormValue("stage")

	_ = h.applications.AdvanceStage(r.Context(), appID, newStage, sess.UserID, "Изменено администратором")
	http.Redirect(w, r, "/admin/applications", http.StatusSeeOther)
}

func (h *Handler) render(w http.ResponseWriter, name string, data any) {
	if err := h.renderer.Render(w, name, data); err != nil {
		log.Printf("admin render %s: %v", name, err)
		http.Error(w, "Ошибка отображения", http.StatusInternalServerError)
	}
}

func formatSalary(min, max *int) string {
	if min == nil && max == nil {
		return "Не указана"
	}
	if min != nil && max != nil {
		return fmt.Sprintf("%d – %d ₽", *min, *max)
	}
	if min != nil {
		return fmt.Sprintf("от %d ₽", *min)
	}
	return fmt.Sprintf("до %d ₽", *max)
}
