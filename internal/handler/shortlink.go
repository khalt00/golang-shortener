package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/khalt00/golang-shortener/internal/service"
)

type ShortlinkHandler struct {
	svc service.ShortlinkService
	log *slog.Logger
}

func NewShortlinkHandler(svc service.ShortlinkService, log *slog.Logger) *ShortlinkHandler {
	return &ShortlinkHandler{svc: svc, log: log}
}

func (h *ShortlinkHandler) RegisterRoutes(r *gin.Engine) {
	r.POST("/create", h.Create)
	r.GET("/:code", h.Redirect)
}

type createRequest struct {
	URL       string `json:"url" binding:"required,url"`
	ExpiresIn *int   `json:"expires_in"`
}

func (h *ShortlinkHandler) Create(c *gin.Context) {
	var req createRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.svc.Create(c.Request.Context(), service.CreateRequest{
		URL:       req.URL,
		ExpiresIn: req.ExpiresIn,
	})
	if err != nil {
		h.log.Error("create shortlink", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *ShortlinkHandler) Redirect(c *gin.Context) {
	code := c.Param("code")

	original, err := h.svc.Resolve(c.Request.Context(), code)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "shortlink not found"})
			return
		}
		if errors.Is(err, service.ErrExpired) {
			c.JSON(http.StatusGone, gin.H{"error": "shortlink has expired"})
			return
		}
		h.log.Error("resolve shortlink", "code", code, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.Redirect(http.StatusMovedPermanently, original)
}
