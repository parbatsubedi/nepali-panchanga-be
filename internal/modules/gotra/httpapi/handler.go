// Package httpapi exposes the gotra list over HTTP.
package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/gotra"
	"nepali-panchanga-be/internal/platform/response"
)

type Handler struct{}

func New() Handler { return Handler{} }

func (Handler) Register(router gin.IRouter) {
	router.GET("/gotras", func(c *gin.Context) {
		response.OK(c, http.StatusOK, "Calculation successful", gotra.All(), map[string]any{"source": gotra.Source, "verified": false})
	})
}
