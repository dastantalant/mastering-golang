package book

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

type FileType string

const (
	FileTypeUnknown FileType = ""
	FileTypePDF     FileType = "pdf"
	FileTypeDJVU    FileType = "djvu"
	FileTypeFB2     FileType = "fb2"
	FileTypeMOBI    FileType = "mobi"
	FileTypeEPUB    FileType = "epub"
)

func AllFileTypes() []FileType {
	return []FileType{
		FileTypePDF, FileTypeDJVU, FileTypeFB2, FileTypeMOBI, FileTypeEPUB,
	}
}

func (t FileType) IsValid() bool {
	switch t {
	case FileTypePDF, FileTypeDJVU, FileTypeFB2, FileTypeMOBI, FileTypeEPUB:
		return true
	}
	return false
}

func (t FileType) String() string {
	return string(t)
}

func ParseFileType(s string) (FileType, error) {
	t := FileType(strings.ToLower(strings.TrimSpace(s)))
	if t.IsValid() {
		return t, nil
	}
	return FileTypeUnknown, fmt.Errorf("unsupported file type: %q", s)
}

func (t *FileType) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	parsed, err := ParseFileType(s)
	if err != nil {
		return err
	}
	*t = parsed
	return nil
}

func (t FileType) Value() (driver.Value, error) {
	if !t.IsValid() && t != FileTypeUnknown {
		return nil, fmt.Errorf("cannot save invalid file type: %q", t)
	}
	return string(t), nil
}

func (t *FileType) Scan(value interface{}) error {
	if value == nil {
		*t = FileTypeUnknown
		return nil
	}

	s, ok := value.(string)
	if !ok {
		b, ok := value.([]byte)
		if !ok {
			return fmt.Errorf("failed to scan FileType: expected string or []byte, got %T", value)
		}
		s = string(b)
	}

	parsed, err := ParseFileType(s)
	if err != nil {
		return err
	}
	*t = parsed
	return nil
}

type M map[FileType]interface{}
