package common

import "strings"

// GPT image models sold at a fixed per-image price with one in-flight
// generation per user and no charge on failure. Public names and upstream
// IDs match case-insensitively.
var gptImageModels = map[string]bool{
	"gpt-image-2":            true,
	"gpt-image-2.5":          true,
	"gpt-image-2.5-flare":    true,
	"gpt-image-2.5-sunburst": true,
	"gpt-image-2.6":          true,
	"gpt-image-2.6-flare":    true,
	"gpt-image-2.6-sunburst": true,
	"gpt-image-2.7-flare":    true,
	"gpt-image-2.7-sunburst": true,
}

func IsGPTImageModel(model string) bool {
	return gptImageModels[strings.ToLower(strings.TrimSpace(model))]
}
