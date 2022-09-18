package handler

import (
	"encoding/json"
	"errors"
	"habit-tracker/internal/models"
	"habit-tracker/internal/service"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type HabitHandler struct {
	habitService *service.HabitService
}

func NewHabitHandler(habitService *service.HabitService) *HabitHandler {
	return &HabitHandler{
		habitService: habitService,
	}
}

type CreateHabitRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type UpdateHabitRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (h *HabitHandler) CreateHabit(w http.ResponseWriter, r *http.Request) {
	var req CreateHabitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	habit, err := h.habitService.CreateHabit(req.Name, req.Description)
	if err != nil {
		if errors.Is(err, models.ErrEmptyHabitName) {
			http.Error(w, err.Error(), http.StatusBadRequest)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(habit)
}

func (h *HabitHandler) GetHabit(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid habit ID", http.StatusBadRequest)
		return
	}

	habit, err := h.habitService.GetHabit(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if habit == nil {
		http.Error(w, "Habit not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(habit)
}

func (h *HabitHandler) GetAllHabits(w http.ResponseWriter, r *http.Request) {
	habits, err := h.habitService.GetAllHabits()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(habits)
}

func (h *HabitHandler) UpdateHabit(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid habit ID", http.StatusBadRequest)
		return
	}

	var req UpdateHabitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	habit, err := h.habitService.UpdateHabit(id, req.Name, req.Description)
	if err != nil {
		if errors.Is(err, models.ErrHabitNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else if errors.Is(err, models.ErrInvalidHabitID) || errors.Is(err, models.ErrEmptyHabitName) {
			http.Error(w, err.Error(), http.StatusBadRequest)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(habit)
}

func (h *HabitHandler) DeleteHabit(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid habit ID", http.StatusBadRequest)
		return
	}

	err = h.habitService.DeleteHabit(id)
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

	w.WriteHeader(http.StatusNoContent)
}