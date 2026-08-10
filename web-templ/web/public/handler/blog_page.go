package handler

import (
	"net/http"

	"example.com/web/public/data"
	"example.com/web/public/pages"
)

func BlogPage(w http.ResponseWriter, r *http.Request) {
	err := pages.BlogPage(data.Articles).Render(r.Context(), w)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
