package view

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"
	"path/filepath"
	"reflect"
)

type Renderer struct {
	templates map[string]*template.Template
}

func SafeLen(v any) int {
	if v == nil {
		return 0
	}
	val := reflect.ValueOf(v)
	switch val.Kind() {
	case reflect.Slice, reflect.Array, reflect.Map, reflect.String:
		return val.Len()
	default:
		return 0
	}
}

func NewRenderer(dir string, funcMap template.FuncMap) (*Renderer, error) {
	mergedFuncMap := template.FuncMap{
		"len": SafeLen,
	}
	for k, v := range funcMap {
		mergedFuncMap[k] = v
	}

	baseTmpl, err := template.New("").Funcs(mergedFuncMap).ParseGlob("templates/shared/*.html")
	if err != nil {
		return nil, fmt.Errorf("parse shared templates: %w", err)
	}

	files, err := filepath.Glob(filepath.Join(dir, "*.html"))
	if err != nil {
		return nil, fmt.Errorf("glob dir %s: %w", dir, err)
	}

	// Находим все partials (начинающиеся с _)
	partials, err := filepath.Glob(filepath.Join(dir, "_*.html"))
	if err != nil {
		return nil, fmt.Errorf("glob partials %s: %w", dir, err)
	}

	tmpls := make(map[string]*template.Template)
	for _, f := range files {
		name := filepath.Base(f)
		clone, err := baseTmpl.Clone()
		if err != nil {
			return nil, fmt.Errorf("clone base for %s: %w", name, err)
		}

		// Добавляем partials
		if len(partials) > 0 {
			if _, err := clone.ParseFiles(partials...); err != nil {
				return nil, fmt.Errorf("parse partials for %s: %w", name, err)
			}
		}

		// Добавляем сам файл
		t, err := clone.ParseFiles(f)
		if err != nil {
			return nil, fmt.Errorf("parse file %s: %w", name, err)
		}

		tmpls[name] = t
	}

	return &Renderer{templates: tmpls}, nil
}

func (r *Renderer) Render(w http.ResponseWriter, name string, data any) error {
	t, ok := r.templates[name]
	if !ok {
		return fmt.Errorf("template %q not found", name)
	}
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "base", data); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, err := buf.WriteTo(w)
	return err
}

func (r *Renderer) RenderPartial(w http.ResponseWriter, name string, data any) error {
	t, ok := r.templates[name]
	if !ok {
		return fmt.Errorf("partial %q not found", name)
	}
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, name, data); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, err := buf.WriteTo(w)
	return err
}
