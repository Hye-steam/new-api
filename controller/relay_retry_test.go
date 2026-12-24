package controller

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/stretchr/testify/assert"
)

func TestRelayMaxRetryGPTImageNeverRetries(t *testing.T) {
	original := common.RetryTimes
	common.RetryTimes = 2
	t.Cleanup(func() { common.RetryTimes = original })

	for _, model := range []string{
		"GPT-Image-2", "GPT-Image-2.5", "GPT-Image-2.5-Flare",
		"GPT-Image-2.5-Sunburst", "GPT-Image-2.6", "GPT-Image-2.6-Flare",
		"GPT-Image-2.6-Sunburst",
		"gpt-image-2", "gpt-image-2.6-flare", "gpt-image-2.6-sunburst",
	} {
		assert.Equal(t, 0, relayMaxRetry(model), model)
	}

	for _, model := range []string{"DeepSeek-V4.1-Flash-1214", "Qwen-Image", "agnes-3.0-flash", ""} {
		assert.Equal(t, 2, relayMaxRetry(model), model)
	}
}
