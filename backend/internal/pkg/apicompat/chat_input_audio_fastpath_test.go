package apicompat

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRound4_B13_ChatRequestAudioFastPathAndUnicodeEscape(t *testing.T) {
	t.Run("plain non-audio request skips deep scan cleanly", func(t *testing.T) {
		raw := []byte(`{"model":"gpt-4o","messages":[{"role":"user","content":[{"type":"text","text":"hello"}]}]}`)
		require.False(t, mayContainInputAudio(raw))
		var req ChatCompletionsRequest
		require.NoError(t, json.Unmarshal(raw, &req))
		require.False(t, req.ambiguousInputAudio)
	})

	t.Run("unicode-escaped input_audio duplicate key is still detected", func(t *testing.T) {
		raw := []byte(`{"model":"gpt-4o-audio-preview","messages":[{"role":"user","content":[{"type":"\u0069nput_audio","input_audio":{"data":"YQ==","format":"wav"},"input_audio":{"data":"Yg==","format":"mp3"}}]}]}`)
		require.True(t, mayContainInputAudio(raw))
		var req ChatCompletionsRequest
		require.NoError(t, json.Unmarshal(raw, &req))
		require.True(t, req.ambiguousInputAudio)
	})
}
