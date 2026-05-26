package models

import "time"

// PaginationMeta 는 페이지네이션 정보입니다
type PaginationMeta struct {
	Page      int   `json:"page"`
	PageSize  int   `json:"pageSize"`
	Total     int64 `json:"total"`
	TotalPage int   `json:"totalPage"`
}

// ApiResponse 는 통일된 API 응답 구조입니다
type ApiResponse struct {
	Success    bool            `json:"success"`
	Message    string          `json:"message"`
	Data       interface{}     `json:"data"`
	Pagination *PaginationMeta `json:"pagination,omitempty"`
	Timestamp  time.Time       `json:"timestamp"`
}

// NewSuccessResponse 는 성공 응답을 생성합니다
func NewSuccessResponse(message string, data interface{}) *ApiResponse {
	return &ApiResponse{
		Success:   true,
		Message:   message,
		Data:      data,
		Timestamp: time.Now(),
	}
}

// NewSuccessResponseWithPagination 는 페이지네이션이 포함된 성공 응답을 생성합니다
func NewSuccessResponseWithPagination(message string, data interface{}, page, pageSize int, total int64) *ApiResponse {
	totalPage := int((total + int64(pageSize) - 1) / int64(pageSize))
	return &ApiResponse{
		Success: true,
		Message: message,
		Data:    data,
		Pagination: &PaginationMeta{
			Page:      page,
			PageSize:  pageSize,
			Total:     total,
			TotalPage: totalPage,
		},
		Timestamp: time.Now(),
	}
}

// NewErrorResponse 는 에러 응답을 생성합니다
func NewErrorResponse(message string) *ApiResponse {
	return &ApiResponse{
		Success:   false,
		Message:   message,
		Data:      nil,
		Timestamp: time.Now(),
	}
}
