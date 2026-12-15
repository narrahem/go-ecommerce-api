package response

import (
	"github.com/gin-gonic/gin"
)

type APIResponse struct {
	StatusCode int         `json:"statusCode"`
	IsError    bool        `json:"isError"`
	Message    string      `json:"message"`
	Count      *int        `json:"count,omitempty"`
	Data       interface{} `json:"data"`
}

func Send(c *gin.Context, statusCode int, message string, count *int, data interface{}) {
	isError := statusCode >= 400
	c.JSON(statusCode, APIResponse{
		StatusCode: statusCode,
		IsError:    isError,
		Message:    message,
		Count:      count,
		Data:       data,
	})
}

func Success(c *gin.Context, statusCode int, message string, data interface{}) {
	Send(c, statusCode, message, nil, data)
}

func SuccessWithCount(c *gin.Context, statusCode int, message string, count int, data interface{}) {
	Send(c, statusCode, message, &count, data)
}

func Error(c *gin.Context, statusCode int, message string) {
	Send(c, statusCode, message, nil, nil)
}
