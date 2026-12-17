package middleware

import (
	"fmt"
	"net/http"
	"sync"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting"

	"github.com/gin-gonic/gin"
)

// Per-user in-flight relay request counter. Entries are deleted when the
// count returns to zero, so the map only holds users with active requests.
var (
	userConcurrencyMu     sync.Mutex
	userConcurrencyCounts = map[int]int{}
)

func acquireUserConcurrency(userID, limit int) bool {
	userConcurrencyMu.Lock()
	defer userConcurrencyMu.Unlock()
	if userConcurrencyCounts[userID] >= limit {
		return false
	}
	userConcurrencyCounts[userID]++
	return true
}

func releaseUserConcurrency(userID int) {
	userConcurrencyMu.Lock()
	defer userConcurrencyMu.Unlock()
	if userConcurrencyCounts[userID] <= 1 {
		delete(userConcurrencyCounts, userID)
		return
	}
	userConcurrencyCounts[userID]--
}

// UserConcurrencyLimit caps simultaneous relay requests per user
// (setting.UserConcurrentRequestLimit, default 3; <=0 disables).
// Admin and root accounts are exempt.
func UserConcurrencyLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		limit := setting.UserConcurrentRequestLimit
		userID := c.GetInt("id")
		if limit <= 0 || userID == 0 || c.GetInt("role") >= common.RoleAdminUser {
			c.Next()
			return
		}
		if !acquireUserConcurrency(userID, limit) {
			abortWithOpenAiMessage(c, http.StatusTooManyRequests,
				fmt.Sprintf("并发请求已达上限（最多同时 %d 个），请等待当前请求完成后再试", limit))
			return
		}
		defer releaseUserConcurrency(userID)
		c.Next()
	}
}
