package middleware

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/gin-gonic/gin"
)

// Context keys preserving the original chat request identity across the
// GPT image path rewrite, so Distribute can still apply playground group
// selection after the path becomes /v1/images/generations.
const (
	contextKeyGPTImageChatOriginalPath = "gpt_image_chat_original_path"
	contextKeyGPTImageChatGroup        = "gpt_image_chat_group"
)

// isPlaygroundChatRequest reports whether the request entered as a
// playground chat call, including GPT image calls whose path was rewritten
// to the image generation endpoint by ImageChatMiddleware.
func isPlaygroundChatRequest(c *gin.Context) bool {
	if strings.HasPrefix(c.Request.URL.Path, "/pg/chat/completions") {
		return true
	}
	return c.GetString(contextKeyGPTImageChatOriginalPath) == "/pg/chat/completions"
}

var imageURLRe = regexp.MustCompile(`https?://[^\s"'\\<>]+`)
var imageChatHeartbeat = 10 * time.Second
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

// gptImageChatPrompt extracts the last user message text from a chat
// request, supporting string content and content arrays with text parts.
func gptImageChatPrompt(req map[string]any) string {
	messages, _ := req["messages"].([]any)
	for i := len(messages) - 1; i >= 0; i-- {
		msg, _ := messages[i].(map[string]any)
		if msg == nil || msg["role"] != "user" {
			continue
		}
		switch content := msg["content"].(type) {
		case string:
			return content
		case []any:
			var parts []string
			for _, part := range content {
				p, _ := part.(map[string]any)
				if p == nil {
					continue
				}
				if text, ok := p["text"].(string); ok && text != "" {
					parts = append(parts, text)
				}
			}
			return strings.Join(parts, "\n")
		}
		return ""
	}
	return ""
}

// convertGPTImageChatRequest rewrites a chat request for a GPT image model
// into an image generation request. The upstream only serves
// /v1/images/generations, so chat-path calls must be converted and billed
// through the image path. Returns nil for other models.
func convertGPTImageChatRequest(model string, req map[string]any) map[string]any {
	if !relaycommon.IsGPTImageModel(model) {
		return nil
	}
	size, _ := req["size"].(string)
	if strings.TrimSpace(size) == "" {
		size = "1024x1024"
	}
	converted := map[string]any{
		"model":  model,
		"prompt": gptImageChatPrompt(req),
		"n":      1,
		"size":   size,
	}
	if quality, ok := req["quality"].(string); ok && strings.TrimSpace(quality) != "" {
		converted["quality"] = quality
	}
	if format, ok := req["response_format"].(string); ok && strings.TrimSpace(format) != "" {
		converted["response_format"] = format
	}
	return converted
}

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
		if converted := convertGPTImageChatRequest(model, req); converted != nil {
			// GPT image upstream has no chat endpoint: route downstream
			// as image generation so validation, billing and the channel
			// adaptor all take the image path. The markdown/SSE response
			// wrapping below is unchanged.
			c.Set(contextKeyGPTImageChatOriginalPath, c.Request.URL.Path)
			if group, ok := req["group"].(string); ok && group != "" {
				c.Set(contextKeyGPTImageChatGroup, group)
			}
			req = converted
			c.Request.URL.Path = "/v1/images/generations"
			c.Request.URL.RawPath = ""
		} else {
			req["stream"] = false
			delete(req, "stream_options")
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

		id := fmt.Sprintf("chatcmpl-img-%d", time.Now().UnixNano())
		created := time.Now().Unix()
		under := c.Writer
		if stream {
			// Image generation takes 30-60s+ with no upstream bytes (stream is
			// forced off), so open the SSE response immediately and heartbeat
			// while downstream runs; otherwise proxies/clients idle-timeout
			// (~30s) and the playground errors despite a backend 200.
			under.Header().Set("Content-Type", "text/event-stream")
			under.Header().Set("Cache-Control", "no-cache")
			under.Header().Set("Connection", "keep-alive")
			under.Header().Set("X-Accel-Buffering", "no")
			under.WriteHeader(200)
			first, _ := common.Marshal(map[string]any{
				"id": id, "object": "chat.completion.chunk", "created": created, "model": model,
				"choices": []any{map[string]any{"index": 0, "delta": map[string]any{"role": "assistant", "content": ""}, "finish_reason": nil}},
			})
			fmt.Fprintf(under, "data: %s\n\n", first)
			under.Flush()
		}
		cw := &captureWriter{ResponseWriter: under, status: 200}
		c.Writer = cw
		if stream {
			done := make(chan struct{})
			go func() {
				defer close(done)
				defer func() {
					if r := recover(); r != nil {
						cw.status = 500
						cw.body.Reset()
						fmt.Fprintf(&cw.body, `{"error":{"message":"image generation failed: %v"}}`, r)
					}
				}()
				c.Next()
			}()
			ticker := time.NewTicker(imageChatHeartbeat)
		heartbeat:
			for {
				select {
				case <-done:
					break heartbeat
				case <-ticker.C:
					if _, err := under.Write([]byte(": PING\n\n")); err != nil {
						<-done
						break heartbeat
					}
					under.Flush()
				}
			}
			ticker.Stop()
		} else {
			c.Next()
		}
		c.Writer = under

		respBody := cw.body.Bytes()
		var md []string
		seen := map[string]bool{}
		addImage := func(src string) {
			if src == "" || seen[src] {
				return
			}
			seen[src] = true
			// Angle-bracket destination: image URLs may contain
			// parentheses or query characters that would otherwise
			// break markdown parsing and render as a plain link.
			md = append(md, fmt.Sprintf("![image](<%s>)", src))
		}
		// Prefer the structured image payload (data[].url / b64_json)
		// over scanning the body for URLs, which can pick up unrelated
		// links or truncate signed URLs.
		var imageResp struct {
			Data []struct {
				URL     string `json:"url"`
				B64JSON string `json:"b64_json"`
			} `json:"data"`
		}
		if common.Unmarshal(respBody, &imageResp) == nil {
			for _, item := range imageResp.Data {
				if item.URL != "" {
					addImage(item.URL)
				} else if item.B64JSON != "" {
					addImage("data:image/png;base64," + item.B64JSON)
				}
			}
		}
		if len(md) == 0 {
			for _, u := range imageURLRe.FindAllString(string(respBody), -1) {
				addImage(strings.TrimRight(u, ".,)"))
			}
		}
		if len(md) == 0 {
			if m := b64Re.FindSubmatch(respBody); m != nil {
				addImage(fmt.Sprintf("data:image/png;base64,%s", m[1]))
			}
		}
		if len(md) == 0 || cw.Status() >= 400 {
			// Surface the upstream failure reason verbatim: the error
			// message reaching this middleware has already been masked
			// for upstream addresses/keys by ToOpenAIError, so only the
			// message text is passed through, unmodified.
			errMsg := ""
			var errResp struct {
				Error struct {
					Message string `json:"message"`
				} `json:"error"`
			}
			if common.Unmarshal(respBody, &errResp) == nil {
				errMsg = errResp.Error.Message
			}
			if stream {
				msg := "image generation failed"
				if errMsg != "" {
					msg = errMsg
				}
				chunk, _ := common.Marshal(map[string]any{
					"id": id, "object": "chat.completion.chunk", "created": created, "model": model,
					"choices": []any{map[string]any{"index": 0, "delta": map[string]any{"content": msg}, "finish_reason": "stop"}},
					"usage":   map[string]any{"prompt_tokens": 0, "completion_tokens": 0, "total_tokens": 0},
				})
				fmt.Fprintf(under, "data: %s\n\ndata: [DONE]\n\n", chunk)
				under.Flush()
				return
			}
			if relaycommon.IsGPTImageModel(model) && cw.Status() >= 400 && errMsg != "" {
				// Non-stream GPT image failures return the upstream
				// reason as chat content, mirroring the stream path;
				// otherwise the playground only shows a generic
				// request error and the reason stays in the log.
				out, _ := common.Marshal(map[string]any{
					"id": id, "object": "chat.completion", "created": created, "model": model,
					"choices": []any{map[string]any{"index": 0, "message": map[string]any{"role": "assistant", "content": errMsg}, "finish_reason": "stop"}},
					"usage":   map[string]any{"prompt_tokens": 0, "completion_tokens": 0, "total_tokens": 0},
				})
				under.Header().Set("Content-Type", "application/json; charset=utf-8")
				under.WriteHeader(200)
				under.Write(out)
				return
			}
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
		if stream {
			chunk, _ := common.Marshal(map[string]any{
				"id": id, "object": "chat.completion.chunk", "created": created, "model": model,
				"choices": []any{map[string]any{"index": 0, "delta": map[string]any{"content": content}, "finish_reason": nil}},
			})
			fmt.Fprintf(under, "data: %s\n\n", chunk)
			end, _ := common.Marshal(map[string]any{
				"id": id, "object": "chat.completion.chunk", "created": created, "model": model,
				"choices": []any{map[string]any{"index": 0, "delta": map[string]any{}, "finish_reason": "stop"}},
			})
			fmt.Fprintf(under, "data: %s\n\n", end)
			usage, _ := common.Marshal(map[string]any{
				"id": id, "object": "chat.completion.chunk", "created": created, "model": model,
				"choices": []any{},
				"usage":   map[string]any{"prompt_tokens": 0, "completion_tokens": 0, "total_tokens": 0},
			})
			fmt.Fprintf(under, "data: %s\n\ndata: [DONE]\n\n", usage)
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
