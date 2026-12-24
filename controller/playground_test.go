package controller

import (
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlaygroundTempTokenUnlimitedQuota(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	token := newPlaygroundTempToken(7, "GPT图片")
	assert.True(t, token.UnlimitedQuota)
	assert.Equal(t, 7, token.UserId)
	assert.Equal(t, "GPT图片", token.Group)
	assert.Equal(t, "playground-GPT图片", token.Name)

	require.NoError(t, middleware.SetupContextForToken(c, token))
	assert.True(t, c.GetBool("token_unlimited_quota"))
	_, hasTokenQuota := c.Get("token_quota")
	assert.False(t, hasTokenQuota)
}
