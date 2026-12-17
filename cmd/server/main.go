package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"recruitment-agency/internal/config"
	"recruitment-agency/internal/db"
	handleradmin "recruitment-agency/internal/handler/admin"
	handlerauth "recruitment-agency/internal/handler/auth"
	handlercandidate "recruitment-agency/internal/handler/candidate"
	handleremployer "recruitment-agency/internal/handler/employer"
	handlererrors "recruitment-agency/internal/handler/errors"
	handlerecruiter "recruitment-agency/internal/handler/recruiter"
	"recruitment-agency/internal/middleware"
	"recruitment-agency/internal/model"
	"recruitment-agency/internal/repository"
	"recruitment-agency/internal/service"
)

func main() {
	// ─── Конфигурация ──────────────────────────────────────
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	// ─── База данных ───────────────────────────────────────
	pool, err := db.NewPool(cfg)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()
	log.Println("✅ Database connected successfully")

	if err := db.RunMigrations(context.Background(), pool, "./migrations"); err != nil {
		log.Fatalf("migrations: %v", err)
	}

	// ─── Репозитории (Data Access Layer - Raw SQL) ─────────
	sessionRepo     := repository.NewSessionRepository(pool)
	userRepo        := repository.NewUserRepository(pool)
	candidateRepo   := repository.NewCandidateRepository(pool)
	resumeRepo      := repository.NewResumeRepository(pool)
	vacancyRepo     := repository.NewVacancyRepository(pool)
	applicationRepo := repository.NewApplicationRepository(pool)
	adminRepo       := repository.NewAdminRepository(pool)

	// ─── Сервисы (Business Logic Layer) ────────────────────
	authService        := service.NewAuthService(userRepo, sessionRepo, candidateRepo, adminRepo)
	candidateService   := service.NewCandidateService(candidateRepo, vacancyRepo, applicationRepo, resumeRepo, adminRepo)
	resumeService      := service.NewResumeService(resumeRepo, adminRepo, cfg.UploadDir, cfg.MaxUploadMB)
	vacancyService     := service.NewVacancyService(vacancyRepo, adminRepo)
	applicationService := service.NewApplicationService(applicationRepo, vacancyRepo, adminRepo, pool)
	adminService       := service.NewAdminService(adminRepo, userRepo, vacancyRepo, resumeRepo)

	// Очистка просроченных сессий раз в час
	go func() {
		for {
			time.Sleep(time.Hour)
			if err := sessionRepo.CleanExpired(context.Background()); err != nil {
				log.Printf("session cleanup error: %v", err)
			}
		}
	}()

	// ─── Обработчики (Presentation / HTTP Layer) ───────────
	authHandler      := handlerauth.New(authService)
	candidateHandler := handlercandidate.New(candidateService, resumeService, vacancyService, adminService, cfg)
	recruiterHandler := handlerecruiter.New(vacancyService, applicationService, resumeService, candidateService, adminService, pool)
	employerHandler  := handleremployer.New(vacancyService, applicationService, adminService)
	adminHandler     := handleradmin.New(adminService, vacancyService, applicationService, resumeService, pool)

	// ─── Роутер ────────────────────────────────────────────
	r := chi.NewRouter()
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.CleanPath)
	r.Use(chimw.GetHead)
	r.Use(middleware.LoadSession(sessionRepo))

	// Custom error pages (Win95 BSOD)
	r.NotFound(handlererrors.NotFoundHandler)
	r.MethodNotAllowed(handlererrors.InternalErrorHandler)

	// Статика
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	// Публичные маршруты
	r.Get("/",          authHandler.Home)
	r.Head("/",         authHandler.Home)
	r.Get("/login",     authHandler.LoginPage)
	r.Post("/login",    authHandler.Login)
	r.Get("/register",  authHandler.RegisterPage)
	r.Post("/register", authHandler.Register)
	r.Post("/logout",   authHandler.Logout)

	// Авторизационный middleware
	authMW := middleware.RequireAuth()

	// ─── 👤 Соискатель (Candidate) ──────────────────────────
	r.Group(func(r chi.Router) {
		r.Use(authMW)
		r.Use(middleware.RequireRole(model.RoleCandidate))

		r.Get("/candidate/dashboard",                    candidateHandler.Dashboard)
		r.Get("/candidate/profile",                      candidateHandler.ProfilePage)
		r.Post("/candidate/profile",                     candidateHandler.UpdateProfile)
		r.Get("/candidate/skills",                       candidateHandler.SkillsPage)
		r.Post("/candidate/skills/add",                  candidateHandler.AddSkill)
		r.Post("/candidate/skills/remove",               candidateHandler.RemoveSkill)
		r.Get("/candidate/resumes",                      candidateHandler.ResumesPage)
		r.Get("/candidate/resumes/upload",               candidateHandler.UploadResumePage)
		r.Post("/candidate/resumes/upload",              candidateHandler.UploadResume)
		r.Post("/candidate/resumes/{id}/toggle-public",  candidateHandler.ToggleResumePublic)
		r.Post("/candidate/resumes/{id}/delete",         candidateHandler.DeleteResume)
		r.Get("/candidate/vacancies",                    candidateHandler.VacanciesPage)
		r.Get("/candidate/vacancies/{id}",               candidateHandler.VacancyDetail)
		r.Post("/candidate/vacancies/{id}/apply",        candidateHandler.Apply)
		r.Get("/candidate/applications",                 candidateHandler.ApplicationsPage)
		r.Get("/candidate/applications/{id}",            candidateHandler.ApplicationDetail)
	})

	// ─── 🔍 Рекрутер (Recruiter) ────────────────────────────
	r.Group(func(r chi.Router) {
		r.Use(authMW)
		r.Use(middleware.RequireRole(model.RoleRecruiter))

		r.Get("/recruiter/dashboard",                    recruiterHandler.Dashboard)
		r.Get("/recruiter/vacancies",                    recruiterHandler.VacanciesPage)
		r.Get("/recruiter/vacancies/export",             recruiterHandler.ExportVacanciesJSON)
		r.Get("/recruiter/vacancies/sample-json",        recruiterHandler.ExportVacancySampleJSON)
		r.Post("/recruiter/vacancies/import",            recruiterHandler.ImportVacanciesJSON)
		r.Get("/recruiter/vacancies/create",             recruiterHandler.CreateVacancyPage)
		r.Post("/recruiter/vacancies/create",            recruiterHandler.CreateVacancy)
		r.Get("/recruiter/vacancies/{id}",               recruiterHandler.VacancyDetail)
		r.Get("/recruiter/vacancies/{id}/edit",          recruiterHandler.EditVacancyPage)
		r.Post("/recruiter/vacancies/{id}/edit",         recruiterHandler.EditVacancy)
		r.Post("/recruiter/vacancies/{id}/claim",        recruiterHandler.ClaimVacancy)
		r.Post("/recruiter/vacancies/{id}/publish",      recruiterHandler.PublishVacancy)
		
		// Воронка кандидатов (Канбан внутри конкретной вакансии)
		r.Get("/recruiter/vacancies/{id}/pipeline",      recruiterHandler.Pipeline)
		r.Post("/recruiter/applications/{id}/advance",   recruiterHandler.AdvanceStage)
		r.Post("/recruiter/applications/{id}/reject",    recruiterHandler.Reject)
		r.Post("/recruiter/applications/{id}/note",      recruiterHandler.UpdateNote)
		r.Get("/recruiter/applications/{id}",            recruiterHandler.ApplicationDetail)

		// Собеседования
		r.Get("/recruiter/interviews",                   recruiterHandler.InterviewsPage)
		r.Get("/recruiter/interviews/schedule/{appID}",  recruiterHandler.ScheduleInterviewPage)
		r.Post("/recruiter/interviews/schedule/{appID}", recruiterHandler.ScheduleInterview)
		r.Post("/recruiter/interviews/{id}/feedback",    recruiterHandler.InterviewFeedback)

		// База резюме и инвайты
		r.Get("/recruiter/resumes",                      recruiterHandler.ResumesPage)
		r.Get("/recruiter/resumes/{id}",                 recruiterHandler.ResumeDetail)
		r.Post("/recruiter/resumes/{id}/invite/{vacID}", recruiterHandler.InviteCandidate)
	})

	// ─── 🏢 Работодатель (Employer) ─────────────────────────
	r.Group(func(r chi.Router) {
		r.Use(authMW)
		r.Use(middleware.RequireRole(model.RoleEmployer))

		r.Get("/employer/dashboard",                     employerHandler.Dashboard)
		r.Get("/employer/vacancies",                     employerHandler.VacanciesPage)
		r.Get("/employer/vacancies/create",              employerHandler.CreateVacancyPage)
		r.Post("/employer/vacancies/create",             employerHandler.CreateVacancy)
		r.Get("/employer/vacancies/{id}",                employerHandler.VacancyDetail)
		r.Get("/employer/vacancies/{id}/candidates",     employerHandler.VacancyCandidates)
	})

	// ─── 👑 Администратор (Admin) ───────────────────────────
	r.Group(func(r chi.Router) {
		r.Use(authMW)
		r.Use(middleware.RequireRole(model.RoleAdmin))

		r.Get("/admin",                                  adminHandler.Dashboard)
		r.Get("/admin/users",                            adminHandler.UsersPage)
		r.Post("/admin/users/{id}/toggle-active",        adminHandler.ToggleUserActive)
		r.Post("/admin/users/{id}/reset-password",       adminHandler.ResetPassword)
		r.Get("/admin/vacancies",                        adminHandler.VacanciesPage)
		r.Get("/admin/vacancies/export",                 adminHandler.ExportVacanciesJSON)
		r.Post("/admin/vacancies/import",                adminHandler.ImportVacanciesJSON)
		r.Post("/admin/vacancies/{id}/close",            adminHandler.CloseVacancy)
		r.Get("/admin/resumes",                          adminHandler.ResumesPage)
		r.Post("/admin/resumes/{id}/toggle-public",      adminHandler.ToggleResumePublic)
		r.Get("/admin/skills",                           adminHandler.SkillsPage)
		r.Post("/admin/skills/create",                   adminHandler.CreateSkill)
		r.Post("/admin/skills/{id}/delete",              adminHandler.DeleteSkill)
		r.Get("/admin/specialties",                      adminHandler.SpecialtiesPage)
		r.Post("/admin/specialties/create",              adminHandler.CreateSpecialty)
		r.Get("/admin/analytics",                        adminHandler.AnalyticsPage)
		r.Get("/admin/analytics/export",                 adminHandler.ExportAnalyticsJSON)
		r.Get("/admin/audit-log",                        adminHandler.AuditLogPage)
		r.Get("/admin/applications",                     adminHandler.ApplicationsPage)
		r.Post("/admin/applications/{id}/advance",       adminHandler.AdvanceStage)
	})

	// Скачивание файлов резюме (авторизованные пользователи)
	r.With(authMW).Get("/resumes/download/{id}", candidateHandler.DownloadResume)

	addr := ":" + cfg.Server.Port
	log.Printf("🚀 Server running on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
