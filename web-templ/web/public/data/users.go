package data

import "example.com/web/public/domain"

// test with empty values or pointers in the fields
// remember using pointers in is fields is optional
var User = &domain.User{
	Name:     "Fernando", // ""
	Email:    "jhon@test.com",
	Avatar:   "https://plus.unsplash.com/premium_photo-1689568126014-06fea9d5d341?q=80&w=870&auto=format&fit=crop&ixlib=rb-4.1.0&ixid=M3wxMjA3fDB8MHxwaG90by1wYWdlfHx8fGVufDB8fHx8fA%3D%3D",
	LastName: "Doe",
	IsActive: true,
}
