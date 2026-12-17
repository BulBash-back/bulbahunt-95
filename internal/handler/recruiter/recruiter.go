package recruiter

import (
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
	vacancies    *service.VacancyService
	applications *service.ApplicationService
	resumes      *service.ResumeService
	candidates   *service.CandidateService
	admin        *service.AdminService
	db           *pgxpool.Pool
	renderer     *view.Renderer
}

func New(
	vacancies *service.VacancyService,
	applications *service.ApplicationService,
	resumes *service.ResumeService,
	candidates *service.CandidateService,
	admin *service.AdminService,
	db *pgxpool.Pool,
) *Handler {
	funcMap := template.FuncMap{
		"salary":        formatSalary,
		"date":          func(t time.Time) string { return t.In(time.Local).Format("02.01.2006") },
		"datetime":      func(t time.Time) string { return t.In(time.Local).Format("02.01.2006 15:04") },
		"datetimeInput": func(t time.Time) string { return t.In(time.Local).Format("2006-01-02T15:04") },
		"stageLabel":    func(s string) string { return model.StageLabels[s] },
		"eqPtr":         func(ptr *int, val int) bool { return ptr != nil && *ptr == val },
	}

	renderer, err := view.NewRenderer("templates/recruiter", funcMap)
	if err != nil {
		log.Fatalf("recruiter templates: %v", err)
	}

	return &Handler{
		vacancies:    vacancies,
		applications: applications,
		resumes:      resumes,
		candidates:   candidates,
		admin:        admin,
		db:           db,
		renderer:     renderer,
	}
}

// ─── Dashboard ────────────────────────────────────────────

func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	rec := h.getRecruiter(r, sess)
	if rec == nil {
		http.Error(w, "Профиль рекрутера не найден", http.StatusInternalServerError)
		return
	}

	vacancies, _ := h.vacancies.List(r.Context(), repository.VacancyFilter{RecruiterID: rec.ID, Status: "open"})
	pendingRequests, _ := h.vacancies.List(r.Context(), repository.VacancyFilter{RecruiterID: rec.ID, Status: "draft", IncludeUnassigned: true})
	stats, _ := h.admin.GetDashboardStats(r.Context())
	interviews, _ := h.getUpcomingInterviews(r, rec.ID)

	h.render(w, "dashboard.html", map[string]any{
		"Session":         sess,
		"Recruiter":       rec,
		"Vacancies":       vacancies,
		"PendingRequests": pendingRequests,
		"Stats":           stats,
		"Interviews":      interviews,
		"StageLabels":     model.StageLabels,
	})
}

// ─── Вакансии ─────────────────────────────────────────────

func (h *Handler) VacanciesPage(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	rec := h.getRecruiter(r, sess)
	status := r.URL.Query().Get("status")
	vacancies, _ := h.vacancies.List(r.Context(), repository.VacancyFilter{
		RecruiterID:       rec.ID,
		Status:            status,
		IncludeUnassigned: true,
	})
	drafts, _ := h.vacancies.List(r.Context(), repository.VacancyFilter{
		RecruiterID:       rec.ID,
		Status:            "draft",
		IncludeUnassigned: true,
	})
	h.render(w, "vacancies.html", map[string]any{
		"Session":    sess,
		"Vacancies":  vacancies,
		"Filter":     status,
		"DraftCount": len(drafts),
		"Success":    r.URL.Query().Get("success"),
		"Error":      r.URL.Query().Get("error"),
	})
}

func (h *Handler) ExportVacanciesJSON(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	rec := h.getRecruiter(r, sess)
	if rec == nil {
		http.Error(w, "Профиль рекрутера не найден", http.StatusForbidden)
		return
	}
	status := r.URL.Query().Get("status")
	data, err := h.vacancies.ExportJSON(r.Context(), repository.VacancyFilter{
		RecruiterID:       rec.ID,
		Status:            status,
		IncludeUnassigned: true,
	}, "BulBaHunt 95 (Recruiter Export)")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="vacancies_export.json"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (h *Handler) ExportVacancySampleJSON(w http.ResponseWriter, _ *http.Request) {
	sample := `{
  "vacancies": [
    {
      "title": "Senior Rust / Distributed Systems Engineer",
      "company_name": "ООО ТехКорп",
      "specialty": "Backend Go",
      "salary_min": 290000,
      "salary_max": 390000,
      "location": "Москва / Удаленно",
      "work_format": "remote",
      "status": "draft",
      "description": "Разработка высоконагруженных микросервисов и систем обработки очередей.",
      "skills": ["PostgreSQL", "Docker", "Kubernetes", "Git"]
    }
  ]
}
`
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="vacancies_sample.json"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(sample))
}

func (h *Handler) ImportVacanciesJSON(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	rec := h.getRecruiter(r, sess)
	if rec == nil {
		http.Redirect(w, r, "/recruiter/vacancies?error="+url.QueryEscape("Профиль рекрутера не найден"), http.StatusSeeOther)
		return
	}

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

	count, err := h.vacancies.ImportJSON(r.Context(), rawData, &rec.ID, sess.UserID)
	if err != nil {
		http.Redirect(w, r, "/recruiter/vacancies?error="+url.QueryEscape(err.Error()), http.StatusSeeOther)
		return
	}

	msg := fmt.Sprintf("Успешно импортировано вакансий из JSON: %d", count)
	http.Redirect(w, r, "/recruiter/vacancies?success="+url.QueryEscape(msg), http.StatusSeeOther)
}

func (h *Handler) CreateVacancyPage(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	specs, _ := h.admin.ListSpecialties(r.Context())
	skills, _ := h.admin.ListSkills(r.Context())
	employers := h.getEmployers(r)
	h.render(w, "vacancy_form.html", map[string]any{
		"Session":     sess,
		"Specialties": specs,
		"Skills":      skills,
		"Employers":   employers,
		"IsNew":       true,
	})
}

func (h *Handler) CreateVacancy(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	rec := h.getRecruiter(r, sess)

	v, skillIDs, reqMap := h.parseVacancyForm(r)
	v.RecruiterID = &rec.ID
	v.Status = r.FormValue("status")
	if v.Status == "" {
		v.Status = "open"
	}

	id, err := h.vacancies.Create(r.Context(), v, skillIDs, reqMap)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/recruiter/vacancies/%d", id), http.StatusSeeOther)
}

func (h *Handler) VacancyDetail(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	vacID, _ := strconv.Atoi(r.PathValue("id"))
	v, err := h.vacancies.GetByID(r.Context(), vacID)
	if err != nil {
		http.Error(w, "Вакансия не найдена", http.StatusNotFound)
		return
	}
	apps, _ := h.applications.ListByVacancy(r.Context(), vacID)
	h.render(w, "vacancy_detail.html", map[string]any{
		"Session":      sess,
		"Vacancy":      v,
		"Applications": apps,
		"StageLabels":  model.StageLabels,
	})
}

func (h *Handler) EditVacancyPage(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	vacID, _ := strconv.Atoi(r.PathValue("id"))
	v, _ := h.vacancies.GetByID(r.Context(), vacID)
	specs, _ := h.admin.ListSpecialties(r.Context())
	skills, _ := h.admin.ListSkills(r.Context())
	employers := h.getEmployers(r)

	selectedSkills := map[int]bool{}
	if v != nil {
		for _, sk := range v.Skills {
			selectedSkills[sk.ID] = true
		}
	}

	h.render(w, "vacancy_form.html", map[string]any{
		"Session":        sess,
		"Vacancy":        v,
		"Specialties":    specs,
		"Skills":         skills,
		"SelectedSkills": selectedSkills,
		"Employers":      employers,
		"IsNew":          false,
	})
}

func (h *Handler) EditVacancy(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	rec := h.getRecruiter(r, sess)
	vacID, _ := strconv.Atoi(r.PathValue("id"))
	existing, _ := h.vacancies.GetByID(r.Context(), vacID)

	v, skillIDs, reqMap := h.parseVacancyForm(r)
	v.ID = vacID
	v.Status = r.FormValue("status")
	if existing != nil {
		if existing.RecruiterID != nil {
			v.RecruiterID = existing.RecruiterID
		} else if rec != nil {
			v.RecruiterID = &rec.ID
		}
		if v.Status == "" {
			v.Status = existing.Status
		}
	}

	_ = h.vacancies.Update(r.Context(), v, skillIDs, reqMap)
	http.Redirect(w, r, fmt.Sprintf("/recruiter/vacancies/%d", vacID), http.StatusSeeOther)
}

func (h *Handler) ClaimVacancy(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	rec := h.getRecruiter(r, sess)
	vacID, _ := strconv.Atoi(r.PathValue("id"))
	if rec != nil {
		_ = h.vacancies.Claim(r.Context(), vacID, rec.ID, sess.UserID)
	}
	http.Redirect(w, r, fmt.Sprintf("/recruiter/vacancies/%d", vacID), http.StatusSeeOther)
}

func (h *Handler) PublishVacancy(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	rec := h.getRecruiter(r, sess)
	vacID, _ := strconv.Atoi(r.PathValue("id"))
	if rec != nil {
		_ = h.vacancies.Publish(r.Context(), vacID, rec.ID, sess.UserID)
	}
	http.Redirect(w, r, fmt.Sprintf("/recruiter/vacancies/%d", vacID), http.StatusSeeOther)
}

// ─── Воронка кандидатов (Канбан по выбранной вакансии) ────

func (h *Handler) Pipeline(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	vacID, _ := strconv.Atoi(r.PathValue("id"))
	v, err := h.vacancies.GetByID(r.Context(), vacID)
	if err != nil {
		http.Error(w, "Вакансия не найдена", http.StatusNotFound)
		return
	}

	pipeline, err := h.applications.GetPipeline(r.Context(), vacID)
	if err != nil {
		http.Error(w, "Ошибка воронки", http.StatusInternalServerError)
		return
	}

	h.render(w, "pipeline.html", map[string]any{
		"Session":     sess,
		"Vacancy":     v,
		"Pipeline":    pipeline,
		"StageOrder":  model.StageOrder,
		"StageLabels": model.StageLabels,
	})
}

func (h *Handler) AdvanceStage(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	appID, _ := strconv.Atoi(r.PathValue("id"))
	newStage := r.FormValue("stage")
	comment := r.FormValue("comment")

	if err := h.applications.AdvanceStage(r.Context(), appID, newStage, sess.UserID, comment); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	app, _ := h.applications.GetByID(r.Context(), appID)
	referer := r.Header.Get("Referer")
	if referer == "" {
		referer = fmt.Sprintf("/recruiter/vacancies/%d/pipeline", app.VacancyID)
	}
	http.Redirect(w, r, referer, http.StatusSeeOther)
}

func (h *Handler) Reject(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	appID, _ := strconv.Atoi(r.PathValue("id"))
	reason := r.FormValue("reason")

	_ = h.applications.Reject(r.Context(), appID, sess.UserID, reason)
	http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
}

func (h *Handler) UpdateNote(w http.ResponseWriter, r *http.Request) {
	appID, _ := strconv.Atoi(r.PathValue("id"))
	_ = h.applications.UpdateNote(r.Context(), appID, r.FormValue("note"))
	http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
}

func (h *Handler) ApplicationDetail(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	appID, _ := strconv.Atoi(r.PathValue("id"))
	app, err := h.applications.GetByID(r.Context(), appID)
	if err != nil || app == nil {
		http.Error(w, "Заявка не найдена", http.StatusNotFound)
		return
	}
	history, _ := h.applications.GetHistory(r.Context(), appID)
	cand, _ := h.candidates.GetByID(r.Context(), app.CandidateID)

	h.render(w, "application_detail.html", map[string]any{
		"Session":     sess,
		"App":         app,
		"Candidate":   cand,
		"History":     history,
		"StageOrder":  model.StageOrder,
		"StageLabels": model.StageLabels,
	})
}

// ─── Собеседования ────────────────────────────────────────

func (h *Handler) InterviewsPage(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	rec := h.getRecruiter(r, sess)
	interviews, _ := h.getUpcomingInterviews(r, rec.ID)
	h.render(w, "interviews.html", map[string]any{"Session": sess, "Interviews": interviews})
}

func (h *Handler) ScheduleInterviewPage(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	appID, _ := strconv.Atoi(r.PathValue("appID"))
	app, _ := h.applications.GetByID(r.Context(), appID)
	h.render(w, "interview_form.html", map[string]any{"Session": sess, "App": app})
}

func (h *Handler) ScheduleInterview(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	rec := h.getRecruiter(r, sess)
	appID, _ := strconv.Atoi(r.PathValue("appID"))
	app, _ := h.applications.GetByID(r.Context(), appID)

	scheduledAt, err := time.ParseInLocation("2006-01-02T15:04", r.FormValue("scheduled_at"), time.Local)
	if err != nil {
		h.render(w, "interview_form.html", map[string]any{
			"Session": sess,
			"App":     app,
			"Error":   "Неверный формат даты/времени",
		})
		return
	}
	duration, _ := strconv.Atoi(r.FormValue("duration_min"))

	err = h.applications.ScheduleInterview(r.Context(), service.ScheduleInterviewInput{
		ApplicationID: appID,
		ScheduledAt:   scheduledAt,
		DurationMin:   duration,
		Format:        r.FormValue("format"),
		LinkOrAddr:    r.FormValue("link_or_addr"),
		RecruiterID:   rec.ID,
		UserID:        sess.UserID,
	})

	if err != nil {
		h.render(w, "interview_form.html", map[string]any{
			"Session": sess,
			"App":     app,
			"Error":   err.Error(),
		})
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/recruiter/vacancies/%d/pipeline", app.VacancyID), http.StatusSeeOther)
}

func (h *Handler) InterviewFeedback(w http.ResponseWriter, r *http.Request) {
	intID, _ := strconv.Atoi(r.PathValue("id"))
	result := r.FormValue("result")
	feedback := r.FormValue("feedback")

	_ = h.applications.SubmitInterviewFeedback(r.Context(), intID, result, feedback)
	ref := r.Header.Get("Referer")
	if ref == "" {
		ref = "/recruiter/interviews"
	}
	http.Redirect(w, r, ref, http.StatusSeeOther)
}

// ─── База резюме ──────────────────────────────────────────

func (h *Handler) ResumesPage(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	specID, _ := strconv.Atoi(r.URL.Query().Get("specialty_id"))
	expYears, _ := strconv.Atoi(r.URL.Query().Get("experience_years"))
	search := r.URL.Query().Get("search")
	sortBy := r.URL.Query().Get("sort_by")
	if sortBy == "" {
		sortBy = "date_desc"
	}

	resumeList, _ := h.resumes.ListPublic(r.Context(), repository.ResumeFilter{
		SpecialtyID:     specID,
		Search:          search,
		ExperienceYears: expYears,
		SortBy:          sortBy,
	})
	specs, _ := h.admin.ListSpecialties(r.Context())
	vacancies, _ := h.vacancies.List(r.Context(), repository.VacancyFilter{Status: "open"})

	h.render(w, "resumes.html", map[string]any{
		"Session":     sess,
		"Resumes":     resumeList,
		"Specialties": specs,
		"Vacancies":   vacancies,
		"Filter":      map[string]any{"SpecialtyID": specID, "Search": search, "Experience": expYears, "SortBy": sortBy},
	})
}

func (h *Handler) ResumeDetail(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	resumeID, _ := strconv.Atoi(r.PathValue("id"))
	res, err := h.resumes.GetByID(r.Context(), resumeID)
	if err != nil {
		http.Error(w, "Резюме не найдено", http.StatusNotFound)
		return
	}

	cand, _ := h.candidates.GetByID(r.Context(), res.CandidateID)
	skills, _ := h.candidates.GetSkills(r.Context(), res.CandidateID)
	vacancies, _ := h.vacancies.List(r.Context(), repository.VacancyFilter{Status: "open"})

	h.render(w, "resume_detail.html", map[string]any{
		"Session":   sess,
		"Resume":    res,
		"Candidate": cand,
		"Skills":    skills,
		"Vacancies": vacancies,
	})
}

func (h *Handler) InviteCandidate(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	resumeID, _ := strconv.Atoi(r.PathValue("id"))
	vacID, _ := strconv.Atoi(r.PathValue("vacID"))

	res, _ := h.resumes.GetByID(r.Context(), resumeID)
	resPtr := resumeID
	_ = h.applications.InviteCandidate(r.Context(), vacID, res.CandidateID, &resPtr, sess.UserID)

	http.Redirect(w, r, fmt.Sprintf("/recruiter/vacancies/%d/pipeline", vacID), http.StatusSeeOther)
}

// ─── Helpers ──────────────────────────────────────────────

func (h *Handler) getRecruiter(r *http.Request, sess *model.SessionData) *model.Recruiter {
	row := h.db.QueryRow(r.Context(),
		`SELECT rec.id, rec.user_id, rec.full_name, COALESCE(rec.phone,''), rec.created_at, rec.updated_at, u.email
		 FROM recruiters rec JOIN users u ON u.id = rec.user_id WHERE rec.user_id = $1`,
		sess.UserID,
	)
	var rec model.Recruiter
	if err := row.Scan(&rec.ID, &rec.UserID, &rec.FullName, &rec.Phone, &rec.CreatedAt, &rec.UpdatedAt, &rec.Email); err != nil {
		return nil
	}
	return &rec
}

func (h *Handler) getEmployers(r *http.Request) []*model.Employer {
	rows, _ := h.db.Query(r.Context(),
		`SELECT e.id, e.user_id, e.company_name, COALESCE(e.inn,''), COALESCE(e.website,''),
		        COALESCE(e.description,''), COALESCE(e.contact_person,''), COALESCE(e.contact_phone,''),
		        e.created_at, e.updated_at, u.email
		 FROM employers e JOIN users u ON u.id = e.user_id ORDER BY e.company_name`,
	)
	if rows == nil {
		return nil
	}
	defer rows.Close()
	var employers []*model.Employer
	for rows.Next() {
		var e model.Employer
		rows.Scan(&e.ID, &e.UserID, &e.CompanyName, &e.INN, &e.Website,
			&e.Description, &e.ContactPerson, &e.ContactPhone, &e.CreatedAt, &e.UpdatedAt, &e.Email)
		employers = append(employers, &e)
	}
	return employers
}

func (h *Handler) getUpcomingInterviews(r *http.Request, recruiterID int) ([]*model.Interview, error) {
	rows, err := h.db.Query(r.Context(),
		`SELECT i.id, i.application_id, i.scheduled_at, i.duration_min,
		        i.format, COALESCE(i.link_or_addr,''), COALESCE(i.feedback,''), i.result,
		        i.created_by, i.created_at,
		        CONCAT(c.first_name,' ',c.last_name),
		        v.title, e.company_name
		 FROM interviews i
		 JOIN applications a ON a.id = i.application_id
		 JOIN candidates c   ON c.id = a.candidate_id
		 JOIN vacancies v    ON v.id = a.vacancy_id
		 JOIN employers e    ON e.id = v.employer_id
		 WHERE i.created_by = $1 AND i.result = 'pending'
		 ORDER BY i.scheduled_at`,
		recruiterID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var interviews []*model.Interview
	for rows.Next() {
		var i model.Interview
		rows.Scan(&i.ID, &i.ApplicationID, &i.ScheduledAt, &i.DurationMin,
			&i.Format, &i.LinkOrAddr, &i.Feedback, &i.Result,
			&i.CreatedBy, &i.CreatedAt,
			&i.CandidateName, &i.VacancyTitle, &i.CompanyName)
		interviews = append(interviews, &i)
	}
	return interviews, nil
}

func (h *Handler) parseVacancyForm(r *http.Request) (*model.Vacancy, []int, map[int]bool) {
	empID, _ := strconv.Atoi(r.FormValue("employer_id"))
	specID, _ := strconv.Atoi(r.FormValue("specialty_id"))
	salMin, _ := strconv.Atoi(r.FormValue("salary_min"))
	salMax, _ := strconv.Atoi(r.FormValue("salary_max"))

	v := &model.Vacancy{
		EmployerID:  empID,
		Title:       strings.TrimSpace(r.FormValue("title")),
		Description: r.FormValue("description"),
		Location:    r.FormValue("location"),
		WorkFormat:  r.FormValue("work_format"),
	}
	if specID > 0 {
		v.SpecialtyID = &specID
	}
	if salMin > 0 {
		v.SalaryMin = &salMin
	}
	if salMax > 0 {
		v.SalaryMax = &salMax
	}

	r.ParseForm()
	skillIDs := []int{}
	reqMap := map[int]bool{}
	for _, sid := range r.Form["skill_ids"] {
		if id, err := strconv.Atoi(sid); err == nil {
			skillIDs = append(skillIDs, id)
			reqMap[id] = true
		}
	}

	return v, skillIDs, reqMap
}

func (h *Handler) render(w http.ResponseWriter, name string, data any) {
	if err := h.renderer.Render(w, name, data); err != nil {
		log.Printf("recruiter render %s: %v", name, err)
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
