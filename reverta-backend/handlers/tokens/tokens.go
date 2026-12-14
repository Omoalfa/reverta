package tokens

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Login struct {
	Email      string `json:"email" transform:"lowercase"`
	Password   string `json:"password"`
	DeviceName string `json:"device_name"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
		rule.Field(&f.DeviceName, rule.Max(100)),
	)
}

// Store logs a landowner or developer in and returns a new token for their device.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	// Admins sign in to the admin area only. They get the same answer as a wrong password, so the portal
	// doesn't reveal which emails belong to admins.
	if user == nil || user.Role == models.Admin {
		var invalid validation.Errors
		invalid.Add("email", "These credentials do not match our records.")

		return web.InvalidErrors(invalid)
	}

	token, err := actions.IssueToken(r, user, actions.DeviceName(form.DeviceName))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"token": token, "user": user})
}

// Destroy logs out this device only; the user's other devices stay signed in.
func Destroy(r *web.Request) *web.Response {
	if err := actions.RevokeToken(r, r.BearerToken()); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
