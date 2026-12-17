package middleware

import (
	"net/http"
	"net/http/httptest"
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
