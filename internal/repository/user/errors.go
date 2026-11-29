package user

// uniqueConstraints maps unique constraints of the users table to the duplicated field.
var uniqueConstraints = map[string]string{
	"uni_users_username": "Username",
	"uni_users_email":    "Email",
}
