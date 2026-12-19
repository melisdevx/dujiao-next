package i18n

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestResolveLocale(t *testing.T) {
	if ResolveLocale(nil) != LocaleRU || ResolveLocale(&gin.Context{}) != LocaleRU {
		t.Fatal("missing request should use ru-RU")
	}
	for _, tt := range []struct {
		name, lang, header, accept, want string
	}{
		{"default", "", "", "", "ru-RU"},
		{"query first", " zh_Hant_CN ", "en", "ru", LocaleTW},
		{"header before browser", "", "be-BY", "zh-Hans", LocaleRU},
		{"unsupported query", "es-US", "en-GB", "zh-TW", LocaleEN},
		{"unsupported explicit choices", "fr", "de", "it, zh-MO;q=0.2", LocaleTW},
		{"weighted query", "en;q=0.2,ru;q=0.3", "zh-CN", "zh-TW", LocaleRU},
		{"weighted header", "", "zh;q=0,hi-IN;q=0.1", "ru", LocaleEN},
		{"no match", "de", "fr", "*, fr-IN, uk", LocaleRU},
		{"highest weight", "", "", "ru;q=0.5, zh-CN;q=0.9, en;q=0.8", LocaleZH},
		{"implicit weight", "", "", "zh-HK;q=0.99, be", LocaleRU},
		{"equal weights", "", "", "en;q=0.6, zh-TW;q=0.6", LocaleEN},
		{"explicit one", "", "", "zh-HK;q=1, en", LocaleTW},
		{"zero and wildcard", "", "", "*, zh-TW;q=0, en;q=0.01", LocaleEN},
		{"all excluded", "", "", "en;q=0, zh;q=0.000", LocaleRU},
		{"invalid weights", "", "", "en;q=bad, zh;q=1.2, ru;q=-1, zh-HK; Q = 0.3", LocaleTW},
		{"invalid numeric formats", "", "", "en;q=1e0, ru;q=0.1234, zh-CN;q=.1", LocaleZH},
		{"invalid subtags", "en-", "zh--HK", "ru-!, ta", LocaleEN},
		{"no prefix match", "", "", "english, russian, zhfoo, ben, zh-CN", LocaleZH},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/?lang="+url.QueryEscape(tt.lang), nil)
			req.Header.Set("X-Lang", tt.header)
			req.Header.Set("Accept-Language", tt.accept)
			if got := ResolveLocale(&gin.Context{Request: req}); got != tt.want {
				t.Errorf("ResolveLocale() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestResolveLocaleRepeatedHeaders(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Add("Accept-Language", "de, zh;q=0.5")
	req.Header.Add("Accept-Language", "en;q=0.8")
	if got := ResolveLocale(&gin.Context{Request: req}); got != LocaleEN {
		t.Errorf("ResolveLocale() = %q, want %q", got, LocaleEN)
	}
}

func TestNormalizeLocale(t *testing.T) {
	for want, tags := range map[string][]string{
		LocaleRU: {"ru", "ru-RU", "RU_kz", "be", "be-BY"},
		LocaleZH: {"zh", "zh-CN", "zh-SG", "zh-Hans", "zh-Hans-TW", "zh_Hans_HK", "yue-Hans"},
		LocaleTW: {"zh-TW", "zh-HK", "zh-MO", "zh-Hant", "zh-Hant-CN", "ZH_hAnt_HK", "zh-Latn-TW", "yue", "yue-HK"},
		LocaleEN: {"en", "en-US", "en-GB", "en-IN", "hi-Deva-IN", "ta-IN", "bn-IN",
			"as", "bn", "brx", "doi", "gu", "hi", "kn", "kok", "ks", "mai", "ml",
			"mni", "mr", "ne", "or", "pa", "sa", "sat", "sd", "ta", "te", "ur"},
		"": {"", "*", "de", "fr-IN", "und", "enough", "zhang"},
	} {
		for _, tag := range tags {
			if got := normalizeLocale(tag); got != want {
				t.Errorf("normalizeLocale(%q) = %q, want %q", tag, got, want)
			}
		}
	}
}

func TestRussianMessages(t *testing.T) {
	ru := messages[LocaleRU]
	placeholder := regexp.MustCompile(`%[a-zA-Z]`)
	for _, locale := range []string{LocaleEN, LocaleZH, LocaleTW} {
		if len(ru) != len(messages[locale]) {
			t.Errorf("ru-RU has %d keys, %s has %d", len(ru), locale, len(messages[locale]))
		}
		for key, original := range messages[locale] {
			translated := ru[key]
			if strings.TrimSpace(translated) == "" || translated == key || translated == original {
				t.Errorf("missing Russian translation for %q (%s)", key, locale)
			}
			got := placeholder.FindAllString(translated, -1)
			want := placeholder.FindAllString(original, -1)
			if !slices.Equal(got, want) {
				t.Errorf("%q placeholders = %v, want %v (%s)", key, got, want, locale)
			}
		}
	}
}

func TestTranslationFallback(t *testing.T) {
	for _, locale := range []string{"", "fr", "be-BY", "ru", LocaleRU} {
		if got := T(locale, "error.product_not_found"); got != "Товар не найден" {
			t.Errorf("product_not_found for %q = %q", locale, got)
		}
	}
	if got := T("en-IN", "error.product_not_found"); got != "Product not found" {
		t.Errorf("en-IN translation = %q", got)
	}
	if got := T(LocaleTW, "unknown.key"); got != "unknown.key" {
		t.Errorf("missing key = %q", got)
	}
	if got := Sprintf("", "error.rate_limited", 21); got != "Слишком много запросов. Повторите попытку через 21 сек." {
		t.Errorf("rate limit message = %q", got)
	}
}
