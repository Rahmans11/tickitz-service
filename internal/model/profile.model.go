package model

type Profile struct {
	UserId       int     `db:"id"`
	FirstName    *string `db:"first_name"`
	LastName     *string `db:"last_name"`
	Email        string  `db:"email"`
	PhoneNumber  *string `db:"phone_number"`
	ProfilePhoto *string `db:"profile_photo"`
	PointUser    *int    `db:"point_user"`
}
