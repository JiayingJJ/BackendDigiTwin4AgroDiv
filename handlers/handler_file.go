package handlers

import (
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	// "time"
	"encoding/json"
	"github.com/go-chi/chi"
)

// HandlerUpdateFile godoc
// @Summary Upload file
// @Description Upload a file
// @Tags api
// @Accept json
// @Produce      json
// @Param upload body object true "Upload Daten" SchemaExmaple({})
// @Success      200 "/uploads/userId/filename"
// @Failure      500 "Upload failed"
// @Router       /api/upload/{user_id}/{file_name} [post]
func (cfg *ApiConfig) HandlerUpdateFile(w http.ResponseWriter, r *http.Request) {
	maxUploadSize := 100 << 20
	r.Body = http.MaxBytesReader(w, r.Body, int64(maxUploadSize))
	if err := r.ParseForm(); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Parse the form data")
		return

	}
	filename := chi.URLParam(r, "file_name")
	userId := chi.URLParam(r, "user_id")

	if filename == "" {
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
		respondWithError(w, http.StatusInternalServerError, "Failed to create destination file"+err.Error())
		return
	}
	defer destFile.Close()
	if _, err := io.Copy(destFile, r.Body); err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	log.Printf("destPath: %s", destPath)
	respondWithJson(w, http.StatusOK, destPath)
}
// HandlerGetFile godoc
// @Summary Download file
// @Description Download a file
// @Tags api
// @Accept json
// @Produce      json
// @Param upload body object true "Upload Daten" SchemaExmaple({"filename": "xxx"})
// @Success      200 
// @Failure      500 
// @Router       /api/download [post]
func (cfg *ApiConfig) HandlerGetFile(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		FileName string `json:"file_name"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	errDecoder := decoder.Decode(&params)
	if errDecoder != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters")
		return
	}
	log.Printf("params.FileName: %s", params.FileName)
	w.Header().Set("Content-Type", "application/json")

	directory := filepath.Join("", params.FileName)
	log.Printf("directory: %s", directory)

	_, err := os.Open(directory)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode("Unable to open file ")
		return
	}

	w.Header().Set("Content-Disposition", "attachment; filename="+filepath.Base(directory))
	w.Header().Set("Content-Type", "application/octet-stream") // Set binary stream type

	http.ServeFile(w, r, directory)
	return
}