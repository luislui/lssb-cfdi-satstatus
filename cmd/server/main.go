package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"lssb-cfdi-satstatus/internal/config"
	"lssb-cfdi-satstatus/internal/handler"
	"lssb-cfdi-satstatus/internal/middleware"
	"lssb-cfdi-satstatus/internal/sat"
	"lssb-cfdi-satstatus/internal/version"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	logger, err := newLogger(&cfg.Log)
	if err != nil {
		log.Fatalf("logger: %v", err)
	}
	defer logger.Sync()

	satClient := sat.NewClient(cfg.SAT.URL, cfg.SAT.Timeout)

	r := chi.NewRouter()
	r.Use(middleware.CORS(cfg.CORS.Origins))
	r.Use(middleware.Logging(logger))

	r.Get("/health", handler.HealthHandler)
	r.Post("/api/v1/sat/cfdi/status", handler.StatusHandler(satClient, logger))

	host := cfg.Server.Host
	if host == "" {
		host = "0.0.0.0"
	}
	addr := fmt.Sprintf("%s:%d", host, cfg.Server.Port)
	logger.Info("starting server", zap.String("version", version.Version), zap.String("addr", addr))
	if err := http.ListenAndServe(addr, r); err != nil {
		logger.Fatal("server failed", zap.Error(err))
	}
}

func newLogger(c *config.LogConfig) (*zap.Logger, error) {
	if c == nil {
		return zap.NewDevelopment()
	}
	dir := filepath.Dir(c.File)
	if dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("create log dir: %w", err)
		}
	}
	writer := &lumberjack.Logger{
		Filename:   c.File,
		MaxSize:    c.MaxSizeMB,
		MaxBackups: c.MaxBackups,
		MaxAge:     c.MaxAgeDays,
	}
	enc := zapcore.NewJSONEncoder(zapcore.EncoderConfig{
		MessageKey:  "msg",
		LevelKey:    "level",
		EncodeLevel: zapcore.LowercaseLevelEncoder,
	})
	core := zapcore.NewCore(enc, zapcore.AddSync(writer), zapcore.InfoLevel)
	// Also log to stderr in development
	consoleEnc := zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig())
	core = zapcore.NewTee(core, zapcore.NewCore(consoleEnc, zapcore.AddSync(os.Stderr), zapcore.InfoLevel))
	return zap.New(core, zap.AddCaller()), nil
}
