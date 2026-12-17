package candidate

import (
	"fmt"
	"html/template"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"recruitment-agency/internal/config"
	"recruitment-agency/internal/middleware"
	"recruitment-agency/internal/model"
	"recruitment-agency/internal/repository"
	"recruitment-agency/internal/service"
	"recruitment-agency/internal/view"
)

type Handler struct {
	candidates *service.CandidateService
	resumes    *service.ResumeService
	vacancies  *service.VacancyService
	admin      *service.AdminService
	cfg        *config.Config
	renderer   *view.Renderer
}

func New(
	candidates *service.CandidateService,
	resumes *service.ResumeService,
	vacancies *service.VacancyService,
	admin *service.AdminService,
	cfg *config.Config,
) *Handler {
	funcMap := template.FuncMap{
		"salary":     formatSalary,
		"date":       func(t time.Time) string { return t.In(time.Local).Format("02.01.2006") },
		"datetime":   func(t time.Time) string { return t.In(time.Local).Format("02.01.2006 15:04") },
		"stageLabel": func(s string) string { return model.StageLabels[s] },
		"inc":        func(i int) int { return i + 1 },
	}

	renderer, err := view.NewRenderer("templates/candidate", funcMap)
	if err != nil {
		log.Fatalf("candidate templates: %v", err)
	}

	return &Handler{
		candidates: candidates,
		resumes:    resumes,
		vacancies:  vacancies,
		admin:      admin,
		cfg:        cfg,
		renderer:   renderer,
	}
}

// ─── Dashboard ────────────────────────────────────────────

func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	cand, err := h.candidates.GetProfileByUserID(r.Context(), sess.UserID)
	if err != nil {
		http.Error(w, "Профиль соискателя не найден", http.StatusInternalServerError)
		return
	}

	apps, _ := h.candidates.ListApplications(r.Context(), cand.ID)
	skills, _ := h.candidates.GetSkills(r.Context(), cand.ID)
	resumeList, _ := h.resumes.ListByCandidate(r.Context(), cand.ID)

	h.render(w, "dashboard.html", map[string]any{
		"Session":      sess,
		"Candidate":    cand,
		"Applications": apps,
		"Skills":       skills,
		"Resumes":      resumeList,
		"StageOrder":   model.StageOrder,
		"StageLabels":  model.StageLabels,
	})
}

// ─── Профиль ──────────────────────────────────────────────

func (h *Handler) ProfilePage(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	cand, err := h.candidates.GetProfileByUserID(r.Context(), sess.UserID)
	if err != nil {
		http.Error(w, "Ошибка получения профиля", http.StatusInternalServerError)
		return
	}
	h.render(w, "profile.html", map[string]any{"Session": sess, "Candidate": cand})
}

func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	cand, err := h.candidates.GetProfileByUserID(r.Context(), sess.UserID)
	if err != nil {
		http.Error(w, "Профиль не найден", http.StatusNotFound)
		return
	}

	if err := r.ParseMultipartForm(5 << 20); err != nil {
		_ = r.ParseForm()
	}

	cand.FirstName = r.FormValue("first_name")
	cand.LastName = r.FormValue("last_name")
	cand.Phone = r.FormValue("phone")
	cand.Telegram = strings.TrimPrefix(strings.TrimSpace(r.FormValue("telegram")), "@")
	cand.Location = r.FormValue("location")
	cand.Status = r.FormValue("status")

	// 1. Выбран стандартный аватар из пресетов
	if preset := r.FormValue("avatar_preset"); preset != "" {
		cand.AvatarURL = preset
	}

	// 2. Или загружен собственный файл аватарки
	file, fileHeader, err := r.FormFile("avatar_file")
	if err == nil && file != nil {
		defer file.Close()
		ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
		if ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".webp" || ext == ".svg" {
			os.MkdirAll("static/avatars", 0755)
			destPath := filepath.Join("static", "avatars", fmt.Sprintf("user_%d%s", cand.ID, ext))
			dst, err := os.Create(destPath)
			if err == nil {
				_, _ = io.Copy(dst, file)
				dst.Close()
				cand.AvatarURL = fmt.Sprintf("/static/avatars/user_%d%s?t=%d", cand.ID, ext, time.Now().Unix())
			}
		}
	}

	if err := h.candidates.UpdateProfile(r.Context(), cand); err != nil {
		h.render(w, "profile.html", map[string]any{
			"Session":   sess,
			"Candidate": cand,
			"Error":     err.Error(),
		})
		return
	}
	http.Redirect(w, r, "/candidate/profile", http.StatusSeeOther)
}

// ─── Навыки ───────────────────────────────────────────────

func (h *Handler) SkillsPage(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	cand, _ := h.candidates.GetProfileByUserID(r.Context(), sess.UserID)
	skills, _ := h.candidates.GetSkills(r.Context(), cand.ID)
	allSkills, _ := h.admin.ListSkills(r.Context())

	h.render(w, "skills.html", map[string]any{
		"Session":   sess,
		"Candidate": cand,
		"Skills":    skills,
		"AllSkills": allSkills,
	})
}

func (h *Handler) AddSkill(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	cand, _ := h.candidates.GetProfileByUserID(r.Context(), sess.UserID)
	skillID, _ := strconv.Atoi(r.FormValue("skill_id"))
	level := r.FormValue("level")

	_ = h.candidates.AddSkill(r.Context(), cand.ID, skillID, level)
	http.Redirect(w, r, "/candidate/skills", http.StatusSeeOther)
}

func (h *Handler) RemoveSkill(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	cand, _ := h.candidates.GetProfileByUserID(r.Context(), sess.UserID)
	skillID, _ := strconv.Atoi(r.FormValue("skill_id"))

	_ = h.candidates.RemoveSkill(r.Context(), cand.ID, skillID)
	http.Redirect(w, r, "/candidate/skills", http.StatusSeeOther)
}

// ─── Резюме ───────────────────────────────────────────────

func (h *Handler) ResumesPage(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	cand, _ := h.candidates.GetProfileByUserID(r.Context(), sess.UserID)
	resumeList, _ := h.resumes.ListByCandidate(r.Context(), cand.ID)
	specs, _ := h.admin.ListSpecialties(r.Context())

	h.render(w, "resumes.html", map[string]any{
		"Session":     sess,
		"Candidate":   cand,
		"Resumes":     resumeList,
		"Specialties": specs,
	})
}

func (h *Handler) UploadResumePage(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	specs, _ := h.admin.ListSpecialties(r.Context())
	skills, _ := h.admin.ListSkills(r.Context())
	h.render(w, "resume_upload.html", map[string]any{
		"Session":     sess,
		"Specialties": specs,
		"AllSkills":   skills,
	})
}

func (h *Handler) UploadResume(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	cand, _ := h.candidates.GetProfileByUserID(r.Context(), sess.UserID)

	maxBytes := h.cfg.MaxUploadMB * 1024 * 1024
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	if err := r.ParseMultipartForm(maxBytes); err != nil {
		http.Error(w, "Файл превышает допустимый размер 5 МБ", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("resume_file")
	if err != nil {
		http.Error(w, "Файл не выбран", http.StatusBadRequest)
		return
	}
	defer file.Close()

	var specIDPtr *int
	if sid, err := strconv.Atoi(r.FormValue("specialty_id")); err == nil && sid > 0 {
		specIDPtr = &sid
	}
	expYears, _ := strconv.Atoi(r.FormValue("experience_years"))

	skillsMap := map[int]string{}
	for _, sid := range r.Form["skill_ids"] {
		if id, err := strconv.Atoi(sid); err == nil {
			lvl := r.FormValue(fmt.Sprintf("skill_level_%d", id))
			if lvl == "" {
				lvl = "mid"
			}
			skillsMap[id] = lvl
		}
	}

	_, err = h.resumes.Upload(r.Context(), service.UploadResumeInput{
		CandidateID:     cand.ID,
		UserID:          sess.UserID,
		Title:           r.FormValue("title"),
		SpecialtyID:     specIDPtr,
		ExperienceYears: expYears,
		IsPublic:        r.FormValue("is_public") == "on",
		Summary:         r.FormValue("summary"),
		FileName:        header.Filename,
		FileReader:      file,
		FileSize:        header.Size,
		Skills:          skillsMap,
	})

	if err != nil {
		specs, _ := h.admin.ListSpecialties(r.Context())
		skills, _ := h.admin.ListSkills(r.Context())
		h.render(w, "resume_upload.html", map[string]any{
			"Session":     sess,
			"Specialties": specs,
			"AllSkills":   skills,
			"Error":       err.Error(),
		})
		return
	}

	http.Redirect(w, r, "/candidate/resumes", http.StatusSeeOther)
}

func (h *Handler) ToggleResumePublic(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	cand, _ := h.candidates.GetProfileByUserID(r.Context(), sess.UserID)
	resumeID, _ := strconv.Atoi(r.PathValue("id"))

	_ = h.resumes.TogglePublic(r.Context(), cand.ID, resumeID, sess.UserID)
	http.Redirect(w, r, "/candidate/resumes", http.StatusSeeOther)
}

func (h *Handler) DeleteResume(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	cand, _ := h.candidates.GetProfileByUserID(r.Context(), sess.UserID)
	resumeID, _ := strconv.Atoi(r.PathValue("id"))

	_ = h.resumes.Delete(r.Context(), cand.ID, resumeID, sess.UserID)
	http.Redirect(w, r, "/candidate/resumes", http.StatusSeeOther)
}

func (h *Handler) DownloadResume(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	resumeID, _ := strconv.Atoi(r.PathValue("id"))

	res, err := h.resumes.AuthorizeDownload(r.Context(), sess, resumeID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	data, contentType, fileName, err := h.resumes.ReadDownloadFile(r.Context(), res)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	disp := mime.FormatMediaType("attachment", map[string]string{"filename": fileName})
	if disp == "" {
		disp = `attachment; filename="resume.pdf"`
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", disp)
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// ─── Вакансии ─────────────────────────────────────────────

func (h *Handler) VacanciesPage(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	cand, _ := h.candidates.GetProfileByUserID(r.Context(), sess.UserID)

	search := r.URL.Query().Get("search")
	specID, _ := strconv.Atoi(r.URL.Query().Get("specialty_id"))
	workFormat := r.URL.Query().Get("work_format")
	sortBy := r.URL.Query().Get("sort_by")
	if sortBy == "" {
		sortBy = "newest"
	}

	filter := repository.VacancyFilter{
		Search:      search,
		SpecialtyID: specID,
		WorkFormat:  workFormat,
	}

	vacancies, _ := h.candidates.ListVacancies(r.Context(), cand.ID, filter, sortBy)
	specs, _ := h.admin.ListSpecialties(r.Context())

	h.render(w, "vacancies.html", map[string]any{
		"Session":     sess,
		"Vacancies":   vacancies,
		"Specialties": specs,
		"Filter": map[string]any{
			"Search":      search,
			"SpecialtyID": specID,
			"WorkFormat":  workFormat,
			"SortBy":      sortBy,
		},
	})
}

func (h *Handler) VacancyDetail(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	cand, _ := h.candidates.GetProfileByUserID(r.Context(), sess.UserID)
	vacID, _ := strconv.Atoi(r.PathValue("id"))

	v, err := h.vacancies.GetByID(r.Context(), vacID)
	if err != nil {
		http.Error(w, "Вакансия не найдена", http.StatusNotFound)
		return
	}

	apps, _ := h.candidates.ListApplications(r.Context(), cand.ID)
	alreadyApplied := false
	for _, a := range apps {
		if a.VacancyID == vacID {
			alreadyApplied = true
			break
		}
	}

	resumeList, _ := h.resumes.ListByCandidate(r.Context(), cand.ID)

	h.render(w, "vacancy_detail.html", map[string]any{
		"Session":        sess,
		"Vacancy":        v,
		"AlreadyApplied": alreadyApplied,
		"Resumes":        resumeList,
	})
}

func (h *Handler) Apply(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	cand, _ := h.candidates.GetProfileByUserID(r.Context(), sess.UserID)
	vacID, _ := strconv.Atoi(r.PathValue("id"))

	var resumeIDPtr *int
	if rid, err := strconv.Atoi(r.FormValue("resume_id")); err == nil && rid > 0 {
		resumeIDPtr = &rid
	}

	if err := h.candidates.Apply(r.Context(), cand.ID, vacID, resumeIDPtr); err != nil {
		log.Printf("apply error: %v", err)
	}

	http.Redirect(w, r, "/candidate/applications", http.StatusSeeOther)
}

// ─── Заявки ───────────────────────────────────────────────

func (h *Handler) ApplicationsPage(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	cand, _ := h.candidates.GetProfileByUserID(r.Context(), sess.UserID)
	apps, _ := h.candidates.ListApplications(r.Context(), cand.ID)

	h.render(w, "applications.html", map[string]any{
		"Session":      sess,
		"Applications": apps,
		"StageLabels":  model.StageLabels,
	})
}

func (h *Handler) ApplicationDetail(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	cand, _ := h.candidates.GetProfileByUserID(r.Context(), sess.UserID)
	appID, _ := strconv.Atoi(r.PathValue("id"))

	app, history, err := h.candidates.GetApplicationDetail(r.Context(), cand.ID, appID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	h.render(w, "application_detail.html", map[string]any{
		"Session":     sess,
		"App":         app,
		"History":     history,
		"StageOrder":  model.StageOrder,
		"StageLabels": model.StageLabels,
	})
}

func (h *Handler) render(w http.ResponseWriter, name string, data any) {
	if err := h.renderer.Render(w, name, data); err != nil {
		log.Printf("candidate render %s: %v", name, err)
		http.Error(w, "Ошибка отображения страницы", http.StatusInternalServerError)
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
