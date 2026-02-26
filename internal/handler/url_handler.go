package handler

import (
    "encoding/json"
    "net/http"

    "github.com/DappCoderr/url-shortener/internal/service"
)

type URLHandler struct {
    svc *service.URLService
}

func NewURLHandler(svc *service.URLService) *URLHandler {
    return &URLHandler{svc: svc}
}

type shortenRequest struct {
    OriginalURL string `json:"original_url"`
}

type shortenResponse struct {
    ShortCode string `json:"short_code"`
}

func (h *URLHandler) Shorten(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }

    var req shortenRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid request body", http.StatusBadRequest)
        return
    }

    if req.OriginalURL == "" {
        http.Error(w, "original_url is required", http.StatusBadRequest)
        return
    }

    short, err := h.svc.CreateShortURL(r.Context(), req.OriginalURL)
    if err != nil {
        http.Error(w, "unable to create short url", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    _ = json.NewEncoder(w).Encode(shortenResponse{ShortCode: short})
}
