package handler
import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"tomagotchi/internal/service"
)

type PetHandler struct {
	service *service.PetService
}

func NewPetHandler(s *service.PetService) *PetHandler {
	return &PetHandler{service: s}
}

func (h *PetHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/pet", h.GetPet)
	mux.HandleFunc("/pet/action", h.Action)
	mux.HandleFunc("/pet/photo", h.UploadPhoto)
}

func (h *PetHandler) GetPet(w http.ResponseWriter, r *http.Request) {
	p, err :=h.service.GetPet(r.Context(), 1)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, p)
}
func (h *PetHandler) Action(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actionType := r.URL.Query().Get("type")
	p, err := h.service.PerformAction(r.Context(),1,actionType)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, p)
}
func (h *PetHandler) UploadPhoto(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return 
	}
	file, _, err := r.FormFile("photo")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()
	os.MkdirAll("./uploads", os.ModePerm)
	dst, err := os.Create("./uploads/pet1.jpg")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer dst.Close()
	if _, err := io.Copy(dst, file); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	p, err := h.service.SetPhoto(r.Context(), 1, "/uploads/pet_1.jpg")
	if err != nil {
		http.Error(w, err.Error(),http.StatusInternalServerError)
	}
	respondJSON(w,p)
}
func respondJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}