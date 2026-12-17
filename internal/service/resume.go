package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"recruitment-agency/internal/model"
	"recruitment-agency/internal/repository"
)

type ResumeService struct {
	resumes     *repository.ResumeRepository
	admin       *repository.AdminRepository
	uploadDir   string
	maxUploadMB int64
}

func NewResumeService(
	resumes *repository.ResumeRepository,
	admin *repository.AdminRepository,
	uploadDir string,
	maxUploadMB int64,
) *ResumeService {
	return &ResumeService{
		resumes:     resumes,
		admin:       admin,
		uploadDir:   uploadDir,
		maxUploadMB: maxUploadMB,
	}
}

func (s *ResumeService) ListByCandidate(ctx context.Context, candidateID int) ([]*model.Resume, error) {
	resumes, err := s.resumes.ListByCandidate(ctx, candidateID)
	if err != nil {
		return nil, fmt.Errorf("list resumes for candidate %d: %w", candidateID, err)
	}
	return resumes, nil
}

func (s *ResumeService) ListPublic(ctx context.Context, f repository.ResumeFilter) ([]*model.Resume, error) {
	resumes, err := s.resumes.ListPublic(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("list public resumes: %w", err)
	}
	return resumes, nil
}

func (s *ResumeService) GetByID(ctx context.Context, id int) (*model.Resume, error) {
	res, err := s.resumes.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get resume %d: %w", id, err)
	}
	return res, nil
}

type UploadResumeInput struct {
	CandidateID     int
	UserID          int
	Title           string
	SpecialtyID     *int
	ExperienceYears int
	IsPublic        bool
	Summary         string
	FileName        string
	FileReader      io.ReadSeeker
	FileSize        int64
	Skills          map[int]string // skill_id -> level
}

func (s *ResumeService) Upload(ctx context.Context, in UploadResumeInput) (*model.Resume, error) {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		return nil, ErrRequiredFields
	}

	maxBytes := s.maxUploadMB * 1024 * 1024
	if in.FileSize > maxBytes {
		return nil, fmt.Errorf("файл превышает максимальный размер %d МБ", s.maxUploadMB)
	}

	ext := strings.ToLower(filepath.Ext(in.FileName))
	if ext != ".pdf" && ext != ".docx" {
		return nil, fmt.Errorf("допустимы только форматы PDF и DOCX")
	}

	// Чтение magic bytes для проверки реального типа содержимого
	buf := make([]byte, 512)
	n, err := in.FileReader.Read(buf)
	if err != nil && err != io.EOF {
		return nil, fmt.Errorf("read file header: %w", err)
	}
	mimeType := http.DetectContentType(buf[:n])

	allowedMIMEs := map[string]bool{
		"application/pdf":          true,
		"application/zip":          true, // docx — это zip-архив
		"application/octet-stream": true, // некоторые браузеры шлют docx как octet-stream
	}
	if !allowedMIMEs[mimeType] {
		return nil, fmt.Errorf("недопустимый тип содержимого файла (%s)", mimeType)
	}

	if _, err := in.FileReader.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("seek file: %w", err)
	}

	// Безопасное имя файла и директория с защитой от Path Traversal
	candidateDir := filepath.Clean(filepath.Join(s.uploadDir, "resumes", strconv.Itoa(in.CandidateID)))
	if err := os.MkdirAll(candidateDir, 0755); err != nil {
		return nil, fmt.Errorf("create directory: %w", err)
	}

	safeTitle := sanitizeFilename(in.Title)
	savedFileName := fmt.Sprintf("%d_%s%s", time.Now().UnixMilli(), safeTitle, ext)
	fullPath := filepath.Clean(filepath.Join(candidateDir, savedFileName))

	if !strings.HasPrefix(fullPath, candidateDir) {
		return nil, fmt.Errorf("недопустимый путь к файлу")
	}

	dst, err := os.Create(fullPath)
	if err != nil {
		return nil, fmt.Errorf("create file on disk: %w", err)
	}

	written, err := io.Copy(dst, in.FileReader)
	_ = dst.Close()
	if err != nil {
		_ = os.Remove(fullPath)
		return nil, fmt.Errorf("copy file data: %w", err)
	}

	sizeInt := int(written)
	format := strings.TrimPrefix(ext, ".")
	resume := &model.Resume{
		CandidateID:     in.CandidateID,
		SpecialtyID:     in.SpecialtyID,
		Title:           in.Title,
		FilePath:        fullPath,
		FileName:        in.FileName,
		FileFormat:      format,
		FileSizeBytes:   &sizeInt,
		IsPublic:        in.IsPublic,
		ExperienceYears: in.ExperienceYears,
		Summary:         in.Summary,
	}

	id, err := s.resumes.Create(ctx, resume)
	if err != nil {
		_ = os.Remove(fullPath)
		return nil, fmt.Errorf("create resume record in db: %w", err)
	}
	resume.ID = id

	if len(in.Skills) > 0 {
		_ = s.resumes.SetResumeSkills(ctx, id, in.Skills)
	}

	if s.admin != nil {
		var uid *int
		if in.UserID > 0 {
			uid = &in.UserID
		}
		details := fmt.Sprintf(`{"title":"%s","file":"%s","experience":%d}`, in.Title, in.FileName, in.ExperienceYears)
		_ = s.admin.LogAction(ctx, "resume", &id, "resume_created", uid, details)
	}

	return resume, nil
}

func (s *ResumeService) TogglePublic(ctx context.Context, candidateID, resumeID, userID int) error {
	res, err := s.resumes.GetByID(ctx, resumeID)
	if err != nil {
		return fmt.Errorf("get resume: %w", err)
	}
	if candidateID != 0 && res.CandidateID != candidateID {
		return ErrAccessDenied
	}

	res.IsPublic = !res.IsPublic
	if err := s.resumes.Update(ctx, res); err != nil {
		return fmt.Errorf("update resume public status: %w", err)
	}

	if s.admin != nil {
		var uid *int
		if userID > 0 {
			uid = &userID
		}
		status := "private"
		if res.IsPublic {
			status = "public"
		}
		details := fmt.Sprintf(`{"title":"%s","status":"%s"}`, res.Title, status)
		_ = s.admin.LogAction(ctx, "resume", &resumeID, "resume_visibility_changed", uid, details)
	}

	return nil
}

func (s *ResumeService) Delete(ctx context.Context, candidateID, resumeID, userID int) error {
	res, err := s.resumes.GetByID(ctx, resumeID)
	if err != nil {
		return fmt.Errorf("get resume: %w", err)
	}
	if candidateID != 0 && res.CandidateID != candidateID {
		return ErrAccessDenied
	}

	_ = os.Remove(res.FilePath)
	if err := s.resumes.Delete(ctx, resumeID); err != nil {
		return fmt.Errorf("delete resume from db: %w", err)
	}

	if s.admin != nil {
		var uid *int
		if userID > 0 {
			uid = &userID
		}
		details := fmt.Sprintf(`{"title":"%s"}`, res.Title)
		_ = s.admin.LogAction(ctx, "resume", &resumeID, "resume_deleted", uid, details)
	}

	return nil
}

func (s *ResumeService) AuthorizeDownload(ctx context.Context, sess *model.SessionData, resumeID int) (*model.Resume, error) {
	if sess == nil {
		return nil, ErrAccessDenied
	}
	res, err := s.resumes.GetByID(ctx, resumeID)
	if err != nil {
		return nil, fmt.Errorf("get resume %d: %w", resumeID, err)
	}

	switch sess.Role {
	case model.RoleCandidate:
		if res.CandidateID != sess.ProfileID {
			return nil, ErrAccessDenied
		}
	case model.RoleRecruiter, model.RoleAdmin:
		if !res.IsPublic && sess.Role == model.RoleRecruiter {
			return nil, fmt.Errorf("резюме скрыто автором")
		}
	case model.RoleEmployer:
		return nil, ErrAccessDenied
	default:
		return nil, ErrAccessDenied
	}

	return res, nil
}

// ReadDownloadFile безопасно читает файл резюме с диска (или отдаёт резервный PDF, если файл недоступен на эфемерном диске).
func (s *ResumeService) ReadDownloadFile(_ context.Context, res *model.Resume) ([]byte, string, string, error) {
	cleanBase := filepath.Clean(s.uploadDir)
	cleanPath := filepath.Clean(filepath.FromSlash(res.FilePath))
	if !strings.HasPrefix(cleanPath, cleanBase+string(filepath.Separator)) {
		return nil, "", "", fmt.Errorf("недопустимый путь к файлу")
	}

	fileName := filepath.Base(res.FileName)
	if fileName == "" || fileName == "." {
		fileName = "resume.pdf"
	}

	data, err := os.ReadFile(cleanPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if !strings.HasSuffix(strings.ToLower(fileName), ".pdf") {
				fileName = strings.TrimSuffix(fileName, filepath.Ext(fileName)) + ".pdf"
			}
			return buildFallbackResumePDF(res), "application/pdf", fileName, nil
		}
		return nil, "", "", fmt.Errorf("read resume file: %w", err)
	}

	contentType := "application/pdf"
	if strings.EqualFold(filepath.Ext(cleanPath), ".docx") {
		contentType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	}
	return data, contentType, fileName, nil
}

func buildFallbackResumePDF(res *model.Resume) []byte {
	title := sanitizeFilename(res.Title)
	if title == "" {
		title = "Candidate Resume"
	}
	stream := fmt.Sprintf("BT /F1 18 Tf 50 740 Td (BulBaHunt 95 - Candidate Resume) Tj /F1 12 Tf 0 -30 Td (Title: %s) Tj 0 -20 Td (Experience: %d years) Tj ET", title, res.ExperienceYears)

	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	offsets := make([]int, 6)

	offsets[1] = buf.Len()
	buf.WriteString("1 0 obj << /Type /Catalog /Pages 2 0 R >> endobj\n")

	offsets[2] = buf.Len()
	buf.WriteString("2 0 obj << /Type /Pages /Kids [3 0 R] /Count 1 >> endobj\n")

	offsets[3] = buf.Len()
	buf.WriteString("3 0 obj << /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >> endobj\n")

	offsets[4] = buf.Len()
	fmt.Fprintf(&buf, "4 0 obj << /Length %d >> stream\n%s\nendstream endobj\n", len(stream), stream)

	offsets[5] = buf.Len()
	buf.WriteString("5 0 obj << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> endobj\n")

	xrefPos := buf.Len()
	buf.WriteString("xref\n0 6\n0000000000 65535 f \n")
	for i := 1; i <= 5; i++ {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offsets[i])
	}
	fmt.Fprintf(&buf, "trailer << /Size 6 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", xrefPos)
	return buf.Bytes()
}

func sanitizeFilename(s string) string {
	s = strings.ReplaceAll(s, " ", "_")
	var out strings.Builder
	for _, c := range s {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') || c == '_' || c == '-' {
			out.WriteRune(c)
		}
	}
	if out.Len() == 0 {
		return "resume"
	}
	return out.String()
}
