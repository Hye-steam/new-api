package middleware

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"

	"github.com/QuantumNous/new-api/common"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/setting"

	"github.com/gin-gonic/gin"
)

// Per-user in-flight relay request counters. Entries are deleted when the
// count returns to zero, so the maps only hold users with active requests.
// The GPT image counter is independent from the global one: a user running
// one GPT image generation can still run other models, but a second GPT
// image request is rejected until the first one fully ends.
var (
	userConcurrencyMu         sync.Mutex
	userConcurrencyCounts     = map[int]int{}
	gptImageConcurrencyCounts = map[int]int{}
)

func acquireConcurrency(counts map[int]int, userID, limit int) bool {
	userConcurrencyMu.Lock()
	defer userConcurrencyMu.Unlock()
	if counts[userID] >= limit {
		return false
	}
	counts[userID]++
	return true
}

func releaseConcurrency(counts map[int]int, userID int) {
	userConcurrencyMu.Lock()
	defer userConcurrencyMu.Unlock()
	if counts[userID] <= 1 {
		delete(counts, userID)
		return
	}
	counts[userID]--
}

func acquireUserConcurrency(userID, limit int) bool {
	return acquireConcurrency(userConcurrencyCounts, userID, limit)
}

func releaseUserConcurrency(userID int) {
	releaseConcurrency(userConcurrencyCounts, userID)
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

// GPTImageConcurrencyLimit rejects a second concurrent GPT image request
// from the same user with 429. Admin and root accounts are exempt, as with
// UserConcurrencyLimit. Other models are unaffected.
func GPTImageConcurrencyLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetInt("id")
		if c.Request.Method != http.MethodPost || userID == 0 || c.GetInt("role") >= common.RoleAdminUser {
			c.Next()
			return
		}
		path := c.Request.URL.Path
		if !strings.HasSuffix(path, "/chat/completions") &&
			!strings.HasSuffix(path, "/images/generations") &&
			!strings.HasSuffix(path, "/images/edits") {
			c.Next()
			return
		}
		var req struct {
			Model string `json:"model"`
		}
		err := common.UnmarshalBodyReusable(c, &req)
		// Restore the body for downstream handlers even when parsing failed.
		if storage, storageErr := common.GetBodyStorage(c); storageErr == nil {
			if _, seekErr := storage.Seek(0, io.SeekStart); seekErr == nil {
				c.Request.Body = io.NopCloser(storage)
			}
		}
		if err != nil || !relaycommon.IsGPTImageModel(req.Model) {
			c.Next()
			return
		}
		if !acquireConcurrency(gptImageConcurrencyCounts, userID, 1) {
			abortWithOpenAiMessage(c, http.StatusTooManyRequests,
				"当前已有生图请求进行中，请等待当前生图完成后再试")
			return
		}
		defer releaseConcurrency(gptImageConcurrencyCounts, userID)
		c.Next()
	}
}
