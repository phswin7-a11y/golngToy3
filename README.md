# GolangToy3 - RESTful API 서버

사용자, 게시글, 댓글을 관리하는 Go 기반 RESTful API 서버입니다.

## 기술 스택

- **Language**: Go 1.21+
- **Framework**: Gin
- **ORM**: GORM
- **Database**: MySQL
- **Documentation**: Swagger-UI

## 프로젝트 구조

```
golangToy3/
├── config/              # 데이터베이스 설정
├── models/              # 데이터 모델
├── repositories/        # 데이터 접근 계층 (Repository Pattern)
├── services/            # 비즈니스 로직 계층
├── handlers/            # HTTP 핸들러 (Controller)
├── routes/              # API 라우트 정의
├── database/            # 데이터베이스 SQL 스크립트
├── main.go              # 애플리케이션 진입점
├── go.mod               # Go 모듈 파일
├── go.sum               # Go 모듈 버전 파일
└── README.md            # 프로젝트 설명
```

## 설치 및 실행

### 1. MySQL 설정

```sql
-- 데이터베이스 생성
CREATE DATABASE golangToy3;

-- 테이블 생성 (database/mysql.sql 실행)
```

### 2. 환경 변수 설정

프로젝트 루트에 `.env` 파일을 생성하거나 `.env.example`를 복사합니다.

```bash
cp .env.example .env
```

`.env` 파일에서 데이터베이스 연결 정보와 JWT 설정을 필요에 맞게 수정하세요.

### 3. 프로젝트 의존성 설치

```bash
go mod download
go mod tidy
```

### 4. 애플리케이션 실행

개발 모드:

```bash
go run main.go
```

운영 모드:

```bash
APP_ENV=production go run main.go
```

Windows PowerShell에서는:

```powershell
$env:APP_ENV = "production"; go run main.go
```

서버가 `SERVER_PORT`에 설정된 포트에서 시작됩니다.

## API 문서

서버 실행 후 다음 URL에서 Swagger-UI를 통해 API 문서를 확인할 수 있습니다:

```
http://localhost:8080/swagger/index.html
```

## API 엔드포인트

### 사용자 (User)

| Method | 경로 | 설명 |
|--------|------|------|
| POST | `/api/users` | 사용자 생성 |
| GET | `/api/users` | 모든 사용자 조회 (페이지네이션) |
| GET | `/api/users/{userId}` | 특정 사용자 조회 |
| PUT | `/api/users/{userId}` | 사용자 정보 수정 |
| DELETE | `/api/users/{userId}` | 사용자 삭제 |

### 게시글 (Board)

| Method | 경로 | 설명 |
|--------|------|------|
| POST | `/api/users/{userId}/boards` | 게시글 생성 |
| GET | `/api/boards` | 모든 게시글 조회 (페이지네이션) |
| GET | `/api/users/{userId}/boards` | 사용자의 게시글 조회 |
| GET | `/api/boards/{boardId}` | 특정 게시글 조회 |
| PUT | `/api/boards/{boardId}/users/{userId}` | 게시글 수정 |
| DELETE | `/api/boards/{boardId}/users/{userId}` | 게시글 삭제 |

### 댓글 (Comment)

| Method | 경로 | 설명 |
|--------|------|------|
| POST | `/api/boards/{boardId}/users/{userId}/comments` | 댓글 생성 |
| GET | `/api/comments/{commentId}` | 특정 댓글 조회 |
| GET | `/api/boards/{boardId}/comments` | 게시글의 댓글 조회 (페이지네이션) |
| GET | `/api/users/{userId}/comments` | 사용자의 댓글 조회 (페이지네이션) |
| PUT | `/api/comments/{commentId}/users/{userId}` | 댓글 수정 |
| DELETE | `/api/comments/{commentId}/users/{userId}` | 댓글 삭제 |

## 응답 형식

모든 API 응답은 통일된 형식으로 반환됩니다:

```json
{
  "success": true,
  "message": "요청이 성공적으로 처리되었습니다.",
  "data": [...],
  "pagination": {
    "page": 1,
    "pageSize": 10,
    "total": 100,
    "totalPage": 10
  },
  "timestamp": "2026-05-25T10:30:00Z"
}
```

## 예시 요청

### 1. 사용자 생성

```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "userIdStr": "john_doe",
    "username": "John Doe",
    "email": "john@example.com",
    "password": "password123"
  }'
```

### 2. 모든 사용자 조회

```bash
curl -X GET "http://localhost:8080/api/users?page=1&pageSize=10"
```

### 3. 게시글 생성

```bash
curl -X POST http://localhost:8080/api/users/1/boards \
  -H "Content-Type: application/json" \
  -d '{
    "title": "첫 번째 게시글",
    "content": "안녕하세요. 첫 게시글입니다."
  }'
```

### 4. 게시글 조회

```bash
curl -X GET "http://localhost:8080/api/boards?page=1&pageSize=10"
```

## 아키텍처

이 프로젝트는 **레이어드 아키텍처**를 따릅니다:

```
HTTP Request
     ↓
[Handler/Controller] - HTTP 요청 처리 및 응답
     ↓
[Service] - 비즈니스 로직 구현
     ↓
[Repository] - 데이터 접근 계층
     ↓
[Database] - MySQL
```

### 각 계층의 책임

- **Handler**: HTTP 요청을 받아 파라미터 검증 및 Service 호출
- **Service**: 비즈니스 로직 구현, 데이터 변환 및 유효성 검사
- **Repository**: 데이터베이스 쿼리 실행 및 데이터 접근

## 개발 가이드

### 새로운 API 추가 시

1. `models/` 에서 데이터 모델 정의
2. `repositories/` 에서 데이터 접근 메서드 구현
3. `services/` 에서 비즈니스 로직 구현
4. `handlers/` 에서 HTTP 핸들러 구현
5. `routes/` 에서 라우트 등록

### 테스트

```bash
# 단위 테스트 실행
go test ./...

# 커버리지 확인
go test -cover ./...
```

## 라이센스

MIT License

## 기여

버그 리포트 및 기능 제안은 이슈를 통해 등록해주세요.
