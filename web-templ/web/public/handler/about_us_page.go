package handler

import (
	"net/http"

	"example.com/web/public/pages"
)

func AboutUsPage(w http.ResponseWriter, r *http.Request) {
	err := pages.AboutUsPage().Render(r.Context(), w)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
