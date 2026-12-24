package middleware

import (
	"io"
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
	assert.Contains(t, body, `![image](\u003chttps://example.com/cat.png\u003e)`)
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

func TestImageChatGPTModelErrorReturnsUpstreamMessageVerbatim(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const reason = "请求未通过上游内容审核：涉及「裸露、色情或情色内容」限制。请修改提示词后重试，本次未扣费。"
	router := gin.New()
	router.Use(ImageChatMiddleware())
	router.POST("/pg/chat/completions", func(c *gin.Context) {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"message": reason, "type": "openai_error"}})
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/pg/chat/completions",
		strings.NewReader(`{"model":"GPT-Image-2.6","stream":false,"messages":[{"role":"user","content":"x"}]}`))
	router.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusOK, recorder.Code)
	assert.Contains(t, recorder.Body.String(), reason)
	assert.Contains(t, recorder.Body.String(), `"object":"chat.completion"`)

	// Other image models keep the original error response untouched.
	recorder = httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodPost, "/pg/chat/completions",
		strings.NewReader(`{"model":"qwen-image-3.0","stream":false,"messages":[{"role":"user","content":"x"}]}`))
	router.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusBadRequest, recorder.Code)
	assert.Contains(t, recorder.Body.String(), `"error"`)
	assert.Contains(t, recorder.Body.String(), reason)
}

func TestImageChatGPTModelSignedURLRendersAsMarkdownImage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(ImageChatMiddleware())
	router.POST("/pg/chat/completions", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"data": []gin.H{
			{"url": "https://cdn.example.com/a(1).png?sig=x&exp=1", "revised_prompt": "see https://example.com/other"},
		}})
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/pg/chat/completions",
		strings.NewReader(`{"model":"GPT-Image-2.6","stream":false,"messages":[{"role":"user","content":"x"}]}`))
	router.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusOK, recorder.Code)
	assert.Contains(t, recorder.Body.String(), `![image](\u003chttps://cdn.example.com/a(1).png?sig=x\u0026exp=1\u003e)`)
	assert.NotContains(t, recorder.Body.String(), "example.com/other")
}

func TestConvertGPTImageChatRequest(t *testing.T) {
	converted := convertGPTImageChatRequest("GPT-Image-2.7-Flare", map[string]any{
		"model": "GPT-Image-2.7-Flare",
		"messages": []any{
			map[string]any{"role": "system", "content": "ignore"},
			map[string]any{"role": "user", "content": "first"},
			map[string]any{"role": "assistant", "content": "ok"},
			map[string]any{"role": "user", "content": []any{
				map[string]any{"type": "text", "text": "a cat"},
				map[string]any{"type": "image_url", "image_url": map[string]any{"url": "https://example.com/x.png"}},
				map[string]any{"type": "text", "text": "in space"},
			}},
		},
	})
	require.NotNil(t, converted)
	assert.Equal(t, "a cat\nin space", converted["prompt"])
	assert.Equal(t, 1, converted["n"])
	assert.Equal(t, "1024x1024", converted["size"])
	_, hasQuality := converted["quality"]
	assert.False(t, hasQuality)

	sized := convertGPTImageChatRequest("gpt-image-2.6-sunburst", map[string]any{
		"size":     "2048x1152",
		"messages": []any{map[string]any{"role": "user", "content": "dog"}},
	})
	require.NotNil(t, sized)
	assert.Equal(t, "dog", sized["prompt"])
	assert.Equal(t, "2048x1152", sized["size"])

	assert.Nil(t, convertGPTImageChatRequest("qwen-image-3.0", map[string]any{
		"messages": []any{map[string]any{"role": "user", "content": "cat"}},
	}))
}

func TestImageChatGPTModelRewritesToImageGeneration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(ImageChatMiddleware())
	var gotPath, gotBody string
	router.POST("/pg/chat/completions", func(c *gin.Context) {
		gotPath = c.Request.URL.Path
		body, _ := io.ReadAll(c.Request.Body)
		gotBody = string(body)
		c.JSON(http.StatusOK, gin.H{"data": []gin.H{{"url": "https://example.com/gpt.png"}}})
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/pg/chat/completions",
		strings.NewReader(`{"model":"GPT-Image-2.6-Flare","stream":false,"messages":[{"role":"user","content":"a cat"}]}`))
	router.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusOK, recorder.Code)
	assert.Equal(t, "/v1/images/generations", gotPath)
	assert.Contains(t, gotBody, `"prompt":"a cat"`)
	assert.Contains(t, gotBody, `"n":1`)
	assert.NotContains(t, gotBody, "messages")
	assert.Contains(t, recorder.Body.String(), `![image](\u003chttps://example.com/gpt.png\u003e)`)
}

func TestImageChatNonGPTModelKeepsChatBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(ImageChatMiddleware())
	var gotPath, gotBody string
	router.POST("/pg/chat/completions", func(c *gin.Context) {
		gotPath = c.Request.URL.Path
		body, _ := io.ReadAll(c.Request.Body)
		gotBody = string(body)
		c.JSON(http.StatusOK, gin.H{"data": []gin.H{{"url": "https://example.com/qwen.png"}}})
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/pg/chat/completions",
		strings.NewReader(`{"model":"qwen-image-3.0","stream":true,"messages":[{"role":"user","content":"cat"}]}`))
	router.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusOK, recorder.Code)
	assert.Equal(t, "/pg/chat/completions", gotPath)
	assert.Contains(t, gotBody, `"messages"`)
	assert.Contains(t, gotBody, `"stream":false`)
}
