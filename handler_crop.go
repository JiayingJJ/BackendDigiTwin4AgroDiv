package main
import (
	"log"
	"net/http"
	"github.com/go-chi/chi"
)
func (cfg *apiConfig) handlerGetAllCropData(w http.ResponseWriter, r *http.Request) {

	crops_data, err := cfg.DB.GetAllCropData(r.Context())
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get crops_data")
		return
	}
	respondWithJson(w, http.StatusOK, crops_data)
}
func (cfg *apiConfig) handlerGetCropDataWithLabel(w http.ResponseWriter, r *http.Request) {
	label := chi.URLParam(r, "label")
    
    if label == "" {
        respondWithError(w, http.StatusBadRequest, "Label is required")
        return
    }
	crops_data, err := cfg.DB.GetCropWithLabel(r.Context(), label)
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't get crops_data")
		return
	}
	respondWithJson(w, http.StatusOK, crops_data)
}