// Package httpapi registers phones for notifications.
package httpapi

import (
	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/identity"
	identityapi "nepali-panchanga-be/internal/modules/identity/httpapi"
	"nepali-panchanga-be/internal/modules/push"
	"nepali-panchanga-be/internal/platform/apperr"
	"nepali-panchanga-be/internal/platform/locale"
)

type Handler struct {
	pushService  *push.Service
	authenticate gin.HandlerFunc
}

func New(pushService *push.Service, accounts *identity.Service) *Handler {
	return &Handler{pushService, identityapi.Require(accounts, true)}
}

func (handler *Handler) Register(router gin.IRouter) {
	group := router.Group("/push/token", handler.authenticate)
	group.PUT("", func(ginContext *gin.Context) {
		var request struct {
			Token string `json:"token"`
		}
		if apperr.Bind(ginContext, &request) {
			ctx := ginContext.Request.Context()
			// The notification is later written in the language the app asked in.
			apperr.Write(ginContext, nil, handler.pushService.Register(ctx, identityapi.Session(ginContext).DeviceID, request.Token, locale.Text(ctx, "en", "ne")))
		}
	})
	group.DELETE("", func(ginContext *gin.Context) {
		apperr.Write(ginContext, nil, handler.pushService.Forget(ginContext.Request.Context(), identityapi.Session(ginContext).DeviceID))
	})
}
