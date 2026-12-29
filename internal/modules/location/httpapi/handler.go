// Package httpapi serves the places of Nepal.
package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/location"
	"nepali-panchanga-be/internal/platform/response"
)

type Handler struct{ service *location.Service }

func New(service *location.Service) *Handler { return &Handler{service} }

func (handler *Handler) Register(router gin.IRouter) {
	group := router.Group("/locations")
	group.GET("", handler.list)
	group.GET("/:id", handler.path)
}

// list answers ?parent=<id> with its children, ?all=true with everything, and otherwise the provinces.
func (handler *Handler) list(c *gin.Context) {
	if c.Query("all") == "true" {
		places, err := handler.service.All(c.Request.Context())
		write(c, places, err)
		return
	}
	parent := 0
	if value, given := c.GetQuery("parent"); given {
		id, err := strconv.Atoi(value)
		if err != nil || id <= 0 {
			response.Fail(c, http.StatusBadRequest, "INVALID_QUERY", "parent must be a place id")
			return
		}
		parent = id
	}
	places, err := handler.service.Children(c.Request.Context(), parent)
	write(c, places, err)
}

func (handler *Handler) path(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		write(c, nil, location.ErrNotFound)
		return
	}
	places, err := handler.service.Path(c.Request.Context(), id)
	write(c, places, err)
}

func write(c *gin.Context, places []location.Location, err error) {
	switch {
	case errors.Is(err, location.ErrNotFound):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", err.Error())
	case err != nil:
		slog.ErrorContext(c.Request.Context(), "locations", "error", err)
		response.Fail(c, http.StatusInternalServerError, "INTERNAL", "something went wrong")
	default:
		response.OK(c, http.StatusOK, "locations", places, nil)
	}
}
