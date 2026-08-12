package tool

type Scanner struct{}

//import (
//	"kitep/internal/domain"
//	"log"
//	"os"
//	"path/filepath"
//)
//
//type DirectoryScanner struct{}
//
//func NewDirectoryScanner() *DirectoryScanner {
//	return &DirectoryScanner{}
//}
//
//func (s *DirectoryScanner) Scan(dir string) (domain.Metadata, error) {
//	var meta domain.Metadata
//	manager := domain.NewMetadataManager("")
//	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
//		if err != nil {
//			return err
//		}
//		if d.IsDir() {
//			return nil
//		}
//		if d.Name() == "_metadata.json" {
//			return nil
//		}
//		info, err := d.Info()
//		if err != nil {
//			log.Printf("error for %s: %v", path, err)
//			return nil
//		}
//		hash, err := manager.ComputeHash(path)
//		if err != nil {
//			log.Printf("error hashcode %s: %v", path, err)
//			return nil
//		}
//		meta = append(meta, domain.FileMeta{
//			OriginalPath: path,
//			CurrentPath:  path,
//			Name:         d.Name(),
//			Extension:    filepath.Ext(d.Name()),
//			Size:         info.Size(),
//			ModTime:      info.ModTime(),
//			Hash:         hash,
//		})
//		return nil
//	})
//	return meta, err
//}
