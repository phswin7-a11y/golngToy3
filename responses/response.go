package responses

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ResponseWithTokens 는 토큰 갱신 정보를 포함하는 응답입니다
type ResponseWithTokens struct {
	Success        bool        `json:"success"`
	Message        string      `json:"message,omitempty"`
	Data           interface{} `json:"data,omitempty"`
	AccessToken    string      `json:"accessToken,omitempty"`
	RefreshToken   string      `json:"refreshToken,omitempty"`
	TokenRefreshed bool        `json:"tokenRefreshed"`
}

// SendResponse 는 응답을 보냅니다
func SendResponse(c *gin.Context, statusCode int, success bool, message string, data interface{}) {
	resp := ResponseWithTokens{
		Success: success,
		Message: message,
		Data:    data,
	}

	// context에서 새로운 토큰 확인
	if newAccessToken, exists := c.Get("newAccessToken"); exists {
		if token, ok := newAccessToken.(string); ok {
			resp.AccessToken = token
			resp.TokenRefreshed = true
		}
	}

	if newRefreshToken, exists := c.Get("newRefreshToken"); exists {
		if token, ok := newRefreshToken.(string); ok {
			resp.RefreshToken = token
		}
	}

	c.JSON(statusCode, resp)
}

// SendError 는 에러 응답을 보냅니다
func SendError(c *gin.Context, statusCode int, message string) {
	SendResponse(c, statusCode, false, message, nil)
}

// SendSuccess 는 성공 응답을 보냅니다
func SendSuccess(c *gin.Context, statusCode int, message string, data interface{}) {
	SendResponse(c, statusCode, true, message, data)
}

// SendOK 는 200 OK 응답을 보냅니다
func SendOK(c *gin.Context, data interface{}) {
	SendSuccess(c, http.StatusOK, "", data)
}

// SendCreated 는 201 Created 응답을 보냅니다
func SendCreated(c *gin.Context, data interface{}) {
	SendSuccess(c, http.StatusCreated, "생성되었습니다", data)
}

// SendNoContent 는 204 No Content 응답을 보냅니다
func SendNoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// SendUnauthorized 는 401 Unauthorized 응답을 보냅니다
func SendUnauthorized(c *gin.Context, message string) {
	SendError(c, http.StatusUnauthorized, message)
}

// SendForbidden 는 403 Forbidden 응답을 보냅니다
func SendForbidden(c *gin.Context, message string) {
	SendError(c, http.StatusForbidden, message)
}

// SendNotFound 는 404 Not Found 응답을 보냅니다
func SendNotFound(c *gin.Context, message string) {
	SendError(c, http.StatusNotFound, message)
}

// SendBadRequest 는 400 Bad Request 응답을 보냅니다
func SendBadRequest(c *gin.Context, message string) {
	SendError(c, http.StatusBadRequest, message)
}

// SendInternalServerError 는 500 Internal Server Error 응답을 보냅니다
func SendInternalServerError(c *gin.Context, message string) {
	SendError(c, http.StatusInternalServerError, message)
}
