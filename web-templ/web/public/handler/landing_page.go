package handler

import (
	"net/http"

	"example.com/web/public/pages"
)

func LandingPage(w http.ResponseWriter, r *http.Request) {
	err := pages.LandingPage().Render(r.Context(), w)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
