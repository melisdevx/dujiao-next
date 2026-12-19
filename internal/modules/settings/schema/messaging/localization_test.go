package settingsmessaging

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

func TestNotificationLocaleAndLegacySettings(t *testing.T) {
	for input, want := range map[string]string{
		"": "ru-RU", "unknown": "ru-RU", " ru ": "ru-RU", "RU_ru": "ru-RU",
		"en-US": "en-US", "en": "en-US", "zh": "zh-CN", "zh-CN": "zh-CN",
		"zh-TW": "zh-TW", "zh-HK": "zh-TW", "zh-MO": "zh-TW",
	} {
		if got := NormalizeNotificationLocale(input); got != want {
			t.Errorf("NormalizeNotificationLocale(%q) = %q, want %q", input, got, want)
		}
	}
	defaults := NotificationCenterDefaultSetting()
	if defaults.DefaultLocale != "ru-RU" {
		t.Fatalf("default locale = %q", defaults.DefaultLocale)
	}
	legacy := DecodeNotificationCenterSetting(jsonmap.JSON{
		"default_locale": "zh-CN",
		"templates": map[string]any{
			"order_paid_success": map[string]any{"zh-CN": map[string]any{"title": "自定义"}},
		},
	}, defaults)
	scene := legacy.Templates.OrderPaidSuccess
	if legacy.DefaultLocale != "zh-CN" || scene.ResolveLocaleTemplate(legacy.DefaultLocale).Title != "自定义" || scene.ResolveLocaleTemplate("").Title != "Заказ оплачен" {
		t.Fatalf("unexpected legacy notification setting: %+v", scene)
	}
	var patch NotificationCenterSettingPatch
	if err := json.Unmarshal([]byte(`{"default_locale":"ru-RU","templates":{"order_paid_success":{"ru-RU":{"title":" Оплата получена ","body":" Заказ {{order_no}} "}}}}`), &patch); err != nil {
		t.Fatal(err)
	}
	updated, err := ApplyNotificationCenterSettingPatch(legacy, patch)
	if err != nil {
		t.Fatal(err)
	}
	stored := DecodeNotificationCenterSetting(NotificationCenterSettingToMap(updated), defaults)
	got := stored.Templates.OrderPaidSuccess
	if stored.DefaultLocale != "ru-RU" || got.ZHCN != scene.ZHCN || got.RURU.Title != "Оплата получена" || got.RURU.Body != "Заказ {{order_no}}" {
		t.Fatalf("unexpected persisted notification template: %+v", got)
	}
}

func TestRussianOrderEmailTemplatePatchAndLegacyDefaults(t *testing.T) {
	defaults := DefaultOrderEmailTemplateSetting()
	legacy := DecodeOrderEmailTemplateSetting(jsonmap.JSON{
		"templates": map[string]any{
			"paid": map[string]any{"en-US": map[string]any{"body": "Existing template"}},
		},
	}, defaults)
	if legacy.Templates.Paid.RURU.Subject == "" || legacy.Templates.Paid.RURU != defaults.Templates.Paid.RURU {
		t.Fatalf("missing default translation: %+v", legacy.Templates.Paid)
	}
	var patch OrderEmailTemplateSettingPatch
	if err := json.Unmarshal([]byte(`{
		"templates":{"paid":{"ru-RU":{"subject":" Оплата ","body":" Заказ {{order_no}} оплачен "}}},
		"guest_tip":{"ru-RU":" Гостевой заказ "},
		"fulfillment_attachment_tip":{"ru-RU":" Откройте вложение "}
	}`), &patch); err != nil {
		t.Fatal(err)
	}
	updated, err := ApplyOrderEmailTemplateSettingPatch(legacy, patch)
	if err != nil {
		t.Fatal(err)
	}
	got := DecodeOrderEmailTemplateSetting(EncodeOrderEmailTemplateSetting(updated), defaults)
	paid := ResolveOrderEmailLocaleTemplate(got.Templates.Paid, "")
	if paid.Subject != "Оплата" || paid.Body != "Заказ {{order_no}} оплачен" ||
		ResolveOrderEmailGuestTip(got.GuestTip, "ru") != "Гостевой заказ" ||
		ResolveOrderEmailFulfillmentAttachmentTip(got.FulfillmentAttachmentTip, "ru-RU") != "Откройте вложение" ||
		ResolveOrderEmailLocaleTemplate(got.Templates.Paid, "en-US").Body != "Existing template" {
		t.Fatalf("unexpected persisted email settings: %+v", got)
	}
	*patch.Templates.Paid.RURU.Subject = "  "
	if _, err := ApplyOrderEmailTemplateSettingPatch(got, patch); !errors.Is(err, ErrOrderEmailTemplateConfigInvalid) {
		t.Fatalf("empty Russian subject accepted: %v", err)
	}
}

func TestSMTPTestContentUsesRequestedLanguageAndCustomFields(t *testing.T) {
	subject, body := SMTPTestContent("", "", "")
	if subject != "Проверка настроек SMTP" || !strings.Contains(body, "тестовое письмо") {
		t.Fatalf("unexpected default test mail: %q %q", subject, body)
	}
	subject, body = SMTPTestContent("zh-CN", "", " custom ")
	if subject != "SMTP 配置测试邮件" || body != "custom" {
		t.Fatalf("unexpected custom test mail: %q %q", subject, body)
	}
}

func TestRussianTelegramDefaults(t *testing.T) {
	cfg := DefaultTelegramBotConfig()
	if cfg.DefaultLocale != constants.LocaleRuRU || cfg.Help.Title[cfg.DefaultLocale] == "" || cfg.Help.Intro[cfg.DefaultLocale] == "" {
		t.Fatalf("missing Russian help center: %+v", cfg.Help)
	}
	for _, item := range cfg.Help.Items {
		if item.Title[cfg.DefaultLocale] == "" || item.Summary[cfg.DefaultLocale] == "" || item.Content[cfg.DefaultLocale] == "" {
			t.Errorf("missing Russian help topic %q", item.Key)
		}
	}
	for _, item := range cfg.Menu.Items {
		if item.Label[cfg.DefaultLocale] == "" {
			t.Errorf("missing Russian menu label %q", item.Key)
		}
	}

	legacy := DefaultTelegramBotConfig()
	legacy.DefaultLocale = "en-US"
	delete(legacy.Help.Title, "ru-RU")
	delete(legacy.Help.Items[0].Content, "ru-RU")
	delete(legacy.Menu.Items[0].Label, "ru-RU")
	delete(legacy.Menu.Items[1].Label, "ru-RU")
	legacy.Menu.Items[1].Label["en-US"] = "Custom label"
	legacy.Help.Intro["ru-RU"] = ""
	got := DecodeTelegramBotConfig(EncodeTelegramBotConfig(legacy), cfg)
	if got.DefaultLocale != "en-US" || got.Help.Title["ru-RU"] == "" || got.Help.Items[0].Content["ru-RU"] == "" ||
		got.Menu.Items[0].Label["ru-RU"] == "" || got.Menu.Items[1].Label["ru-RU"] != "" || got.Help.Intro["ru-RU"] != "" {
		t.Fatal("legacy Telegram settings should add Russian only to unchanged built-in texts")
	}
}
