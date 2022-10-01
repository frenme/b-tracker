package handler

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(habitHandler *HabitHandler) *chi.Mux {
	r := chi.NewRouter()

	r.Use(LoggingMiddleware)
	r.Use(CORSMiddleware)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)

	r.Get("/health", HealthHandler)

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/habits", func(r chi.Router) {
			r.Post("/", habitHandler.CreateHabit)
			r.Get("/", habitHandler.GetAllHabits)
			
			r.Route("/{id}", func(r chi.Router) {
				r.Get("/", habitHandler.GetHabit)
				r.Put("/", habitHandler.UpdateHabit)
				r.Delete("/", habitHandler.DeleteHabit)
				
				r.Post("/checkin", habitHandler.CheckInHabit)
				r.Get("/entries", habitHandler.GetHabitEntries)
				r.Get("/stats", habitHandler.GetHabitStats)
			})
		})
	})

	return r
}