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

func (handler *Handler) Register(router gin.IRouter) {
	router.PUT("/keys", handler.auth, func(ginContext *gin.Context) {
		var request keys.Upload
		if apperr.Bind(ginContext, &request) {
			apperr.Write(ginContext, nil, handler.service.Store(ginContext.Request.Context(), identityapi.Session(ginContext), request))
		}
	})
	router.GET("/keys/count", handler.auth, func(ginContext *gin.Context) {
		count, err := handler.service.Count(ginContext.Request.Context(), identityapi.Session(ginContext).DeviceID)
		apperr.Write(ginContext, count, err)
	})
	router.POST("/users/:id/prekey-bundles", handler.auth, func(ginContext *gin.Context) {
		session, target := identityapi.Session(ginContext), ginContext.Param("id")
		// Limited per pair and per target, so nobody can drain another's keys.
		if !handler.limit.Allow(session.UserID+">"+target) || !handler.limit.Allow(">"+target) {
			apperr.Write(ginContext, nil, apperr.TooMany())
			return
		}
		claim, low, err := handler.service.Claim(ginContext.Request.Context(), session, target)
		apperr.Write(ginContext, claim, err)
		if err == nil {
			handler.events.Notify(low, "prekeys.low", nil)
		}
	})
}
