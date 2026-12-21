package middleware

import (
	"bytes"
	"fmt"
	"io"; "log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
)

var imageURLRe = regexp.MustCompile(`https?://[^\s"'\\<>]+`)
var b64Re = regexp.MustCompile(`"b64_json"\s*:\s*"([A-Za-z0-9+/=]{100,})"`)

func isImageModel(m string) bool {
	m = strings.ToLower(m)
	for _, k := range []string{"image", "flux", "sdxl", "z-image", "wanx", "dall-e", "imagen"} {
		if strings.Contains(m, k) {
			return true
		}
	}
	return false
}

type captureWriter struct {
	gin.ResponseWriter
	body   bytes.Buffer
	header http.Header
	status int
}

func (w *captureWriter) Header() http.Header {
	if w.header == nil {
		w.header = http.Header{}
	}
	return w.header
}
func (w *captureWriter) WriteHeader(s int) { w.status = s }
func (w *captureWriter) WriteHeaderNow()   {}
func (w *captureWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = 200
	}
	return w.body.Write(b)
}
func (w *captureWriter) WriteString(s string) (int, error) { return w.Write([]byte(s)) }
func (w *captureWriter) Status() int {
	if w.status == 0 {
		return 200
	}
	return w.status
}
func (w *captureWriter) Size() int     { return w.body.Len() }
func (w *captureWriter) Written() bool { return w.body.Len() > 0 }
func (w *captureWriter) Flush()        {}

// ImageChatMiddleware lets image models be called via chat/completions:
// forces non-stream upstream, extracts image URLs, returns markdown
// content as JSON or SSE depending on the client's stream flag.
func ImageChatMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method != http.MethodPost ||
			!(strings.HasSuffix(c.Request.URL.Path, "/chat/completions")) {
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
		if !isImageModel(model) {
			c.Next()
			return
		}
		stream, _ := req["stream"].(bool)
		req["stream"] = false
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

		cw := &captureWriter{ResponseWriter: c.Writer, status: 200}
		c.Writer = cw
		c.Next()
		orig := c.Writer
		_ = orig
		// restore underlying writer via embedded
		under := cw.ResponseWriter
		c.Writer = under

		respBody := cw.body.Bytes(); log.Printf("[image-chat] status=%d stream=%v body=%.800s", cw.Status(), stream, string(respBody))
		var md []string
		seen := map[string]bool{}
		for _, u := range imageURLRe.FindAllString(string(respBody), -1) {
			u = strings.TrimRight(u, ".,)")
			if seen[u] {
				continue
			}
			seen[u] = true
			md = append(md, fmt.Sprintf("![image](%s)", u))
		}
		if len(md) == 0 {
			if m := b64Re.FindSubmatch(respBody); m != nil {
				md = append(md, fmt.Sprintf("![image](data:image/png;base64,%s)", m[1]))
			}
		}
		if len(md) == 0 || cw.Status() >= 400 {
			for k, vs := range cw.Header() {
				for _, v := range vs {
					under.Header().Add(k, v)
				}
			}
			under.WriteHeader(cw.Status())
			under.Write(respBody)
			return
		}
		content := strings.Join(md, "\n")
		id := fmt.Sprintf("chatcmpl-img-%d", time.Now().UnixNano())
		created := time.Now().Unix()
		if stream {
			under.Header().Set("Content-Type", "text/event-stream")
			under.Header().Set("Cache-Control", "no-cache")
			under.WriteHeader(200)
			chunk, _ := common.Marshal(map[string]any{
				"id": id, "object": "chat.completion.chunk", "created": created, "model": model,
				"choices": []any{map[string]any{"index": 0, "delta": map[string]any{"role": "assistant", "content": content}, "finish_reason": nil}},
			})
			fmt.Fprintf(under, "data: %s\n\n", chunk)
			end, _ := common.Marshal(map[string]any{
				"id": id, "object": "chat.completion.chunk", "created": created, "model": model,
				"choices": []any{map[string]any{"index": 0, "delta": map[string]any{}, "finish_reason": "stop"}}, "usage": map[string]any{"prompt_tokens": 0, "completion_tokens": 0, "total_tokens": 0},
			})
			fmt.Fprintf(under, "data: %s\n\ndata: [DONE]\n\n", end)
			under.Flush()
			return
		}
		out, _ := common.Marshal(map[string]any{
			"id": id, "object": "chat.completion", "created": created, "model": model,
			"choices": []any{map[string]any{"index": 0, "message": map[string]any{"role": "assistant", "content": content}, "finish_reason": "stop"}},
			"usage":   map[string]any{"prompt_tokens": 0, "completion_tokens": 0, "total_tokens": 0},
		})
		under.Header().Set("Content-Type", "application/json; charset=utf-8")
		under.WriteHeader(200)
		under.Write(out)
	}
}
