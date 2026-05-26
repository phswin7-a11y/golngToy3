package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

const defaultEnv = "development"

var appEnv string

// LoadEnv 는 .env 파일을 로드하고 환경 변수를 초기화합니다.
func LoadEnv() error {
	if err := loadDotEnv(".env"); err != nil {
		return err
	}

	appEnv = strings.ToLower(GetEnv("APP_ENV", GetEnv("GO_ENV", defaultEnv)))
	return nil
}

func loadDotEnv(path string) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return err
	}

	file, err := os.Open(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		if key == "" {
			continue
		}

		value = strings.Trim(value, `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, value)
		}
	}

	return scanner.Err()
}

// GetEnv 는 환경 변수 값을 읽고 기본값을 반환합니다.
func GetEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}

// AppEnv 는 현재 실행 환경을 반환합니다.
func AppEnv() string {
	if appEnv == "" {
		return defaultEnv
	}
	return appEnv
}

// IsDevelopment 는 개발 모드 여부를 반환합니다.
func IsDevelopment() bool {
	return AppEnv() == "development"
}

// IsProduction 는 상용 모드 여부를 반환합니다.
func IsProduction() bool {
	return AppEnv() == "production"
}

// ServerPort 는 서버 포트를 반환합니다.
func ServerPort() string {
	return GetEnv("SERVER_PORT", "8080")
}
