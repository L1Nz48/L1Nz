package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	initMongo()

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/profile", jsonHandler(profile))
	mux.HandleFunc("GET /api/about", jsonHandler(about))
	mux.HandleFunc("GET /api/skills", jsonHandler(skillGroups))
	mux.HandleFunc("GET /api/projects", jsonHandler(projects))
	mux.HandleFunc("GET /api/certificates", jsonHandler(certificates))
	mux.HandleFunc("GET /api/contact", jsonHandler(contact))
	mux.HandleFunc("GET /api/cv", downloadCV)
	mux.HandleFunc("GET /api/health", jsonHandler(map[string]string{"status": "ok"}))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := ":" + port
	log.Printf("Portfolio API listening on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, withCORS(mux)); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

// jsonHandler returns a handler that encodes the given value as JSON.
func jsonHandler(v any) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(v); err != nil {
			http.Error(w, "failed to encode response", http.StatusInternalServerError)
		}
	}
}

// downloadCV serves the CV file as a download. Place your CV at static/cv.pdf.
func downloadCV(w http.ResponseWriter, r *http.Request) {
	path := filepath.Join("static", "cv.pdf")
	if _, err := os.Stat(path); err != nil {
		http.Error(w, "CV not found. Add your CV at backend/static/cv.pdf", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="CV.pdf"`)
	w.Header().Set("Content-Type", "application/pdf")
	http.ServeFile(w, r, path)
}

// withCORS allows the Vue dev server (and any origin) to call the API.
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
