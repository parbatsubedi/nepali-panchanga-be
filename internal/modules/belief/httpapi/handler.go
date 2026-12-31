// Package httpapi exposes the lists of folk beliefs.
package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/belief"
	"nepali-panchanga-be/internal/platform/response"
)

type Handler struct{}

func New() *Handler { return &Handler{} }

func (h *Handler) Register(r gin.IRouter) {
	r.GET("/beliefs/:topic", h.list)
}

func (h *Handler) list(c *gin.Context) {
	list, ok := belief.Get(c.Param("topic"))
	if !ok {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "the topics are dreams and moles")
		return
	}
	response.OK(c, http.StatusOK, "Request successful", list, map[string]any{"verified": false})
}
