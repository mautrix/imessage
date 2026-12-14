package imessage_test

import (
	"testing"

	"go.mau.fi/mautrix-imessage/imessage"
)

func TestTapbackKey(t *testing.T) {
	tests := []struct {
		name    string
		tapback imessage.Tapback
		want    string
	}{
		{"classic like", imessage.Tapback{Type: imessage.TapbackLike}, "\U0001f44d️"},
		{"classic love", imessage.Tapback{Type: imessage.TapbackLove}, "❤️"},
		{"custom emoji", imessage.Tapback{Type: imessage.TapbackCustomEmoji, Emoji: "\U0001f525"}, "\U0001f525"},
		{"custom emoji with skin tone", imessage.Tapback{Type: imessage.TapbackCustomEmoji, Emoji: "\U0001f44d\U0001f3fe"}, "\U0001f44d\U0001f3fe"},
		{"custom emoji without emoji", imessage.Tapback{Type: imessage.TapbackCustomEmoji}, ""},
		{"sticker", imessage.Tapback{Type: imessage.TapbackSticker}, ""},
		{"unknown type", imessage.Tapback{Type: 2042}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.tapback.Key(); got != tt.want {
				t.Errorf("Key() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTapbackParseRemoveCustomEmoji(t *testing.T) {
	tb := &imessage.Tapback{TargetGUID: "p:0/ABC", Type: imessage.TapbackCustomEmoji + imessage.TapbackRemoveOffset, Emoji: "\U0001f525"}
	parsed, err := tb.Parse()
	if err != nil {
		t.Fatal(err)
	}
	if !parsed.Remove || parsed.Type != imessage.TapbackCustomEmoji || parsed.TargetGUID != "ABC" || parsed.Key() != "\U0001f525" {
		t.Errorf("unexpected parse result: %+v", parsed)
	}
}
