package middleware

import (
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

// Rsbuild emits content-hashed filenames under /static/ (e.g.
// /static/js/index.a1b2c3d4.js); those URLs never change content, so they
// can be cached immutably for a year. Everything else keeps the old policy.
var hashedAssetPattern = regexp.MustCompile(`\.[0-9a-f]{8,}\.[a-z0-9]+$`)

func Cache() func(c *gin.Context) {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		switch {
		case path == "/":
			c.Header("Cache-Control", "no-cache")
		case strings.HasPrefix(path, "/static/") && hashedAssetPattern.MatchString(path):
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
		default:
			c.Header("Cache-Control", "max-age=604800") // one week
		}
		c.Header("Cache-Version", "b688f2fb5be447c25e5aa3bd063087a83db32a288bf6a4f35f2d8db310e40b14")
		c.Next()
	}
}
