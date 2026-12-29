// Package httpapi serves users' own groups.
package httpapi

import (
	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/group"
	"nepali-panchanga-be/internal/modules/identity"
	identityapi "nepali-panchanga-be/internal/modules/identity/httpapi"
	"nepali-panchanga-be/internal/platform/apperr"
)

type Handler struct {
	groupService *group.Service
	authenticate gin.HandlerFunc
}

func New(groupService *group.Service, accounts *identity.Service) *Handler {
	return &Handler{groupService, identityapi.Require(accounts, true)}
}

func (handler *Handler) Register(router gin.IRouter) {
	routes := router.Group("/groups", handler.authenticate)
	routes.POST("", func(ginContext *gin.Context) {
		var request struct {
			Name  string   `json:"name"`
			Users []string `json:"users"`
		}
		if apperr.Bind(ginContext, &request) {
			created, err := handler.groupService.Create(ginContext.Request.Context(), identityapi.Session(ginContext), request.Name, request.Users)
			apperr.Write(ginContext, created, err)
		}
	})
	routes.GET("", func(ginContext *gin.Context) {
		groups, err := handler.groupService.List(ginContext.Request.Context(), identityapi.Session(ginContext).UserID)
		apperr.Write(ginContext, groups, err)
	})
	routes.PATCH("/:id", func(ginContext *gin.Context) {
		var request struct {
			Name string `json:"name"`
		}
		if apperr.Bind(ginContext, &request) {
			apperr.Write(ginContext, nil, handler.groupService.Rename(ginContext.Request.Context(), identityapi.Session(ginContext), ginContext.Param("id"), request.Name))
		}
	})
	routes.POST("/:id/members", func(ginContext *gin.Context) {
		var request struct {
			Users []string `json:"users"`
		}
		if apperr.Bind(ginContext, &request) {
			apperr.Write(ginContext, nil, handler.groupService.Add(ginContext.Request.Context(), identityapi.Session(ginContext), ginContext.Param("id"), request.Users))
		}
	})
	routes.DELETE("/:id/members/:user", func(ginContext *gin.Context) {
		apperr.Write(ginContext, nil, handler.groupService.Remove(ginContext.Request.Context(), identityapi.Session(ginContext), ginContext.Param("id"), ginContext.Param("user")))
	})
	routes.PUT("/:id/members/:user/role", func(ginContext *gin.Context) {
		var request struct {
			Role string `json:"role"`
		}
		if apperr.Bind(ginContext, &request) {
			apperr.Write(ginContext, nil, handler.groupService.SetRole(ginContext.Request.Context(), identityapi.Session(ginContext), ginContext.Param("id"), ginContext.Param("user"), request.Role))
		}
	})
}
