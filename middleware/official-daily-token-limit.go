package middleware

import (
	"net/http"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
)

const OfficialDailyTokenLimit = 500000

func OfficialDailyTokenLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		group := common.GetContextKeyString(c, constant.ContextKeyTokenGroup)
		if group == "" {
			group = common.GetContextKeyString(c, constant.ContextKeyUsingGroup)
		}
		userID := c.GetInt("id")
		if group != "官方满血" || userID == 0 || c.GetInt("role") >= common.RoleAdminUser {
			c.Next()
			return
		}
		loc, _ := time.LoadLocation("Asia/Shanghai")
		now := time.Now().In(loc)
		start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc).Unix()
		var used int64
		err := model.LOG_DB.Model(&model.Log{}).
			Where("user_id = ? AND type = ? AND created_at >= ?", userID, model.LogTypeConsume, start).Where(map[string]any{"group": group}).
			Select("COALESCE(SUM(prompt_tokens + completion_tokens),0)").Scan(&used).Error
		if err == nil && used >= OfficialDailyTokenLimit {
			abortWithOpenAiMessage(c, http.StatusTooManyRequests, "官方满血模型今日 Token 用量已达上限（50万），请明日再试")
			return
		}
		c.Next()
	}
}
