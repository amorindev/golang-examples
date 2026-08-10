package data

import "example.com/web/public/domain"

var Articles = []*domain.Article{
	{
		ID:      "1",
		Title:   "first article",
		Content: "first article with content",
	},
	{
		ID:      "2",
		Title:   "second article",
		Content: "second article with content",
	},
}
