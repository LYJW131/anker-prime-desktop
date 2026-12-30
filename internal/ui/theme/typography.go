package theme

import (
	"strings"
	"unicode"

	"github.com/egoist/mygo/style"
)

// MonoFont is the registered family name for JetBrains Mono.
const MonoFont = "JetBrains Mono"

// Font weight ladder strictly capped at 3 levels (400 / 500 / 600).
const (
	WeightRegular  = 400
	WeightMedium   = 500
	WeightSemiBold = 600
)

// Interned typography style bundles.
var (
	// StMono applies tabular JetBrains Mono for live telemetry and serials.
	StMono = style.Of(
		style.Font(MonoFont),
		style.FontFeatures("tnum"),
	)
	// StTnum applies tabular numerals in the UI font.
	StTnum = style.Of(
		style.FontFeatures("tnum"),
	)
)

// IsCJKLocale reports whether a BCP-47 locale tag is Chinese, Japanese, or Korean.
func IsCJKLocale(tag string) bool {
	tag = strings.ToLower(tag)
	return strings.HasPrefix(tag, "zh") || strings.HasPrefix(tag, "ja") || strings.HasPrefix(tag, "ko")
}

// HasCJK reports whether s contains any Han, Kana, or Hangul rune.
func HasCJK(s string) bool {
	for _, r := range s {
		if unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul) {
			return true
		}
	}
	return false
}

// DisplayStyleFor returns size, SemiBold weight, and CJK-safe tracking:
// Latin headings get subtle negative tracking; CJK headings stay neutral.
func DisplayStyleFor(s string, size float32) style.Attr {
	if HasCJK(s) {
		return style.Of(
			style.FontSize(size),
			style.FontWeight(WeightSemiBold),
			style.LineHeight(1.2),
		)
	}
	return style.Of(
		style.FontSize(size),
		style.FontWeight(WeightSemiBold),
		style.LetterSpacing(-0.018*size),
		style.LineHeight(1.16),
	)
}

// HeroNumberStyle returns tabular JetBrains Mono SemiBold styling for primary
// wattage and battery percentage figures.
func HeroNumberStyle(size float32) style.Attr {
	return style.Of(
		style.Font(MonoFont),
		style.FontFeatures("tnum"),
		style.FontSize(size),
		style.FontWeight(WeightSemiBold),
		style.LetterSpacing(-0.02*size),
		style.LineHeight(1.05),
	)
}
