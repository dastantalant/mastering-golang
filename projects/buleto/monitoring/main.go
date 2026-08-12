package main

import (
	"crypto/tls"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gorilla/websocket"
)

const WS_URL = "wss://buleto.com/ws"

// --- СТРУКТУРЫ (те же самые) ---
type ResultData struct {
	C  int     `json:"c"`
	V  float64 `json:"v"`
	DT string  `json:"dt"`
}
type GameData struct {
	ID int64       `json:"id"`
	RR *ResultData `json:"rr"`
}
type Message struct {
	Type string    `json:"type"`
	Data *GameData `json:"data"`
}

// --- CSV WRITER (тот же самый) ---
type DailyWriter struct {
	currentFile *os.File
	csvWriter   *csv.Writer
	currentDate string
}

func (dw *DailyWriter) Write(record []string) error {
	today := time.Now().Format("2006-01-02")
	if dw.currentDate != today {
		dw.rotateFile(today)
	}
	dw.csvWriter.Write(record)
	dw.csvWriter.Flush()
	return nil
}

func (dw *DailyWriter) rotateFile(date string) {
	if dw.currentFile != nil {
		dw.currentFile.Close()
	}
	filename := fmt.Sprintf("history_%s.csv", date)
	f, _ := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	dw.currentFile = f
	dw.csvWriter = csv.NewWriter(f)
	dw.currentDate = date
	stat, _ := f.Stat()
	if stat.Size() == 0 {
		dw.csvWriter.Write([]string{"RoundID", "Cell", "Value", "VictoryTime", "RecordedAt"})
		dw.csvWriter.Flush()
	}
}

func main() {
	writer := &DailyWriter{}
	var lastSavedID int64 = -1

	// --- НАСТРОЙКА DIALER (Ключевое отличие) ---
	// Создаем кастомный диалер
	dialer := websocket.DefaultDialer
	// 1. Отключаем проверку сертификатов (как бывает в простых тестах)
	dialer.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	// 2. Увеличиваем таймаут рукопожатия
	dialer.HandshakeTimeout = 10 * time.Second

	for {
		log.Println("Connecting...")

		// 3. Добавляем User-Agent, так как пустой UA часто блокируют
		headers := http.Header{}
		headers.Add("User-Agent", "Java-http-client/11.0.1") // Притворимся Java-клиентом, раз он работает

		c, _, err := dialer.Dial(WS_URL, headers)
		if err != nil {
			log.Printf("Connect error: %v. Retrying...", err)
			time.Sleep(5 * time.Second)
			continue
		}

		log.Println("Connected!")

		for {
			_, message, err := c.ReadMessage()
			if err != nil {
				log.Printf("Read error: %v", err)
				break
			}

			var msg Message
			// Игнорируем ошибки парсинга, чтобы не спамить в лог, если придет не JSON
			if json.Unmarshal(message, &msg) != nil {
				continue
			}

			if msg.Type == "round" && msg.Data != nil && msg.Data.RR != nil {
				if msg.Data.ID != lastSavedID {
					rr := msg.Data.RR
					valStr := strconv.FormatFloat(rr.V, 'f', -1, 64)

					record := []string{
						strconv.FormatInt(msg.Data.ID, 10),
						strconv.Itoa(rr.C),
						valStr,
						rr.DT,
						time.Now().Format("15:04:05"),
					}

					writer.Write(record)
					log.Printf("SAVED! ID: %d | Val: %s", msg.Data.ID, valStr)
					lastSavedID = msg.Data.ID
				}
			}
		}
		c.Close()
		time.Sleep(2 * time.Second)
	}
}
