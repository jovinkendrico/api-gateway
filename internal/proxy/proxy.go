package proxy

import (
	"bytes"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	AuthServiceURL = "http://localhost:8081"
	TaskServiceURL = "http://localhost:8082"
)

func ProxyToAuthService(c *gin.Context) {
	proxyRequest(c, AuthServiceURL)
}

func ProxyToTaskService(c *gin.Context) {
	proxyRequest(c, TaskServiceURL)
}

func proxyRequest(c *gin.Context, targetURL string) {
	// Read the request body
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read request body"})
		return
	}

	// Create the target URL
	path := strings.TrimPrefix(c.Request.URL.Path, "/api")
	targetPath := targetURL + path

	// Create the request to the target service
	req, err := http.NewRequest(c.Request.Method, targetPath, bytes.NewBuffer(body))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create request"})
		return
	}

	// Copy headers
	for key, values := range c.Request.Header {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}

	// Make the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to proxy request"})
		return
	}
	defer resp.Body.Close()

	// Read the response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read response body"})
		return
	}

	// Copy response headers
	for key, values := range resp.Header {
		for _, value := range values {
			c.Header(key, value)
		}
	}

	// Return the response
	c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), respBody)
}
