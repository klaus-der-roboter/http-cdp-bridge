package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/gin-gonic/gin"
)

type NavigateRequest struct {
	URL string `json:"url" binding:"required"`
}

type ClickRequest struct {
	Selector string `json:"selector" binding:"required"`
}

type ScreenshotRequest struct {
	Selector string `json:"selector"`
}

var ctx context.Context
var cancel context.CancelFunc

func init() {
	ctx, cancel = chromedp.NewContext(context.Background())
}

func main() {
	defer cancel()

	router := gin.Default()

	router.POST("/navigate", handleNavigate)
	router.POST("/click", handleClick)
	router.POST("/screenshot", handleScreenshot)
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	log.Println("HTTP-CDP Bridge running on :18792")
	router.Run(":18792")
}

func handleNavigate(c *gin.Context) {
	var req NavigateRequest
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := chromedp.Run(ctx, chromedp.Navigate(req.URL))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "navigated", "url": req.URL})
}

func handleClick(c *gin.Context) {
	var req ClickRequest
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := chromedp.Run(ctx, chromedp.Click(req.Selector, chromedp.NodeVisible))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "clicked", "selector": req.Selector})
}

func handleScreenshot(c *gin.Context) {
	var req ScreenshotRequest
	c.BindJSON(&req)

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var buf []byte
	err := chromedp.Run(ctx, chromedp.CaptureScreenshot(&buf))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Data(http.StatusOK, "image/png", buf)
}
