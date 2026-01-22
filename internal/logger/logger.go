package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"sync"
	"time"
)

type LogWriter struct {
	base_path string
	last_date string
	mu        *sync.Mutex
	file      *os.File
}

func (writer *LogWriter) Write(p []byte) (n int, err error) {
	writer.mu.Lock()
	defer writer.mu.Unlock()

	current_date := time.Now().Format("2006-01-02")
	if current_date != writer.last_date {
		if writer.file != nil {
			writer.file.Close()
		}
		new_file_path := fmt.Sprintf("./%s/log%s", writer.base_path, current_date)
		file, err := os.OpenFile(new_file_path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			return 0, err
		}
		writer.file = file
		writer.last_date = current_date
	}
	return writer.file.Write(p)
}

func SetUpLogger(env string, writer io.Writer) *slog.Logger {
	var handler slog.Handler

	switch env {
	case "local":
		handler = slog.NewTextHandler(writer, &slog.HandlerOptions{Level: slog.LevelDebug})
	case "dev", "prod":
		handler = slog.NewJSONHandler(writer, &slog.HandlerOptions{Level: slog.LevelInfo})
	}

	return slog.New(handler)
}

func NewLogWriter() *LogWriter {
	return &LogWriter{base_path: "logs", mu: &sync.Mutex{}}
}
