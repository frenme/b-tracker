make run

A habit tracker API on port 8080. Habits live in a SQLite file, habits.db by default. Set PORT or DB_PATH to change either.

Create a habit with POST /api/v1/habits, check in with POST /api/v1/habits/{id}/checkin, and read GET /api/v1/habits/{id}/entries and /stats. GET /health tells you it is up. test_api.sh runs through the whole flow with curl and jq.
