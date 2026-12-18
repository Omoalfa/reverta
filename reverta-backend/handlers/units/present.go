package units

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/handlers/properties"
	"app/models"
	"app/policies"
)

// UnitView is a unit as it's offered for rent. Both sides of a deal see every unit in full.
type UnitView struct {
	models.Unit
	// Facilities are the unit's own, or the building's when it has none of its own.
	Facilities    []string              `json:"facilities"`
	OwnFacilities bool                  `json:"own_facilities"`
	Photos        []properties.FileLink `json:"photos"`
	Videos        []properties.FileLink `json:"videos"`
}

func Present(ctx context.Context, property models.Property, unit models.Unit) (UnitView, error) {
	view := UnitView{Unit: unit, Facilities: property.UnitFacilities.V}
	if unit.Facilities != nil {
		view.Facilities, view.OwnFacilities = unit.Facilities.V, true
	}
	if view.Facilities == nil {
		view.Facilities = []string{}
	}

	var err error
	if view.Photos, err = links(ctx, unit.Photos.V); err != nil {
		return view, err
	}
	view.Videos, err = links(ctx, unit.Videos.V)

	return view, err
}

func links(ctx context.Context, files []models.File) ([]properties.FileLink, error) {
	found := []properties.FileLink{}
	for _, file := range files {
		link, err := storage.Use("public").URL(ctx, file.Path())
		if err != nil {
			return found, err
		}
		found = append(found, properties.FileLink{File: file, URL: link})
	}

	return found, nil
}

// Managed finds the unit in the URL for its manager. Anyone else gets a 404.
func Managed(r *web.Request) (models.Unit, error) {
	unit, err := model.FromRoute[models.Unit](r, "unit")
	if err != nil {
		return unit, err
	}

	return unit, auth.Authorize(r, policies.ManageUnit(&unit))
}

// Respond answers with the unit as it now stands.
func Respond(r *web.Request, id int64, status int) *web.Response {
	unit, err := model.Query[models.Unit]().With("property").Find(r, id)
	if err != nil {
		return web.Fail(err)
	}
	property := *unit.Property
	unit.Property = nil
	view, err := Present(r, property, unit)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(view).WithStatus(status)
}
