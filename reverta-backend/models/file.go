package models

import (
	"encoding/json"
	"time"

	"go.laravel.com/db"
)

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

// FileAppended is a SQL expression that adds file to the end of a jsonb file list column. Appending in SQL
// means two uploads at once can't overwrite each other's entry.
func FileAppended(column string, file File) (any, error) {
	encoded, err := json.Marshal([]File{file})
	if err != nil {
		return nil, err
	}

	return db.Raw(column+" || ?::jsonb", string(encoded)), nil
}

// FileRemoved is a SQL expression that drops the file with key from a jsonb file list column.
func FileRemoved(column, key string) any {
	return db.Raw("coalesce((select jsonb_agg(f) from jsonb_array_elements("+column+") f where f->>'key' <> ?), '[]'::jsonb)", key)
}

// FindFile returns the file with key, if the list has one.
func FindFile(files []File, key string) (File, bool) {
	for _, f := range files {
		if f.Key == key {
			return f, true
		}
	}

	return File{}, false
}
