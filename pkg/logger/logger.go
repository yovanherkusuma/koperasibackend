package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Log *zap.Logger

func InitLogger() {
	// Konfigurasi Encoder (Bentuk Tampilan Log)
	config := zap.NewProductionEncoderConfig()
	config.EncodeTime = zapcore.ISO8601TimeEncoder   // Format waktu readable (2023-01-01T12:00:00)
	config.EncodeLevel = zapcore.CapitalLevelEncoder // INFO, ERROR, WARN

	// Kita gunakan ConsoleEncoder agar enak dilihat di terminal
	// Kalau mau JSON (untuk Server), ganti NewJSONEncoder
	consoleEncoder := zapcore.NewConsoleEncoder(config)

	// Sinkronisasi ke Stdout (Terminal)
	core := zapcore.NewCore(consoleEncoder, zapcore.AddSync(os.Stdout), zapcore.InfoLevel)

	Log = zap.New(core, zap.AddCaller()) // AddCaller biar ketahuan error di baris berapa
}
