package middleware

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func concurrencyContext(userID, role int) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
	c.Set("id", userID)
	c.Set("role", role)
	return c, rec
}

func TestUserConcurrencyLimit(t *testing.T) {
	old := setting.UserConcurrentRequestLimit
	setting.UserConcurrentRequestLimit = 3
	t.Cleanup(func() { setting.UserConcurrentRequestLimit = old })

	require.True(t, acquireUserConcurrency(7, 3))
	require.True(t, acquireUserConcurrency(7, 3))
	require.True(t, acquireUserConcurrency(7, 3))
	assert.False(t, acquireUserConcurrency(7, 3))
	releaseUserConcurrency(7)
	assert.True(t, acquireUserConcurrency(7, 3))
	releaseUserConcurrency(7)
	releaseUserConcurrency(7)
	releaseUserConcurrency(7)
	releaseUserConcurrency(7)
	userConcurrencyMu.Lock()
	_, exists := userConcurrencyCounts[7]
	userConcurrencyMu.Unlock()
	assert.False(t, exists, "entry cleaned up at zero")
}

func TestUserConcurrencyLimitRejectsAndExemptsAdmin(t *testing.T) {
	old := setting.UserConcurrentRequestLimit
	setting.UserConcurrentRequestLimit = 1
	t.Cleanup(func() { setting.UserConcurrentRequestLimit = old })

	require.True(t, acquireUserConcurrency(9, 1))
	defer releaseUserConcurrency(9)

	c, rec := concurrencyContext(9, common.RoleCommonUser)
	UserConcurrencyLimit()(c)
	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.Contains(t, rec.Body.String(), "并发请求已达上限")

	adminCtx, adminRec := concurrencyContext(9, common.RoleAdminUser)
	UserConcurrencyLimit()(adminCtx)
	assert.NotEqual(t, http.StatusTooManyRequests, adminRec.Code)
}

func TestGPTImageConcurrencyLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	entered := make(chan struct{}, 1)
	release := make(chan struct{})

	engine := gin.New()
	engine.Use(func(c *gin.Context) {
		id, _ := strconv.Atoi(c.GetHeader("X-User-ID"))
		role, _ := strconv.Atoi(c.GetHeader("X-Role"))
		c.Set("id", id)
		c.Set("role", role)
		c.Next()
	})
	handler := func(c *gin.Context) {
		if c.GetHeader("X-Block") == "1" {
			entered <- struct{}{}
			<-release
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
	engine.POST("/v1/images/generations", GPTImageConcurrencyLimit(), handler)
	engine.POST("/v1/chat/completions", GPTImageConcurrencyLimit(), handler)

	do := func(path, model string, userID, role int, block bool) *httptest.ResponseRecorder {
		body := strings.NewReader(`{"model":"` + model + `","prompt":"a cat"}`)
		req := httptest.NewRequest(http.MethodPost, path, body)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-User-ID", strconv.Itoa(userID))
		req.Header.Set("X-Role", strconv.Itoa(role))
		if block {
			req.Header.Set("X-Block", "1")
		}
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		return rec
	}

	// First GPT image generation stays in flight.
	firstDone := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		firstDone <- do("/v1/images/generations", "GPT-Image-2.6-Flare", 11, common.RoleCommonUser, true)
	}()
	<-entered

	// A second GPT image request from the same user is rejected at once,
	// on either route and with the upstream ID spelling too.
	second := do("/v1/chat/completions", "gpt-image-2", 11, common.RoleCommonUser, false)
	assert.Equal(t, http.StatusTooManyRequests, second.Code)
	assert.Contains(t, second.Body.String(), "等待当前生图完成")

	// Other models, other users and admins are unaffected.
	assert.Equal(t, http.StatusOK, do("/v1/images/generations", "Qwen-Image", 11, common.RoleCommonUser, false).Code)
	assert.Equal(t, http.StatusOK, do("/v1/images/generations", "GPT-Image-2", 12, common.RoleCommonUser, false).Code)
	assert.Equal(t, http.StatusOK, do("/v1/images/generations", "GPT-Image-2", 11, common.RoleAdminUser, false).Code)

	// Once the first request fully ends, the slot is released.
	close(release)
	require.Equal(t, http.StatusOK, (<-firstDone).Code)
	assert.Equal(t, http.StatusOK, do("/v1/images/generations", "GPT-Image-2.6-Sunburst", 11, common.RoleCommonUser, false).Code)
}
