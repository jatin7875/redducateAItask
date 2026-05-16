package api

import (
	"net/http"
	"os"

	"auth-system/database"
	"auth-system/routes"
)

var app http.Handler

func init() {
	// Vercel's filesystem is read-only except for the /tmp folder.
	// We must force SQLite to create the database in /tmp so it doesn't crash on startup.
	os.Setenv("DB_NAME", "/tmp/auth.db")

	// Initialize the database and auto-migrate
	database.ConnectDB()

	// Initialize the Gin router
	r := routes.SetupRouter()

	// Gin engine satisfies the http.Handler interface
	app = r
}

// Handler is the Vercel serverless function entrypoint.
// Vercel routes all HTTP requests to this exported function.
func Handler(w http.ResponseWriter, r *http.Request) {
	app.ServeHTTP(w, r)
}
