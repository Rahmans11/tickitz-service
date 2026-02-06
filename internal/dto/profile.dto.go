package dto

import "mime/multipart"

type ProfileParam struct {
	Id   int    `uri:"id"`
	Slug string `uri:"slug"`
}

type Profile struct {
	UserId       int     `json:"id"`
	FirstName    *string `json:"first_name"`
	LastName     *string `json:"last_name"`
	Email        string  `json:"email"`
	PhoneNumber  *string `json:"phone_number"`
	ProfilePhoto *string `json:"profile_photo"`
	PointUser    *int    `json:"point_user"`
}

type EditProfile struct {
	FirstName    *string               `form:"first_name"`
	LastName     *string               `form:"last_name"`
	PhoneNumber  *string               `form:"phone_number"`
	ProfilePhoto *multipart.FileHeader `form:"profile_photo"`
}

type ChangePassword struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}
