package settingsmessaging_test

import (
	"encoding/json"
	"testing"

	"github.com/dujiao-next/internal/constants"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
	settingsmessaging "github.com/dujiao-next/internal/modules/settings/schema/messaging"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

type settingsStore map[string]jsonmap.JSON

func (s settingsStore) GetByKey(key string) (jsonmap.JSON, bool, error) {
	value, ok := s[key]
	return value, ok, nil
}

func (s settingsStore) Upsert(key string, value jsonmap.JSON) (jsonmap.JSON, error) {
	s[key] = value
	return value, nil
}

func TestLegacyTemplatePatchesKeepSavedRussianTranslations(t *testing.T) {
	store := settingsStore{
		constants.SettingKeyNotificationCenterConfig: {
			"default_locale": "zh-TW",
			"templates": map[string]any{
				"order_paid_success": map[string]any{"ru-RU": map[string]any{"title": "Оплата получена"}},
			},
		},
		constants.SettingKeyOrderEmailTemplateConfig: {
			"templates": map[string]any{
				"paid": map[string]any{"ru-RU": map[string]any{"subject": "Спасибо за заказ"}},
			},
			"guest_tip":                  map[string]any{"ru-RU": ""},
			"fulfillment_attachment_tip": map[string]any{"ru-RU": "См. вложение"},
		},
	}
	svc := settingsapp.NewService(store)
	var notification settingsmessaging.NotificationCenterSettingPatch
	if err := json.Unmarshal([]byte(`{"templates":{"order_paid_success":{"zh-TW":{"title":"收到付款"}}}}`), &notification); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PatchNotificationCenterSetting(notification); err != nil {
		t.Fatal(err)
	}
	got, err := svc.GetNotificationCenterSetting()
	if err != nil {
		t.Fatal(err)
	}
	paid := got.Templates.OrderPaidSuccess
	if got.DefaultLocale != "zh-TW" || paid.ZHTW.Title != "收到付款" || paid.RURU.Title != "Оплата получена" {
		t.Fatalf("unexpected notification settings: %s %+v", got.DefaultLocale, paid)
	}

	var email settingsmessaging.OrderEmailTemplateSettingPatch
	if err := json.Unmarshal([]byte(`{
		"templates":{"paid":{"en-US":{"body":"Payment received"}}},
		"guest_tip":{"zh-CN":"访客"},"fulfillment_attachment_tip":{"en-US":"Attached"}
	}`), &email); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PatchOrderEmailTemplateSetting(email); err != nil {
		t.Fatal(err)
	}
	mail, err := svc.GetOrderEmailTemplateSetting()
	if err != nil {
		t.Fatal(err)
	}
	if mail.Templates.Paid.ENUS.Body != "Payment received" || mail.Templates.Paid.RURU.Subject != "Спасибо за заказ" ||
		mail.GuestTip.ZHCN != "访客" || mail.GuestTip.RURU != "" ||
		mail.FulfillmentAttachmentTip.ENUS != "Attached" || mail.FulfillmentAttachmentTip.RURU != "См. вложение" {
		t.Fatal("legacy patch lost or overwrote localized email fields")
	}
}

func TestFlatTelegramSettingsKeepOriginalLanguage(t *testing.T) {
	for _, tc := range []struct{ locale, want string }{{"", "zh-CN"}, {"zh-TW", "zh-TW"}, {"en-US", "en-US"}} {
		old := jsonmap.JSON{"bot_display_name": "Shop", "bot_description": "Description", "welcome_message": "Welcome"}
		if tc.locale != "" {
			old["default_locale"] = tc.locale
		}
		cfg := settingsmessaging.DecodeTelegramBotConfig(settingsmessaging.NormalizeTelegramBotConfigJSON(old), settingsmessaging.DefaultTelegramBotConfig())
		if cfg.DefaultLocale != tc.want || cfg.Basic.Description[tc.want] != "Description" ||
			!cfg.Welcome.Enabled || cfg.Welcome.Message[tc.want] != "Welcome" || cfg.Welcome.Message["ru-RU"] != "" {
			t.Errorf("flat settings with locale %q migrated as %q: %+v", tc.locale, cfg.DefaultLocale, cfg.Welcome)
		}
	}
}

func TestTelegramLegacyClientUpdateRestoresOnlyMissingBuiltinTranslations(t *testing.T) {
	var request settingsmessaging.TelegramBotConfigSetting
	if err := json.Unmarshal([]byte(`{
		"default_locale":"en-US",
		"help":{
			"title":{"zh-CN":"❓ 帮助中心","zh-TW":"❓ 幫助中心","en-US":"❓ Help Center"},
			"items":[{"key":"orders","title":{"en-US":"📦 Order issues"},"content":{"en-US":"Custom guide"}}]
		},
		"menu":{"items":[
			{"key":"my_orders","action":{"type":"builtin"},"label":{"en-US":"📦 My Orders"}},
			{"key":"my_wallet","action":{"type":"builtin"},"label":{"en-US":"Custom"}},
			{"key":"shop_home","action":{"type":"builtin"},"label":{"en-US":"🛍️ Shop Now","ru-RU":""}}
		]}
	}`), &request); err != nil {
		t.Fatal(err)
	}
	svc := settingsapp.NewService(settingsStore{})
	response, err := svc.UpdateTelegramBotConfig(request)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := svc.GetTelegramBotConfig()
	if err != nil {
		t.Fatal(err)
	}
	for name, cfg := range map[string]settingsmessaging.TelegramBotConfigSetting{"response": response, "stored": stored} {
		if len(cfg.Help.Items) != 1 || len(cfg.Menu.Items) < 3 {
			t.Fatalf("%s: missing help or menu items", name)
		}
		if cfg.DefaultLocale != "en-US" || cfg.Help.Title["ru-RU"] != "❓ Справка" ||
			cfg.Help.Items[0].Title["ru-RU"] != "📦 Вопросы о заказах" || cfg.Help.Items[0].Content["ru-RU"] != "" ||
			cfg.Menu.Items[0].Label["ru-RU"] != "📦 Мои заказы" || cfg.Menu.Items[1].Label["ru-RU"] != "" ||
			cfg.Menu.Items[2].Label["ru-RU"] != "" {
			t.Errorf("%s: unexpected translations: %v %v %v", name, cfg.Help.Title, cfg.Help.Items, cfg.Menu.Items[:3])
		}
	}
}
