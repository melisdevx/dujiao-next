package i18n

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type localeContextKey struct{}

// WithLocale carries the request language across transport and application boundaries.
func WithLocale(ctx context.Context, locale string) context.Context {
	return context.WithValue(ctx, localeContextKey{}, NormalizeLocale(locale))
}

func LocaleFromContext(ctx context.Context) string {
	if ctx != nil {
		if locale, ok := ctx.Value(localeContextKey{}).(string); ok {
			return locale
		}
	}
	return LocaleRU
}

// NormalizeLocale returns a supported language for a single preference.
func NormalizeLocale(locale string) string {
	if normalized := normalizeLocale(locale); normalized != "" {
		return normalized
	}
	return LocaleRU
}

var (
	localeTagPattern = regexp.MustCompile(`^[a-z]{2,3}(-[a-z0-9]{1,8})*$`)
	weightPattern    = regexp.MustCompile(`(?i)^q\s*=\s*(1(?:\.0{0,3})?|0(?:\.[0-9]{0,3})?|\.[0-9]{1,3})$`)
)

// ResolveLocale 优先使用显式选择的语言，仅在同一来源内比较权重。
func ResolveLocale(c *gin.Context) string {
	if c == nil || c.Request == nil {
		return LocaleRU
	}
	if locale := preferredLocale(c.QueryArray("lang")); locale != "" {
		return locale
	}
	if locale := preferredLocale(c.Request.Header.Values("X-Lang")); locale != "" {
		return locale
	}
	if locale := preferredLocale(c.Request.Header.Values("Accept-Language")); locale != "" {
		return locale
	}
	return LocaleRU
}

func preferredLocale(values []string) string {
	var best string
	var bestWeight float64
	for _, value := range values {
		for item := range strings.SplitSeq(value, ",") {
			tag, param, weighted := strings.Cut(item, ";")
			locale := normalizeLocale(tag)
			if locale == "" {
				continue
			}
			weight := 1.0
			if weighted {
				match := weightPattern.FindStringSubmatch(strings.TrimSpace(param))
				if match == nil {
					continue
				}
				weight, _ = strconv.ParseFloat(match[1], 64)
			}
			if weight == 1 {
				return locale
			}
			if weight > bestWeight {
				best, bestWeight = locale, weight
			}
		}
	}
	return best
}

// normalizeLocale 对不支持的语言返回空字符串，继续尝试后续候选项。
func normalizeLocale(locale string) string {
	tag := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(locale)), "_", "-")
	if !localeTagPattern.MatchString(tag) {
		return ""
	}
	language, rest, _ := strings.Cut(tag, "-")
	switch language {
	case "ru", "be":
		return LocaleRU
	case "zh", "yue":
		// 显式指定的文字优先于地区，例如 zh-Hans-HK。
		subtag, rest, _ := strings.Cut(rest, "-")
		if subtag == "hans" {
			return LocaleZH
		}
		if language == "yue" || subtag == "hant" {
			return LocaleTW
		}
		if len(subtag) == 4 {
			subtag, _, _ = strings.Cut(rest, "-")
		}
		if subtag == "tw" || subtag == "hk" || subtag == "mo" {
			return LocaleTW
		}
		return LocaleZH
	case "en", "as", "bn", "brx", "doi", "gu", "hi", "kn", "kok", "ks", "mai", "ml",
		"mni", "mr", "ne", "or", "pa", "sa", "sat", "sd", "ta", "te", "ur":
		return LocaleEN
	default:
		return ""
	}
}
