package main

import (
	"fmt"
)

func main() {
	fmt.Println("hello world")
	dir := "C:\\Users\\dastan\\Desktop\\test_library\\00_00_pop"

}

//package main
//
//import (
//	"flag"
//	"fmt"
//	"kitep/internal/util"
//	"log"
//	"path/filepath"
//)
//
//func main() {
//	//top_fields := set.New(
//	//	'title', 'author', 'year', 'pages', 'language', 'publisher', 'category', 'keywords',
//	//	'edition', 'isbn', 'volume', 'volume-name', 'series'
//	//)
//	//
//	//all_fields := [
//	//'title', 'author', 'year', 'pages', 'language', 'publisher', 'category', 'keywords',
//	//'edition', 'isbn', 'volume', 'volume-name', 'series', 'size_mb',
//	//'fileName', 'type', 'path', 'reviewed', 'write_protected'
//	//]
//	//
//	//valid_extensions = ['pdf', 'djvu', 'epub', 'fb2', 'mobi']
//	// Флаги для CLI
//	dir := flag.String("dir", ".", "директория для сканирования/переименования (по умолчанию текущая)")
//	mode := flag.String("mode", "scan", "режим: scan (сканировать и сохранить метаданные), rename (переименовать на основе метаданных), rollback (откатить переименования)")
//	prefix := flag.String("prefix", "new_", "префикс для переименования (только в режиме rename)")
//	dryRun := flag.Bool("dry", false, "показать действия без выполнения (dry-run)")
//	metadataFile := flag.String("meta", "metadata.json", "имя файла с метаданными")
//
//	flag.Parse()
//
//	absDir, err := filepath.Abs(*dir)
//	if err != nil {
//		log.Fatalf("Ошибка пути: %v", err)
//	}
//
//	metaPath := filepath.Join(absDir, *metadataFile)
//
//	// Создаём объекты
//	manager := NewMetadataManager(metaPath)
//	scanner := NewDirectoryScanner()
//	renamer := NewFileRenamer(manager, &PrefixRenameRule{Prefix: *prefix}) // Можно заменить на другое правило
//
//	switch *mode {
//	case "scan":
//		meta, err := scanner.Scan(absDir)
//		if err != nil {
//			log.Fatalf("Ошибка сканирования: %v", err)
//		}
//		if err := manager.Save(meta); err != nil {
//			log.Fatalf("Ошибка сохранения: %v", err)
//		}
//		fmt.Printf("Метаданные сохранены в %s\n", metaPath)
//
//	case "rename":
//		meta, err := manager.Load()
//		if err != nil {
//			log.Fatalf("Ошибка загрузки: %v", err)
//		}
//		if err := renamer.Rename(meta, *dryRun); err != nil {
//			log.Fatalf("Ошибка переименования: %v", err)
//		}
//		if !*dryRun {
//			if err := manager.Save(meta); err != nil {
//				log.Fatalf("Ошибка обновления: %v", err)
//			}
//		}
//		fmt.Println("Переименование завершено")
//
//	case "rollback":
//		meta, err := manager.Load()
//		if err != nil {
//			log.Fatalf("Ошибка загрузки: %v", err)
//		}
//		if err := renamer.Rollback(meta, *dryRun); err != nil {
//			log.Fatalf("Ошибка отката: %v", err)
//		}
//		fmt.Println("Откат завершён")
//
//	default:
//		log.Fatalf("Неизвестный режим: %s. Доступны: scan, rename, rollback", *mode)
//	}
//}
