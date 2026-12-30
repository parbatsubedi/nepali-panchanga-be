package httpapi

import (
	"strings"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/identity"
	"nepali-panchanga-be/internal/platform/apperr"
)

// Permit admits approved devices whose account may do the action.
func Permit(service *identity.Service, permission identity.Permission) gin.HandlerFunc {
	signedIn := Require(service, true)
	return func(ginContext *gin.Context) {
		signedIn(ginContext)
		if !ginContext.IsAborted() && !Session(ginContext).Role.Can(permission) {
			apperr.Write(ginContext, nil, apperr.Forbidden("Only an administrator can do this"))
		}
	}
}

func (handler *Handler) registerRoles(router gin.IRouter) {
	admin := router.Group("/admin", Permit(handler.service, identity.PermissionManageRoles))
	admin.GET("/admins", func(ginContext *gin.Context) {
		usernames, err := handler.service.Administrators(ginContext.Request.Context())
		apperr.Write(ginContext, usernames, err)
	})
	admin.PUT("/users/:username/role", handler.setRole)
	router.GET("/admin/activity", Permit(handler.service, identity.PermissionReadActivity), func(ginContext *gin.Context) {
		handler.activity(ginContext, identity.ActivityQuery{Username: ginContext.Query("username")})
	})
}

func (handler *Handler) setRole(ginContext *gin.Context) {
	var request struct {
		Role identity.Role `json:"role"`
	}
	if !apperr.Bind(ginContext, &request) {
		return
	}
	username := strings.ToLower(strings.TrimSpace(ginContext.Param("username")))
	// So that the last administrator cannot lock everyone out by mistake.
	if username == Session(ginContext).Username {
		apperr.Write(ginContext, nil, apperr.Forbidden("Another administrator has to change your role"))
		return
	}
	apperr.Write(ginContext, nil, handler.service.SetRole(ginContext.Request.Context(), username, request.Role, Session(ginContext).Username))
}
