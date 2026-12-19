package i18n

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// LocalizedText selects stored catalog text. Preserve exact custom locale keys
// and use a stable fallback when a legacy record lacks a Russian translation.
func LocalizedText(values map[string]any, locale, fallback string) string {
	if len(values) == 0 {
		return ""
	}
	read := func(key string) string {
		v := values[key]
		if v == nil {
			return ""
		}
		text := fmt.Sprint(v)
		if strings.TrimSpace(text) == "" || text == "<nil>" {
			return ""
		}
		return text
	}
	normalized := normalizeLocale(locale)
	language, _, _ := strings.Cut(normalized, "-")
	keys := []string{locale, normalized, language, fallback, LocaleRU, "ru", LocaleEN, "en", LocaleZH, "zh", LocaleTW}
	if normalized == LocaleZH || normalized == LocaleTW {
		keys = []string{locale, normalized, LocaleZH, LocaleTW, "zh", fallback, LocaleEN, "en", LocaleRU, "ru"}
	}
	for _, key := range keys {
		if key != "" {
			if text := read(key); text != "" {
				return text
			}
		}
	}
	for _, key := range slices.Sorted(maps.Keys(values)) {
		if text := read(key); text != "" {
			return text
		}
	}
	return ""
}
