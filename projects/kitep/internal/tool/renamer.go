package tool

type Renamer struct{}

//import (
//	"fmt"
//	"kitep/internal/domain"
//	"log"
//	"os"
//	"path/filepath"
//)
//
//// Renamer — интерфейс для правил переименования
//type Renamer interface {
//	NewName(meta *domain.FileMeta, index int) string
//}
//
//// PrefixRenameRule — пример реализации: добавление префикса
//type PrefixRenameRule struct {
//	Prefix string
//}
//
//// NewName — метод интерфейса
//func (r *PrefixRenameRule) NewName(meta *domain.FileMeta, index int) string {
//	return r.Prefix + meta.Name
//	// Пример расширения: return fmt.Sprintf("%s_%d%s", r.Prefix, index, meta.Extension)
//}
//
//// FileRenamer — объект для переименования файлов
//type FileRenamer struct {
//	Manager *domain.MetadataManager
//	Rule    Renamer
//}
//
//// NewFileRenamer — конструктор
//func NewFileRenamer(manager *domain.MetadataManager, rule Renamer) *FileRenamer {
//	return &FileRenamer{Manager: manager, Rule: rule}
//}
//
//// Rename — переименовывает файлы
//func (fr *FileRenamer) Rename(meta domain.Metadata, dryRun bool) error {
//	for i := range meta {
//		oldPath := meta[i].CurrentPath
//		dir := filepath.Dir(oldPath)
//		newName := fr.Rule.NewName(&meta[i], i)
//		newPath := filepath.Join(dir, newName)
//
//		if oldPath == newPath {
//			continue
//		}
//
//		fmt.Printf("Переименовываю: %s → %s\n", oldPath, newPath)
//
//		if !dryRun {
//			if err := os.Rename(oldPath, newPath); err != nil {
//				log.Printf("Ошибка: %v", err)
//				return err
//			}
//			meta[i].CurrentPath = newPath
//		}
//	}
//	return nil
//}
//
//// Rollback — откатывает переименования
//func (fr *FileRenamer) Rollback(meta domain.Metadata, dryRun bool) error {
//	for i := range meta {
//		if meta[i].CurrentPath == meta[i].OriginalPath {
//			continue
//		}
//
//		fmt.Printf("Откат: %s → %s\n", meta[i].CurrentPath, meta[i].OriginalPath)
//
//		if !dryRun {
//			if err := os.Rename(meta[i].CurrentPath, meta[i].OriginalPath); err != nil {
//				log.Printf("Ошибка: %v", err)
//				return err
//			}
//			meta[i].CurrentPath = meta[i].OriginalPath
//		}
//	}
//	return nil
//}
