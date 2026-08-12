package domain

type Metadata struct{}

//import (
//	"crypto/sha256"
//	"encoding/hex"
//	"encoding/json"
//	"io"
//	"os"
//	"time"
//)
//
//type FileMeta struct {
//	OriginalPath string    `json:"original_path"`
//	CurrentPath  string    `json:"current_path"`
//	Name         string    `json:"name"`
//	Extension    string    `json:"extension"`
//	Size         int64     `json:"size"`
//	ModTime      time.Time `json:"mod_time"`
//	Hash         string    `json:"hash"`
//}
//
//type Metadata []FileMeta
//
//type MetadataManager struct {
//	Path string
//}
//
//func NewMetadataManager(path string) *MetadataManager {
//	return &MetadataManager{Path: path}
//}
//
//func (m *MetadataManager) Save(meta Metadata) error {
//	data, err := json.MarshalIndent(meta, "", "  ")
//	if err != nil {
//		return err
//	}
//	return os.WriteFile(m.Path, data, 0644)
//}
//
//func (m *MetadataManager) Load() (Metadata, error) {
//	data, err := os.ReadFile(m.Path)
//	if err != nil {
//		return nil, err
//	}
//	var meta Metadata
//	if err := json.Unmarshal(data, &meta); err != nil {
//		return nil, err
//	}
//	return meta, nil
//}
//
//func (m *MetadataManager) ComputeHash(path string) (string, error) {
//	f, err := os.Open(path)
//	if err != nil {
//		return "", err
//	}
//	defer f.Close()
//
//	h := sha256.New()
//	if _, err := io.Copy(h, f); err != nil {
//		return "", err
//	}
//	return hex.EncodeToString(h.Sum(nil)), nil
//}
