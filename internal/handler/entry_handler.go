package handler

import (
	"encoding/json"
	"errors"
	"habit-tracker/internal/models"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

type CheckInRequest struct {
	Date      string `json:"date"`
	Completed bool   `json:"completed"`
}

func (h *HabitHandler) CheckInHabit(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid habit ID", http.StatusBadRequest)
		return
	}

	var req CheckInRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	var date time.Time
	if req.Date == "" {
		date = time.Now()
	} else {
		date, err = time.Parse("2006-01-02", req.Date)
		if err != nil {
			http.Error(w, "Invalid date format. Use YYYY-MM-DD", http.StatusBadRequest)
			return
		}
	}

	entry, err := h.habitService.CheckInHabit(id, date, req.Completed)
	if err != nil {
		if errors.Is(err, models.ErrHabitNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else if errors.Is(err, models.ErrInvalidHabitID) {
			http.Error(w, err.Error(), http.StatusBadRequest)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entry)
}

func (h *HabitHandler) GetHabitEntries(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid habit ID", http.StatusBadRequest)
		return
	}

	entries, err := h.habitService.GetHabitEntries(id)
	if err != nil {
		if errors.Is(err, models.ErrHabitNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else if errors.Is(err, models.ErrInvalidHabitID) {
			http.Error(w, err.Error(), http.StatusBadRequest)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entries)
}

func (h *HabitHandler) GetHabitStats(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid habit ID", http.StatusBadRequest)
		return
	}

	stats, err := h.habitService.GetHabitStats(id)
	if err != nil {
		if errors.Is(err, models.ErrHabitNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else if errors.Is(err, models.ErrInvalidHabitID) {
			http.Error(w, err.Error(), http.StatusBadRequest)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}