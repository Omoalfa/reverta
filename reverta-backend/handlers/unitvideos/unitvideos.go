package unitvideos

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/units"
	"app/models"
)

const maxVideos = 3

type AddVideo struct {
	Video *web.Upload `json:"video"`
}

func (f *AddVideo) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Video, rule.Required, rule.Mimes("mp4", "mov", "webm"), rule.Max(102400)))
}

func Store(r *web.Request) *web.Response {
	unit, err := units.Managed(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[AddVideo]()
	if err != nil {
		return web.Fail(err)
	}

	return units.AddFile(r, unit, "videos", "video", form.Video, maxVideos)
}

func Destroy(r *web.Request) *web.Response {
	return units.RemoveFile(r, "videos", func(unit models.Unit) []models.File { return unit.Videos.V })
}
