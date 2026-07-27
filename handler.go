package main

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/skip2/go-qrcode"
)

type Handler struct {
	DB *sql.DB
	BaseURL string
}

// POST /shorten
// Accepts JSON { "url": "https://..." } or form value
// Returns JSON { "short_url": "...", "qr_base64": "..." }

type ShortenRequest struct {
	URL string `json:"url" form:"url" binding:"required"`
}

type ShortenResponse struct {
	ShortURL string `json:"short_url"`
	ShortCode string `json:"short_code"`
	QRBase64 string `json:"qr_base64"`
}

func (h *Handler) ShortenHanler(c *gin.Context) {
	var req ShortenRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": true, "message": "URL is required"})
		return
	}

	// Validate URL
	if !IsValidURL(req.URL) {
		c.JSON(http.StatusBadRequest, gin.H{"error": true, "message": "Please enter a valid URL starting with http:// or https://"})
		return
	}

	// Generate a unique short code (retry on collision - extremely rare)
	var code string
	for attempts := 0; attempts < 5; attempts++ {
		c, err := GenerateCode()
		if err != nil {
			break
		}
		exists, _ := CodeExists(h.DB, c)
		if !exists {
			code = c
			break
		}
	}
	if code == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": true, "message": "Failed to generate code. Please try again."})
		return
	}

	// Persist
	if err := SaveURL(h.DB, code, req.URL); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": true, "message": "Failed to save URL"})
		return
	}

	shortURL := fmt.Sprintf("%s/%s", h.BaseURL, code)

	// Generate QR code as base64 PNG
	qrBase64, err := generateQRBase64(shortURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": true, "message": "Failed to generate QR code"})
		return
	}
	
	c.JSON(http.StatusOK, ShortenResponse{
		ShortURL: shortURL,
		ShortCode: code,
		QRBase64: qrBase64,
	})
}

// GET /:code
// Redirect to original URL

func (h *Handler) RedirectHandler(c *gin.Context) {
	code := c.Param("code")

	url, err := GetURL(h.DB, code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": true, "message": "Database error"})
		return
	}
	if url == nil {
		c.HTML(http.StatusNotFound, "404.html", gin.H{"code": code})
		return
	}

	// 301 permanent redirect
	c.Redirect(http.StatusMovedPermanently, url.OriginalURL)
}

// GET /qr/:code
// Returns raw QR PNG image (useful for direct <img src="..."> or download)

func (h *Handler) QRHandler(c *gin.Context) {
	code := c.Param("code")

	urlRecord, err := GetURL(h.DB, code)
	if err != nil || urlRecord == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": true, "message": "Short link not found"})
		return
	}

	shortURL := fmt.Sprintf("%s/%s", h.BaseURL, code)

	png, err := qrcode.Encode(shortURL, qrcode.Medium, 256)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": true, "message": "QR generation failed"})
		return
	}

	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="qr-%s.png"`, code))
	c.Data(http.StatusOK, "image/png", png)
}

// GET /

func (h *Handler) IndexHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", nil)
}

// helper

func generateQRBase64(content string) (string, error) {
	var buf bytes.Buffer
	png, err := qrcode.Encode(content, qrcode.Medium, 256)
	if err != nil {
		return "", err
	}
	buf.Write(png)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}
