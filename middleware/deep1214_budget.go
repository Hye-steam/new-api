package middleware

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
)

// Deep1214 free tier caps a single prompt (observed >4193 tokens OK,
// coding clients exceed). Budget ~3500 estimated tokens total:
// keep system (truncated), recent messages, compress tool descriptions.
const deep1214BudgetChars = 9000

func estChars(s string) int { return utf8.RuneCountInString(s) }

func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "\n[truncated]"
}

func contentText(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case []any:
		var b strings.Builder
		for _, p := range t {
			if m, ok := p.(map[string]any); ok {
				if s, ok := m["text"].(string); ok {
					b.WriteString(s)
				}
			}
		}
		return b.String()
	}
	return ""
}

func Deep1214BudgetMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method != http.MethodPost || !strings.HasSuffix(c.Request.URL.Path, "/chat/completions") {
			c.Next()
			return
		}
		seeker, err := common.GetRequestBody(c)
		if err != nil {
			c.Next()
			return
		}
		body, err := io.ReadAll(seeker.(io.Reader))
		seeker.Seek(0, io.SeekStart)
		if err != nil {
			c.Next()
			return
		}
		var req map[string]any
		if common.Unmarshal(body, &req) != nil {
			c.Next()
			return
		}
		model, _ := req["model"].(string)
		if !strings.Contains(strings.ToLower(model), "deepseek") || !strings.Contains(model, "1214") {
			c.Next()
			return
		}
		// compress tools
		if tools, ok := req["tools"].([]any); ok {
			for _, t := range tools {
				if m, ok := t.(map[string]any); ok {
					if fn, ok := m["function"].(map[string]any); ok {
						if d, ok := fn["description"].(string); ok {
							fn["description"] = truncateRunes(d, 120)
						}
						delete(fn, "parameters")
						fn["parameters"] = map[string]any{"type": "object", "properties": map[string]any{}}
					}
				}
			}
		}
		msgs, _ := req["messages"].([]any)
		total := 0
		for _, m := range msgs {
			if mm, ok := m.(map[string]any); ok {
				total += estChars(contentText(mm["content"]))
			}
		}
		if total <= deep1214BudgetChars {
			// still rewrite if tools compressed
			if _, ok := req["tools"]; !ok {
				c.Next()
				return
			}
		} else {
			// keep first system truncated + last messages within budget
			var kept []any
			used := 0
			for _, m := range msgs {
				mm, ok := m.(map[string]any)
				if !ok {
					continue
				}
				if mm["role"] == "system" || mm["role"] == "developer" {
					s := truncateRunes(contentText(mm["content"]), 2000)
					mm["content"] = s
					kept = append(kept, mm)
					used += estChars(s)
					break
				}
			}
			var tail []any
			for i := len(msgs) - 1; i >= 0; i-- {
				mm, ok := msgs[i].(map[string]any)
				if !ok || mm["role"] == "system" || mm["role"] == "developer" {
					continue
				}
				s := contentText(mm["content"])
				if used+estChars(s) > deep1214BudgetChars {
					s = truncateRunes(s, max(500, deep1214BudgetChars-used))
					mm["content"] = s
					tail = append([]any{mm}, tail...)
					break
				}
				used += estChars(s)
				tail = append([]any{mm}, tail...)
			}
			req["messages"] = append(kept, tail...)
		}
		newBody, err := common.Marshal(req)
		if err != nil {
			c.Next()
			return
		}
		if storage, err := common.CreateBodyStorage(newBody); err == nil {
			c.Set(common.KeyBodyStorage, storage)
		}
		c.Request.Body = io.NopCloser(bytes.NewReader(newBody))
		c.Request.ContentLength = int64(len(newBody))
		c.Next()
	}
}
