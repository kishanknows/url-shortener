package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"time"
	"url-shortner/internal/cache"
	"url-shortner/internal/database"
	"url-shortner/internal/models"
	"url-shortner/internal/utils"

	"github.com/gin-gonic/gin"
)

type ShortenHandler struct {
	db *database.Database
	rdb *cache.Cache
}

func NewShortenHandler(db *database.Database, rdb *cache.Cache) *ShortenHandler {
	return &ShortenHandler{
		db: db,
		rdb: rdb,
	}
}

func (h *ShortenHandler) Shorten(c *gin.Context) {
	var request models.ShortenURLRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid input format",
		})
		return
	}

	var urlModel models.ShortenURL

	err := h.db.DB.QueryRow(`
		SELECT id, url, short_code, clicks, created_at, updated_at
		FROM short_urls
		WHERE url = $1
	`, request.URL).Scan(&urlModel.ID, &urlModel.URL, &urlModel.ShortCode, &urlModel.Clicks, &urlModel.CreatedAt, &urlModel.UpdatedAt)

	if err == sql.ErrNoRows {
		sqlErr := h.db.DB.QueryRow(`
			INSERT INTO short_urls (url) 
			VALUES ($1)
			RETURNING id
		`, request.URL).Scan(&urlModel.ID)

		if sqlErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Unable to insert into db",
				"details": err.Error(),
			})
			return
		}

		shortCode := utils.GenerateShortCode(urlModel.ID)

		sqlErr = h.db.DB.QueryRow(`
			UPDATE short_urls
			SET short_code = $1
			WHERE id = $2
			RETURNING id, url, short_code, clicks, created_at, updated_at
		`, shortCode, urlModel.ID).Scan(&urlModel.ID, &urlModel.URL, &urlModel.ShortCode, &urlModel.Clicks, &urlModel.CreatedAt, &urlModel.UpdatedAt)

		if sqlErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Unable fetch data from db",
			})
			return
		}

		c.JSON(http.StatusOK, urlModel)
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Unable to query db",
		})
		return
	}

	c.JSON(http.StatusOK, urlModel)
}

func (h *ShortenHandler) Redirect(c *gin.Context) {
	shortCode := c.Param("shortCode")
	var longURL string
	var id, clicks int

	longURL, cacheErr := h.rdb.RDB.Get(h.rdb.Context, "url:" + shortCode).Result()

	if cacheErr == nil {
		h.rdb.RDB.Incr(h.rdb.Context, "clicks:" + shortCode)
		c.Redirect(302, longURL)
		log.Println("Redis cache hit")
		return
	}

	sqlErr := h.db.DB.QueryRow(`
		SELECT id, url, clicks FROM short_urls
		WHERE short_code = $1
	`, shortCode).Scan(&id, &longURL, &clicks)

	if sqlErr != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Not found",
		})
		return
	}

	h.rdb.RDB.Set(h.rdb.Context, "url:" + shortCode, longURL, time.Hour)

	c.Redirect(302, longURL)
}