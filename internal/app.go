// Package internal integrates the app and loads general settings.
package internal

import (
	"cmp"
	"net/http"
	"os"

	"cortyco/internal/opener"
	"cortyco/internal/shortener"
	"cortyco/internal/system/assets"
	"cortyco/internal/system/services"

	"github.com/leapkit/core/db"
	"go.leapkit.dev/core/server"
)

var (
	// Server configuration variables loaded from
	host          = cmp.Or(os.Getenv("HOST"), "0.0.0.0")
	port          = cmp.Or(os.Getenv("PORT"), "3000")
	sessionSecret = cmp.Or(os.Getenv("SESSION_SECRET"), "d720c059-9664-4980-8169-1158e167ae57")
	sessionName   = cmp.Or(os.Getenv("SESSION_NAME"), "leapkit_session")

	// DatabaseURL to connect and interact with our database instance.
	DatabaseURL = cmp.Or(os.Getenv("DATABASE_URL"), "database.db")

	// DB is the database connection builder function
	// that will be used by the application based on the driver and
	// connection string.
	DB = db.ConnectionFn(DatabaseURL, db.WithDriver("sqlite3"))
)

// New creates the http handler using the Leapkit server package
// and returns it with the address it is listening on.
func New() (http.Handler, string) {
	// Creating a new server instance with the host and port
	// variables read from the environment or default values.
	r := server.New(
		server.WithHost(host),
		server.WithPort(port),
		server.WithSession(sessionSecret, sessionName),

		// Mounting the assets folder in the /assets URL path
		server.WithAssets(assets.Files, "/internal/system/assets"),
	)

	r.Use(server.InCtxMiddleware("urls", services.NewURLService(DB)))

	// Defining the routes in the application.
	r.HandleFunc("GET /{$}", shortener.Index)
	r.HandleFunc("POST /short", shortener.ShortURL)
	r.HandleFunc("GET /{code}", opener.OpenURL)
	r.HandleFunc("GET /qr/{code}", shortener.GenerateQRCode)

	r.Folder(assets.Manager.HandlerPattern(), assets.Manager)
	return r.Handler(), r.Addr()
}
