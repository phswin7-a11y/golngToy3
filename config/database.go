package config

import (
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// GetDB 는 데이터베이스 연결을 반환합니다
func GetDB() *gorm.DB {
	// 로컬 MySQL 데이터베이스 연결 설정
	dsn := "root:1234@tcp(localhost:3306)/golangToy3?charset=utf8mb4&parseTime=True&loc=Local"

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("데이터베이스 연결 실패: %v", err)
		return nil
	}

	fmt.Println("데이터베이스 연결 성공")
	return db
}
