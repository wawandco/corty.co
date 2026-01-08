package opener

import (
	"cortyco/internal/system/models"
	"net/http"

	"github.com/gofrs/uuid/v5"
)

func OpenURL(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if code == "" {
		http.Error(w, "missing query parameter 'code'", http.StatusBadRequest)
		return
	}

	urls := r.Context().Value("urls").(interface {
		FindByCode(code string) (models.URL, error)
	})

	url, err := urls.FindByCode(code)
	if err != nil {
		http.Error(w, "error retrieving URL", http.StatusInternalServerError)
		return
	}

	if url.ID == uuid.Nil {
		http.Error(w, "URL not found", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, url.Original, http.StatusFound)
}
