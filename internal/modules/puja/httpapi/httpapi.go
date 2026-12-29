// Package httpapi serves pujas and their invites.
package httpapi

import (
	"time"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/identity"
	identityapi "nepali-panchanga-be/internal/modules/identity/httpapi"
	"nepali-panchanga-be/internal/modules/puja"
	"nepali-panchanga-be/internal/platform/apperr"
)

type Handler struct {
	service *puja.Service
	auth    gin.HandlerFunc
	joins   *apperr.Limiter
}

func New(service *puja.Service, accounts *identity.Service) *Handler {
	return &Handler{service, identityapi.Require(accounts, true), apperr.NewLimiter(20, time.Minute)}
}

func (handler *Handler) Register(router gin.IRouter) {
	group := router.Group("/pujas", handler.auth)
	group.POST("", func(ginContext *gin.Context) {
		var request puja.Input
		if apperr.Bind(ginContext, &request) {
			event, err := handler.service.Create(ginContext.Request.Context(), identityapi.Session(ginContext), request)
			apperr.Write(ginContext, event, err)
		}
	})
	group.GET("", func(ginContext *gin.Context) {
		list, err := handler.service.List(ginContext.Request.Context(), identityapi.Session(ginContext).UserID)
		apperr.Write(ginContext, list, err)
	})
	group.POST("/join", func(ginContext *gin.Context) {
		var request struct {
			Code string `json:"code"`
		}
		if !handler.joins.Allow(identityapi.Session(ginContext).UserID) {
			apperr.Write(ginContext, nil, apperr.TooMany())
		} else if apperr.Bind(ginContext, &request) {
			event, err := handler.service.Join(ginContext.Request.Context(), identityapi.Session(ginContext), request.Code)
			apperr.Write(ginContext, event, err)
		}
	})
	group.GET("/:id", func(ginContext *gin.Context) {
		event, err := handler.service.Get(ginContext.Request.Context(), identityapi.Session(ginContext).UserID, ginContext.Param("id"))
		apperr.Write(ginContext, event, err)
	})
	group.PATCH("/:id", func(ginContext *gin.Context) {
		var request puja.Input
		if apperr.Bind(ginContext, &request) {
			event, err := handler.service.Update(ginContext.Request.Context(), identityapi.Session(ginContext), ginContext.Param("id"), request)
			apperr.Write(ginContext, event, err)
		}
	})
	group.POST("/:id/members", func(ginContext *gin.Context) {
		var request struct {
			Users []string `json:"users"`
		}
		if apperr.Bind(ginContext, &request) {
			apperr.Write(ginContext, nil, handler.service.Add(ginContext.Request.Context(), identityapi.Session(ginContext), ginContext.Param("id"), request.Users))
		}
	})
	group.DELETE("/:id/members/:user", func(ginContext *gin.Context) {
		apperr.Write(ginContext, nil, handler.service.Remove(ginContext.Request.Context(), identityapi.Session(ginContext), ginContext.Param("id"), ginContext.Param("user")))
	})
	group.PUT("/:id/members/:user/role", func(ginContext *gin.Context) {
		var request struct {
			Role string `json:"role"`
		}
		if apperr.Bind(ginContext, &request) {
			apperr.Write(ginContext, nil, handler.service.SetRole(ginContext.Request.Context(), identityapi.Session(ginContext), ginContext.Param("id"), ginContext.Param("user"), request.Role))
		}
	})
	group.POST("/:id/invites", func(ginContext *gin.Context) {
		request := struct {
			MaxUses int `json:"max_uses"`
			Hours   int `json:"expires_in_hours"`
		}{100, 72}
		if apperr.Bind(ginContext, &request) {
			invite, err := handler.service.NewInvite(ginContext.Request.Context(), identityapi.Session(ginContext), ginContext.Param("id"), request.MaxUses, request.Hours)
			apperr.Write(ginContext, invite, err)
		}
	})
	group.DELETE("/:id/invites/:invite", func(ginContext *gin.Context) {
		apperr.Write(ginContext, nil, handler.service.RevokeInvite(ginContext.Request.Context(), identityapi.Session(ginContext), ginContext.Param("id"), ginContext.Param("invite")))
	})
}
