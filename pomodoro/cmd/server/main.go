package main

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"

	apphttp "pomodoro/internal/http"
	"pomodoro/internal/timer"
)

func main() {
	indexTpl, err := loadIndexTemplate()
	if err != nil {
		log.Fatalf("failed to load template: %v", err)
	}

	mux := http.NewServeMux()
	engine := timer.NewEngine(nil, timer.DefaultConfig())
	apiHandler := apphttp.NewAPIHandler(engine)
	apiHandler.Register(mux)

	staticDir, err := resolveStaticDir()
	if err != nil {
		log.Fatalf("failed to find static dir: %v", err)
	}
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(staticDir))))
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		if err := indexTpl.Execute(w, nil); err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
	})

	log.Println("server listening on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}

func loadIndexTemplate() (*template.Template, error) {
	paths := []string{
		"web/index.html",
		"web/templates/index.html",
		filepath.Join("pomodoro", "web", "index.html"),
		filepath.Join("pomodoro", "web", "templates", "index.html"),
	}

	for _, p := range paths {
		tpl, err := template.ParseFiles(p)
		if err == nil {
			return tpl, nil
		}
	}

	return nil, http.ErrMissingFile
}

func resolveStaticDir() (string, error) {
	paths := []string{
		"web/static",
		filepath.Join("pomodoro", "web", "static"),
	}

	for _, p := range paths {
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			return p, nil
		}
	}

	return "", http.ErrMissingFile
}
