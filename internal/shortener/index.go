package shortener

import (
	"net/http"

	"go.leapkit.dev/core/server"
)

func Index(w http.ResponseWriter, r *http.Request) {
	l := layout{
		Title:       "Corty.co",
		Description: "Corty.co is a simple URL Shortener built with Go.",
		Yield:       indexEl(),
	}.New()

	if err := l.Render(w); err != nil {
		server.Errorf(w, http.StatusInternalServerError, "error rendering layour %w", err)
		return
	}
}
