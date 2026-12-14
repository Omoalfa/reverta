package models

import "time"

// File is an upload attached to its parent record in a jsonb list (property photos and documents,
// milestone evidence, deal documents). Its storage path is derived from Key rather than stored, so the
// record holds nothing that would reveal where a private file lives...
type File struct {
	Key          string    `json:"key"`
	Type         string    `json:"type,omitempty"`
	OriginalName string    `json:"original_name"`
	Mime         string    `json:"mime"`
	Size         int64     `json:"size"`
	UploadedAt   time.Time `json:"uploaded_at"`
}

func (f File) Path() string {
	return "uploads/" + f.Key
}
