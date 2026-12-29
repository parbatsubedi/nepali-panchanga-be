// Package httpapi serves the public key directory.
package httpapi

import (
	"time"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/identity"
	identityapi "nepali-panchanga-be/internal/modules/identity/httpapi"
	"nepali-panchanga-be/internal/modules/keys"
	"nepali-panchanga-be/internal/platform/apperr"
	"nepali-panchanga-be/internal/platform/events"
)

type Handler struct {
	service *keys.Service
	auth    gin.HandlerFunc
	events  events.Notifier
	limit   *apperr.Limiter
}

func New(service *keys.Service, accounts *identity.Service, notify events.Notifier) *Handler {
	return &Handler{service, identityapi.Require(accounts, true), notify, apperr.NewLimiter(10, time.Minute)}
}

func (h *Handler) Register(r gin.IRouter) {
	r.PUT("/keys", h.auth, func(c *gin.Context) {
		var req keys.Upload
		if apperr.Bind(c, &req) {
			apperr.Write(c, nil, h.service.Store(c.Request.Context(), identityapi.Session(c), req))
		}
	})
	r.GET("/keys/count", h.auth, func(c *gin.Context) {
		count, err := h.service.Count(c.Request.Context(), identityapi.Session(c).DeviceID)
		apperr.Write(c, count, err)
	})
	r.POST("/users/:id/prekey-bundles", h.auth, func(c *gin.Context) {
		session, target := identityapi.Session(c), c.Param("id")
		// Limited per pair and per target, so nobody can drain another's keys.
		if !h.limit.Allow(session.UserID+">"+target) || !h.limit.Allow(">"+target) {
			apperr.Write(c, nil, apperr.TooMany())
			return
		}
		claim, low, err := h.service.Claim(c.Request.Context(), session, target)
		apperr.Write(c, claim, err)
		if err == nil {
			h.events.Notify(low, "prekeys.low", nil)
		}
	})
}
