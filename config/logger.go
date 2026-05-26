package config

import (
	"log/slog"
	"os"
)

// NewLogger 는 실행 환경에 따라 적절한 slog 로거를 생성합니다.
func NewLogger() *slog.Logger {
	opts := slog.HandlerOptions{AddSource: IsDevelopment()}
	if IsProduction() {
		return slog.New(slog.NewJSONHandler(os.Stdout, &opts))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, &opts))
}
