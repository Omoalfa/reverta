package registrations

import (
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type SignUp struct {
	Name       string      `json:"name"`
	Email      string      `json:"email" transform:"lowercase"`
	Phone      string      `json:"phone"`
	Role       models.Role `json:"role"`
	Password   string      `json:"password"`
	DeviceName string      `json:"device_name"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Phone, rule.Required, rule.Regex(`^\+?[0-9]{10,15}$`)),
		// Admins are seeded, never signed up.
		rule.Field(&f.Role, rule.Required, rule.In(models.Landowner, models.Developer)),
		rule.Field(&f.Password, rule.Required, rule.Password, hash.Password),
		rule.Field(&f.DeviceName, rule.Max(100)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Phone: form.Phone, Role: form.Role, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	token, err := actions.IssueToken(r, &user, actions.DeviceName(form.DeviceName))
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{"token": token, "user": user})
}
