package handler

import (
	"net/http"

	"example.com/web/public/data"
	"example.com/web/public/pages"
)

func HomePage(w http.ResponseWriter, r *http.Request) {
	err := pages.HomePage(data.Tasks, data.User).Render(r.Context(), w)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
