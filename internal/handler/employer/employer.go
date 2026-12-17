package employer

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"recruitment-agency/internal/middleware"
	"recruitment-agency/internal/model"
	"recruitment-agency/internal/repository"
	"recruitment-agency/internal/service"
	"recruitment-agency/internal/view"
)

type Handler struct {
	vacancies    *service.VacancyService
	applications *service.ApplicationService
	admin        *service.AdminService
	renderer     *view.Renderer
}

func New(
	vacancies *service.VacancyService,
	applications *service.ApplicationService,
	admin *service.AdminService,
) *Handler {
	funcMap := template.FuncMap{
		"salary":     formatSalary,
		"date":       func(t time.Time) string { return t.In(time.Local).Format("02.01.2006") },
		"datetime":   func(t time.Time) string { return t.In(time.Local).Format("02.01.2006 15:04") },
		"stageLabel": func(s string) string { return model.StageLabels[s] },
	}

	renderer, err := view.NewRenderer("templates/employer", funcMap)
	if err != nil {
		log.Fatalf("employer templates: %v", err)
	}

	return &Handler{
		vacancies:    vacancies,
		applications: applications,
		admin:        admin,
		renderer:     renderer,
	}
}

func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	vacancies, _ := h.vacancies.List(r.Context(), repository.VacancyFilter{EmployerID: sess.ProfileID})

	var draftCount, openCount, closedCount, activeCandidates, hiredCount int
	for _, v := range vacancies {
		switch v.Status {
		case "draft":
			draftCount++
		case "open", "in_progress":
			openCount++
		case "closed":
			closedCount++
		}
		if apps, err := h.applications.ListByVacancy(r.Context(), v.ID); err == nil {
			for _, a := range apps {
				switch a.Stage {
				case model.StageHired:
					hiredCount++
				case model.StageRejected:
					// не считаем в активных
				default:
					activeCandidates++
				}
			}
		}
	}

	h.render(w, "dashboard.html", map[string]any{
		"Session":   sess,
		"Vacancies": vacancies,
		"EmpStats": map[string]int{
			"Total":            len(vacancies),
			"Draft":            draftCount,
			"Open":             openCount,
			"Closed":           closedCount,
			"ActiveCandidates": activeCandidates,
			"Hired":            hiredCount,
		},
	})
}

func (h *Handler) VacanciesPage(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	status := r.URL.Query().Get("status")
	vacancies, _ := h.vacancies.List(r.Context(), repository.VacancyFilter{
		EmployerID: sess.ProfileID,
		Status:     status,
	})
	h.render(w, "vacancies.html", map[string]any{
		"Session":   sess,
		"Vacancies": vacancies,
		"Filter":    status,
	})
}

func (h *Handler) CreateVacancyPage(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	specs, _ := h.admin.ListSpecialties(r.Context())
	recs, _ := h.admin.ListRecruiters(r.Context())
	h.render(w, "vacancy_form.html", map[string]any{
		"Session":     sess,
		"Specialties": specs,
		"Recruiters":  recs,
		"IsNew":       true,
	})
}

func (h *Handler) CreateVacancy(w http.ResponseWriter, r *http.Request) {
	sess := middleware.GetSession(r)
	specID, _ := strconv.Atoi(r.FormValue("specialty_id"))
	salMin, _ := strconv.Atoi(r.FormValue("salary_min"))
	salMax, _ := strconv.Atoi(r.FormValue("salary_max"))

	v := &model.Vacancy{
		EmployerID:  sess.ProfileID,
		RecruiterID: nil,
		Title:       strings.TrimSpace(r.FormValue("title")),
		Description: r.FormValue("description"),
		Location:    r.FormValue("location"),
		WorkFormat:  r.FormValue("work_format"),
		Status:      "draft",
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

	id, err := h.vacancies.Create(r.Context(), v, nil, nil)
	if err != nil {
		specs, _ := h.admin.ListSpecialties(r.Context())
		recs, _ := h.admin.ListRecruiters(r.Context())
		h.render(w, "vacancy_form.html", map[string]any{
			"Session":     sess,
			"Specialties": specs,
			"Recruiters":  recs,
			"IsNew":       true,
			"Error":       err.Error(),
		})
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/employer/vacancies/%d", id), http.StatusSeeOther)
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

func (h *Handler) VacancyCandidates(w http.ResponseWriter, r *http.Request) {
	h.VacancyDetail(w, r)
}

func (h *Handler) render(w http.ResponseWriter, name string, data any) {
	if err := h.renderer.Render(w, name, data); err != nil {
		log.Printf("employer render %s: %v", name, err)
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
