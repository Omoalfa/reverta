package properties

import (
	"slices"
	"time"

	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

// DocumentLinkLifetime is how long a signed link to a private document works.
const DocumentLinkLifetime = 15 * time.Minute

type FileLink struct {
	models.File
	URL string `json:"url"`
}

// PropertyView is a property with links to its files. The street address, title documents and the reviewer's note go only to the
// owner and admins; developers learn which kinds of document were checked, not what they say.
type PropertyView struct {
	models.Property
	Address   *string    `json:"address,omitempty"`
	Photos    []FileLink `json:"photos"`
	Documents []FileLink `json:"documents,omitempty"`
	// DocumentTypes are the kinds of title document on file, each once.
	DocumentTypes []string `json:"document_types"`
	// MyProposal is the developer's own open proposal, on a single listing.
	MyProposal *models.Proposal `json:"my_proposal,omitempty"`
	// DealID is the deal the property is in, or in talks for, on the owner's own page.
	DealID int64 `json:"deal_id,omitzero"`
}

func Present(r *web.Request, property models.Property) (PropertyView, error) {
	view := PropertyView{Property: property, Photos: []FileLink{}, DocumentTypes: []string{}}

	for _, photo := range property.Photos.V {
		link, err := storage.Use("public").URL(r, photo.Path())
		if err != nil {
			return view, err
		}
		view.Photos = append(view.Photos, FileLink{File: photo, URL: link})
	}

	for _, document := range property.Documents.V {
		if !slices.Contains(view.DocumentTypes, document.Type) {
			view.DocumentTypes = append(view.DocumentTypes, document.Type)
		}
	}

	if user := models.CurrentUser(r); user.ID != property.OwnerID && user.Role != models.Admin {
		view.TitleNote = nil
		return view, nil
	}

	view.Address = property.Address
	links, err := DocumentLinks(r, property.Documents.V)
	view.Documents = links

	return view, err
}

// DocumentLinks gives private files signed links that work for a short while.
func DocumentLinks(r *web.Request, files []models.File) ([]FileLink, error) {
	links := []FileLink{}
	for _, file := range files {
		link, err := storage.Use("local").TemporaryURL(r, file.Path(), DocumentLinkLifetime)
		if err != nil {
			return links, err
		}
		links = append(links, FileLink{File: file, URL: link})
	}

	return links, nil
}
