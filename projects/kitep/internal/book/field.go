package book

import (
	"fmt"
	"strings"
)

type Field string

const (
	FieldTitle       Field = "title"
	FieldAuthor      Field = "author"
	FieldYear        Field = "year"
	FieldPages       Field = "pages"
	FieldLanguage    Field = "language"
	FieldPublished   Field = "published"
	FieldCategory    Field = "category"
	FieldKeywords    Field = "keywords"
	FieldEdition     Field = "edition"
	FieldISBN        Field = "isbn"
	FieldVolume      Field = "volume"
	FieldVolumeName  Field = "volume_name"
	FieldSeries      Field = "series"
	FieldSize        Field = "size"
	FieldFileName    Field = "filename"
	FieldPath        Field = "path"
	FieldDescription Field = "description"
	FieldCreated     Field = "created"
)

func AllFields() []Field {
	return []Field{
		FieldTitle, FieldAuthor, FieldYear, FieldPages, FieldLanguage,
		FieldPublished, FieldCategory, FieldKeywords, FieldEdition,
		FieldISBN, FieldVolume, FieldVolumeName, FieldSeries, FieldSize,
		FieldFileName, FieldPath, FieldDescription, FieldCreated,
	}
}

func (f Field) IsValid() bool {
	switch f {
	case FieldTitle, FieldAuthor, FieldYear, FieldPages, FieldLanguage,
		FieldPublished, FieldCategory, FieldKeywords, FieldEdition,
		FieldISBN, FieldVolume, FieldVolumeName, FieldSeries, FieldSize,
		FieldFileName, FieldPath, FieldDescription, FieldCreated:
		return true
	}
	return false
}

func (f Field) String() string {
	return string(f)
}

func ParseField(s string) (Field, error) {
	f := Field(strings.ToLower(strings.TrimSpace(s)))
	if f.IsValid() {
		return f, nil
	}
	return "", fmt.Errorf("invalid field: %q", s)
}

type M map[Field]interface{}
