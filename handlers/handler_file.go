package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	// "time"
	// "encoding/json"
	"log"
	"github.com/go-chi/chi"


)

func (cfg *ApiConfig) HandlerUpdateFile(w http.ResponseWriter, r *http.Request) {
	maxUploadSize := 100 << 20
	r.Body = http.MaxBytesReader(w, r.Body, int64(maxUploadSize))
	if err := r.ParseForm(); err != nil {
				respondWithError(w, http.StatusInternalServerError, "Parse the form data")
				return

	}
	filename := chi.URLParam(r, "file_name")
	userId := chi.URLParam(r, "user_id")

	if filename ==""{
			respondWithError(w, http.StatusInternalServerError, "Filename query parameter is required")
				return
	}
	uploadDir := "./uploads/" + userId
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
				return
	}

	destPath := filepath.Join(uploadDir, filename)
	destFile, err := os.Create(destPath)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create destination file" + err.Error())
				return
	}
	defer destFile.Close()
	if _, err := io.Copy(destFile, r.Body); err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
				return
	}
	respondWithJson(w, http.StatusOK, destPath)
}
