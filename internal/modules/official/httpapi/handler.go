// Package httpapi exposes the official panchanga over HTTP. Reading is open;
// uploading and approving need the key the operator set.
package httpapi

import (
	"crypto/subtle"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/calendar"
	"nepali-panchanga-be/internal/modules/official"
	"nepali-panchanga-be/internal/platform/response"
)

const maxPDF = 40 << 20

type Handler struct {
	svc *official.Service
	key string
}

// New serves svc. With an empty key nothing can be uploaded.
func New(svc *official.Service, key string) *Handler { return &Handler{svc, key} }

func (h *Handler) Register(r gin.IRouter) {
	g := r.Group("/official")
	g.GET("/days/:date", h.day)
	u := g.Group("/uploads", h.allowed)
	u.POST("", h.upload)
	u.GET("/:id/pages/:page", h.read)
	u.POST("/:id/pages/:page", h.approve)
}

func (h *Handler) allowed(c *gin.Context) {
	if h.key == "" {
		response.Fail(c, http.StatusServiceUnavailable, "UPLOAD_DISABLED", "set OFFICIAL_UPLOAD_KEY to allow uploads")
		c.Abort()
		return
	}
	if subtle.ConstantTimeCompare([]byte(c.GetHeader("X-Upload-Key")), []byte(h.key)) != 1 {
		response.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "the upload key is wrong")
		c.Abort()
		return
	}
	// Rendering and reading a page takes longer than an ordinary request.
	deadline := time.Now().Add(2 * time.Minute)
	rc := http.NewResponseController(c.Writer)
	_ = rc.SetReadDeadline(deadline)
	_ = rc.SetWriteDeadline(deadline)
}

func fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, official.ErrNotPDF):
		response.Fail(c, http.StatusBadRequest, "INVALID_FILE", err.Error())
	case errors.Is(err, official.ErrNotFound):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, official.ErrNoTable):
		response.Fail(c, http.StatusUnprocessableEntity, "NO_TABLE", err.Error())
	case errors.Is(err, official.ErrRows):
		response.Fail(c, http.StatusUnprocessableEntity, "NOT_APPROVABLE", err.Error())
	case errors.Is(err, calendar.ErrInvalidDate), errors.Is(err, calendar.ErrOutOfRange):
		response.Fail(c, http.StatusBadRequest, "INVALID_DATE", "start must be a BS date, YYYY-MM-DD")
	default:
		slog.ErrorContext(c.Request.Context(), "official panchanga", "error", err)
		response.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "the file could not be processed")
	}
}

func (h *Handler) upload(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxPDF)
	pdf, err := io.ReadAll(c.Request.Body)
	if err != nil {
		response.Fail(c, http.StatusRequestEntityTooLarge, "TOO_LARGE", "the PDF may be at most 40 MB")
		return
	}
	id, pages, err := h.svc.Upload(c.Request.Context(), pdf)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, http.StatusCreated, "Uploaded", gin.H{"id": id, "pages": pages}, nil)
}

func (h *Handler) read(c *gin.Context) {
	page, _ := strconv.Atoi(c.Param("page"))
	rows, next, err := h.svc.Read(c.Request.Context(), c.Param("id"), page, c.Query("start"))
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, http.StatusOK, "Page read", gin.H{"rows": rows, "next": next}, nil)
}

func (h *Handler) approve(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<18)
	var in struct {
		Rows []official.Approved `json:"rows" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_REQUEST", "send the rows of the page")
		return
	}
	page, _ := strconv.Atoi(c.Param("page"))
	if err := h.svc.Approve(c.Request.Context(), c.Param("id"), page, in.Rows); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, http.StatusCreated, "Approved", gin.H{"days": len(in.Rows)}, nil)
}

func (h *Handler) day(c *gin.Context) {
	day, ok, err := h.svc.Day(c.Param("date"))
	switch {
	case err != nil:
		fail(c, err)
	case !ok:
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "no official values for this date")
	default:
		response.OK(c, http.StatusOK, "Official values", day, nil)
	}
}
