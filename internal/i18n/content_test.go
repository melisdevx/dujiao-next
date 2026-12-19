package i18n

import "testing"

func TestLocalizedText(t *testing.T) {
	legacy := map[string]any{LocaleRU: "  ", LocaleZH: "商品", LocaleEN: "Product", "fr": "Produit"}
	for _, tc := range []struct {
		values                 map[string]any
		locale, fallback, want string
	}{
		{legacy, LocaleRU, LocaleRU, "Product"},
		{legacy, "hi-IN", LocaleZH, "Product"},
		{legacy, "fr", LocaleRU, "Produit"},
		{legacy, "de", LocaleZH, "商品"},
		{legacy, "zh-HK", LocaleRU, "商品"},
		{map[string]any{LocaleEN: "Product", "ru": "Товар"}, "be-BY", LocaleRU, "Товар"},
		{map[string]any{LocaleRU: "Товар", LocaleTW: "商品"}, LocaleZH, LocaleRU, "商品"},
		{map[string]any{LocaleZH: nil, "it": "Prodotto", "de": "Produkt"}, LocaleRU, LocaleRU, "Produkt"},
		{nil, LocaleRU, LocaleRU, ""},
	} {
		if got := LocalizedText(tc.values, tc.locale, tc.fallback); got != tc.want {
			t.Errorf("locale %q fallback %q: got %q, want %q", tc.locale, tc.fallback, got, tc.want)
		}
	}
}
