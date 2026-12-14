package properties

import (
	"time"

	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

// DocumentLinkLifetime is how long a signed link to a title document works.
const DocumentLinkLifetime = 15 * time.Minute

type FileLink struct {
	models.File
	URL string `json:"url"`
}

// PropertyView is a property with links to its files. Title documents go only to the owner and admins;
// developers rely on the verified badge rather than reading the documents.
type PropertyView struct {
	models.Property
	Photos    []FileLink `json:"photos"`
	Documents []FileLink `json:"documents,omitempty"`
}

func Present(r *web.Request, property models.Property) (PropertyView, error) {
	view := PropertyView{Property: property, Photos: []FileLink{}}

	for _, photo := range property.Photos.V {
		link, err := storage.Use("public").URL(r, photo.Path())
		if err != nil {
			return view, err
		}
		view.Photos = append(view.Photos, FileLink{File: photo, URL: link})
	}

	if user := models.CurrentUser(r); user.ID != property.OwnerID && user.Role != models.Admin {
		return view, nil
	}

	view.Documents = []FileLink{}
	for _, document := range property.Documents.V {
		link, err := storage.Use("local").TemporaryURL(r, document.Path(), DocumentLinkLifetime)
		if err != nil {
			return view, err
		}
		view.Documents = append(view.Documents, FileLink{File: document, URL: link})
	}

	return view, nil
}
