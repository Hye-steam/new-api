package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestImageChatStreamHeartbeatsDuringSlowGeneration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	previous := imageChatHeartbeat
	imageChatHeartbeat = 20 * time.Millisecond
	t.Cleanup(func() { imageChatHeartbeat = previous })

	router := gin.New()
	router.Use(ImageChatMiddleware())
	router.POST("/pg/chat/completions", func(c *gin.Context) {
		time.Sleep(90 * time.Millisecond)
		c.JSON(http.StatusOK, gin.H{"data": []gin.H{{"url": "https://example.com/cat.png"}}})
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/pg/chat/completions",
		strings.NewReader(`{"model":"qwen-image-3.0","stream":true,"messages":[{"role":"user","content":"cat"}]}`))
	router.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusOK, recorder.Code)
	assert.Equal(t, "text/event-stream", recorder.Header().Get("Content-Type"))
	body := recorder.Body.String()
	assert.Contains(t, body, ": PING\n\n")
	assert.Contains(t, body, `![image](https://example.com/cat.png)`)
	assert.Contains(t, body, `"usage"`)
	assert.True(t, strings.HasSuffix(body, "data: [DONE]\n\n"))
	// Heartbeat must precede the image chunk, not trail it.
	assert.Less(t, strings.Index(body, ": PING"), strings.Index(body, "![image]"))
}

func TestImageChatStreamErrorEndsWithDone(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(ImageChatMiddleware())
	router.POST("/pg/chat/completions", func(c *gin.Context) {
		c.JSON(http.StatusBadGateway, gin.H{"error": gin.H{"message": "upstream down"}})
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/pg/chat/completions",
		strings.NewReader(`{"model":"qwen-image-3.0","stream":true,"messages":[{"role":"user","content":"cat"}]}`))
	router.ServeHTTP(recorder, request)

	body := recorder.Body.String()
	assert.Contains(t, body, "upstream down")
	assert.True(t, strings.HasSuffix(body, "data: [DONE]\n\n"))
}
