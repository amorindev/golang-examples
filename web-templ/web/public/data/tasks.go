package data

import "example.com/web/public/domain"

var Tasks = []*domain.Task{
	{
		ID:          "1",
		Text:        "first task",
		IsCompleted: true,
	},
	{
		ID:          "2",
		Text:        "second article",
		IsCompleted: false,
	},
	{
		ID:          "3",
		Text:        "third article",
		IsCompleted: true,
	},
}
