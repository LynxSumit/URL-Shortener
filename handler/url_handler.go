package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/LynxSumit/Clipr/service"
	"github.com/LynxSumit/Clipr/utils"
)

type ShortenRequest struct {
	LongURL string `json:"long_url"`
}

type URLHandler struct {
	service *service.URLService
}

func NewURLHandler(r *service.URLService) *URLHandler {
	return &URLHandler{r}
}

func (h *URLHandler) HandleShortenURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	defer r.Body.Close()

	var req ShortenRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	code, err := h.service.Shorten(req.LongURL)
	if err != nil {
		http.Error(w, "Invalid URL: "+err.Error(), http.StatusBadRequest)
		return
	}

	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}

	shortURL := scheme + "://" + r.Host + "/" + code

	response := map[string]string{
		"short_url": shortURL,
		"message":   "Clipped successfully",
	}

	utils.WriteJSON(w, http.StatusOK, response)

}

func (h *URLHandler) HandleClipRedirect(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		http.NotFound(w, r)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Invalid Method", http.StatusMethodNotAllowed)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/")
	if id == "" {
		http.Error(w, "Missing id", http.StatusBadRequest)
		return
	}

	url, err := h.service.Get(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	http.Redirect(w, r, url, http.StatusFound)
}
