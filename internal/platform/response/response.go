// Package response writes the standard API envelope.
package response

import "github.com/gin-gonic/gin"

type Error struct {
	Code    string         `json:"code"`
	Details map[string]any `json:"details"`
}

type Body struct {
	Success bool           `json:"success"`
	Message string         `json:"message"`
	Data    any            `json:"data,omitempty"`
	Meta    map[string]any `json:"meta,omitempty"`
	Error   *Error         `json:"error,omitempty"`
}

func OK(c *gin.Context, status int, message string, data any, meta map[string]any) {
	c.JSON(status, Body{Success: true, Message: message, Data: data, Meta: meta})
}

func Fail(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, Body{Message: message, Error: &Error{Code: code, Details: map[string]any{}}})
}
