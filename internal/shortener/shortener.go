package shortener

import (
	"cmp"
	"cortyco/internal/system/models"
	"crypto/sha256"
	"net/http"
	"net/url"
	"os"

	"go.leapkit.dev/core/server"
	_ "go.leapkit.dev/core/tools/envload" // Load environment variables
	"maragu.dev/gomponents"
)

var (
	base62  = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	baseURL = cmp.Or(os.Getenv("BASE_PATH"), "http://localhost:3000/")
)

func ShortURL(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		server.Errorf(w, http.StatusBadRequest, "failed to parse form: %w", err)
		return
	}

	url := r.FormValue("long-url")
	if url == "" {
		w.Header().Set("HX-Retarget", "#error-message")
		el := resultElErr("URL can not be empty")
		el.Render(w)

		return
	}

	if !isValidURL(url) {
		w.Header().Set("HX-Retarget", "#error-message")
		el := resultElErr("Please enter a valid URL (e.g., https://example.com)")
		el.Render(w)

		return
	}

	urls := r.Context().Value("urls").(interface {
		Save(url *models.URL) error
	})

	newURL := models.URL{
		Original: url,
		Shorten:  shorten(url),
	}

	err := urls.Save(&newURL)
	if err != nil {
		server.Errorf(w, http.StatusInternalServerError, "failed to save url: %v", err)
		return
	}

	err = gomponents.Group{
		resultEl(newURL),
		resultElErr(""),
	}.Render(w)

	if err != nil {
		server.Errorf(w, http.StatusInternalServerError, "failed to render new question modal: %v", err)
		return
	}
}

func shorten(url string) string {
	hash := sha256.Sum256([]byte(url))

	var n uint64
	for i := range 8 {
		n = (n << 8) | uint64(hash[i])
	}

	result := make([]byte, 4)
	for i := range 4 {
		result[i] = base62[n%62]
		n /= 62
	}

	return string(result)
}

func isValidURL(rawURL string) bool {
	u, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return false
	}

	if u.Scheme == "" || u.Host == "" {
		return false
	}

	return true
}
