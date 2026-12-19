package settingsapp

import (
	"encoding/json"
	"testing"

	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/constants"
	settingsmessaging "github.com/dujiao-next/internal/modules/settings/schema/messaging"
	settingssecurity "github.com/dujiao-next/internal/modules/settings/schema/security"
)

func TestNormalizeTelegramAuthSetting(t *testing.T) {
	setting := settingssecurity.NormalizeTelegramAuthSetting(settingssecurity.TelegramAuthSetting{
		BotUsername:        " @demo_bot ",
		MiniAppURL:         " https://example.com/mini-app ",
		LoginExpireSeconds: 0,
		ReplayTTLSeconds:   10,
	})

	if setting.BotUsername != "demo_bot" {
		t.Fatalf("expected normalized username demo_bot, got %q", setting.BotUsername)
	}
	if setting.LoginExpireSeconds != 300 {
		t.Fatalf("expected default login expire 300, got %d", setting.LoginExpireSeconds)
	}
	if setting.MiniAppURL != "https://example.com/mini-app" {
		t.Fatalf("expected normalized mini app url, got %q", setting.MiniAppURL)
	}
	if setting.ReplayTTLSeconds != 60 {
		t.Fatalf("expected minimum replay ttl 60, got %d", setting.ReplayTTLSeconds)
	}
}

func TestPatchTelegramAuthSettingKeepsTokenWhenEmpty(t *testing.T) {
	repo := newMockSettingRepo()
	svc := NewService(repo)

	defaultCfg := config.TelegramAuthConfig{
		Enabled:            true,
		BotUsername:        "demo_bot",
		BotToken:           "secret-token",
		LoginExpireSeconds: 300,
		ReplayTTLSeconds:   300,
	}

	updated, err := svc.PatchTelegramAuthSetting(defaultCfg, settingssecurity.TelegramAuthSettingPatch{
		BotUsername:        ptrString("@new_bot"),
		BotToken:           ptrString(""),
		MiniAppURL:         ptrString(" https://example.com/mini-app "),
		LoginExpireSeconds: ptrInt(600),
		ReplayTTLSeconds:   ptrInt(900),
	})
	if err != nil {
		t.Fatalf("patch telegram auth setting failed: %v", err)
	}
	if updated.BotToken != "secret-token" {
		t.Fatalf("expected keep token secret-token, got %q", updated.BotToken)
	}
	if updated.BotUsername != "new_bot" {
		t.Fatalf("expected normalized username new_bot, got %q", updated.BotUsername)
	}
	if updated.MiniAppURL != "https://example.com/mini-app" {
		t.Fatalf("expected normalized mini app url, got %q", updated.MiniAppURL)
	}

	saved, ok := repo.store[constants.SettingKeyTelegramAuthConfig]
	if !ok {
		t.Fatalf("telegram auth setting was not saved")
	}
	if saved["bot_token"] != "secret-token" {
		t.Fatalf("expected saved token keep old value, got %v", saved["bot_token"])
	}
	if saved["mini_app_url"] != "https://example.com/mini-app" {
		t.Fatalf("expected saved mini app url, got %v", saved["mini_app_url"])
	}
}

func TestValidateTelegramAuthSetting(t *testing.T) {
	valid := settingssecurity.NormalizeTelegramAuthSetting(settingssecurity.TelegramAuthSetting{
		Enabled:            true,
		BotUsername:        "demo_bot",
		BotToken:           "secret",
		LoginExpireSeconds: 300,
		ReplayTTLSeconds:   300,
	})
	if err := settingssecurity.ValidateTelegramAuthSetting(valid); err != nil {
		t.Fatalf("expected valid telegram auth config, got error: %v", err)
	}

	invalid := valid
	invalid.BotToken = ""
	if err := settingssecurity.ValidateTelegramAuthSetting(invalid); err == nil {
		t.Fatal("expected validation error when enabled and token missing")
	}
}

func ptrInt(value int) *int {
	return &value
}

func TestTelegramLoginModeDetection(t *testing.T) {
	cases := []struct {
		name    string
		setting settingssecurity.TelegramAuthSetting
		want    settingssecurity.TelegramLoginMode
	}{
		{"disabled", settingssecurity.TelegramAuthSetting{Enabled: false, BotToken: "1:abc", ClientSecret: "s", OIDCRedirectURI: "https://x/cb"}, settingssecurity.TelegramLoginModeDisabled},
		{"widget", settingssecurity.TelegramAuthSetting{Enabled: true, BotUsername: "bot", BotToken: "1:abc"}, settingssecurity.TelegramLoginModeWidget},
		{"oidc", settingssecurity.TelegramAuthSetting{Enabled: true, BotUsername: "bot", BotToken: "123:abc", ClientSecret: "s", OIDCRedirectURI: "https://x/cb"}, settingssecurity.TelegramLoginModeOIDC},
		{"oidc-missing-redirect-falls-back-widget", settingssecurity.TelegramAuthSetting{Enabled: true, BotUsername: "bot", BotToken: "1:abc", ClientSecret: "s"}, settingssecurity.TelegramLoginModeWidget},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := settingssecurity.ResolveTelegramLoginMode(settingssecurity.NormalizeTelegramAuthSetting(tc.setting)); got != tc.want {
				t.Fatalf("mode = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestTelegramAuthSettingMaskIncludesOIDC(t *testing.T) {
	masked := settingssecurity.MaskTelegramAuthSettingForAdmin(settingssecurity.NormalizeTelegramAuthSetting(settingssecurity.TelegramAuthSetting{
		Enabled: true, BotUsername: "bot", BotToken: "123:abc", ClientSecret: "secret", OIDCRedirectURI: "https://x/auth/telegram/callback",
	}))
	if masked["client_secret"] != "" {
		t.Fatalf("client_secret should be masked, got %v", masked["client_secret"])
	}
	if masked["has_client_secret"] != true {
		t.Fatalf("has_client_secret should be true")
	}
	if masked["oidc_redirect_uri"] != "https://x/auth/telegram/callback" {
		t.Fatalf("oidc_redirect_uri mismatch: %v", masked["oidc_redirect_uri"])
	}
	if masked["mode"] != string(settingssecurity.TelegramLoginModeOIDC) {
		t.Fatalf("mode = %v, want oidc", masked["mode"])
	}
}

func TestValidateTelegramAuthSettingRequiresRedirectWhenSecretSet(t *testing.T) {
	err := settingssecurity.ValidateTelegramAuthSetting(settingssecurity.TelegramAuthSetting{Enabled: true, BotUsername: "bot", BotToken: "123:abc", ClientSecret: "secret"})
	if err == nil {
		t.Fatalf("expected error when client_secret set without oidc_redirect_uri")
	}
}

func TestTelegramAuthSettingPatchClientSecretEmptyKeepsExisting(t *testing.T) {
	cur := settingssecurity.NormalizeTelegramAuthSetting(settingssecurity.TelegramAuthSetting{Enabled: true, BotUsername: "bot", BotToken: "123:abc", ClientSecret: "old", OIDCRedirectURI: "https://x/auth/telegram/callback"})
	empty := ""
	next := settingssecurity.ApplyTelegramAuthSettingPatch(cur, settingssecurity.TelegramAuthSettingPatch{ClientSecret: &empty})
	if next.ClientSecret != "old" {
		t.Fatalf("empty client_secret patch should keep existing, got %q", next.ClientSecret)
	}
	val := "new"
	next2 := settingssecurity.ApplyTelegramAuthSettingPatch(cur, settingssecurity.TelegramAuthSettingPatch{ClientSecret: &val})
	if next2.ClientSecret != "new" {
		t.Fatalf("client_secret should update to new, got %q", next2.ClientSecret)
	}
}

func TestTelegramAuthSettingPatchClearingRedirectAlsoClearsClientSecret(t *testing.T) {
	cur := settingssecurity.NormalizeTelegramAuthSetting(settingssecurity.TelegramAuthSetting{Enabled: true, BotUsername: "bot", BotToken: "123:abc", ClientSecret: "secret", OIDCRedirectURI: "https://x/auth/telegram/callback"})
	empty := ""
	next := settingssecurity.ApplyTelegramAuthSettingPatch(cur, settingssecurity.TelegramAuthSettingPatch{OIDCRedirectURI: &empty})
	if next.OIDCRedirectURI != "" || next.ClientSecret != "" {
		t.Fatalf("clearing oidc_redirect_uri should also clear client_secret, got redirect=%q secret=%q", next.OIDCRedirectURI, next.ClientSecret)
	}
	if err := settingssecurity.ValidateTelegramAuthSetting(next); err != nil {
		t.Fatalf("setting should be valid (widget mode) after clearing, got %v", err)
	}
	// 仅更新（非清空）回调地址时 client_secret 保留
	other := "https://y/auth/telegram/callback"
	next2 := settingssecurity.ApplyTelegramAuthSettingPatch(cur, settingssecurity.TelegramAuthSettingPatch{OIDCRedirectURI: &other})
	if next2.ClientSecret != "secret" {
		t.Fatalf("updating (not clearing) redirect should keep client_secret, got %q", next2.ClientSecret)
	}
}

func TestTelegramBotUpdatePreservesOmittedRussianAndAllowsClearing(t *testing.T) {
	svc := NewService(newMockSettingRepo())
	const ru = constants.LocaleRuRU
	cfg := settingsmessaging.DefaultTelegramBotConfig()
	cfg.Basic.Description[ru] = "Описание"
	cfg.Welcome.Message[ru] = "Добро пожаловать"
	cfg.Help.Title[ru] = "Помощь"
	cfg.Help.Items[1].Content[ru] = "Проверьте заказ"
	cfg.Menu.Items[1].Label[ru] = "Заказы"
	cfg.Menu.Items[0].Label[ru] = ""
	if _, err := svc.UpdateTelegramBotConfig(cfg); err != nil {
		t.Fatal(err)
	}
	var legacy settingsmessaging.TelegramBotConfigSetting
	if err := json.Unmarshal([]byte(`{
		"default_locale":"en-US",
		"basic":{"description":{"en-US":"Edited"}},
		"welcome":{"message":{"en-US":"Welcome"}},
		"help":{"title":{"en-US":"❓ Help Center"},"items":[{"key":"orders","content":{"en-US":"Orders"}}]},
		"menu":{"items":[{"key":"my_orders","label":{"en-US":"📦 My Orders"}},{"key":"shop_home","label":{"en-US":"🛍️ Shop Now"}}]}
	}`), &legacy); err != nil {
		t.Fatal(err)
	}
	updated, err := svc.UpdateTelegramBotConfig(legacy)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := svc.GetTelegramBotConfig()
	if err != nil {
		t.Fatal(err)
	}
	for _, got := range []settingsmessaging.TelegramBotConfigSetting{updated, stored} {
		if got.ConfigVersion != 2 || got.DefaultLocale != "en-US" || got.Basic.Description["en-US"] != "Edited" ||
			got.Basic.Description[ru] != "Описание" || got.Welcome.Message[ru] != "Добро пожаловать" ||
			got.Help.Title[ru] != "Помощь" || len(got.Help.Items) != 1 || got.Help.Items[0].Content[ru] != "Проверьте заказ" ||
			got.Menu.Items[0].Label[ru] != "Заказы" || got.Menu.Items[1].Label[ru] != "" {
			t.Fatalf("legacy update lost translations: %+v", got)
		}
	}
	stored.Basic.Description[ru] = ""
	stored.Welcome.Message[ru] = "Привет"
	stored.Help.Title[ru] = ""
	stored.Help.Items[0].Content[ru] = ""
	stored.Menu.Items[0].Label[ru] = ""
	if _, err := svc.UpdateTelegramBotConfig(stored); err != nil {
		t.Fatal(err)
	}
	got, err := svc.GetTelegramBotConfig()
	if err != nil {
		t.Fatal(err)
	}
	if got.ConfigVersion != 3 || got.Basic.Description[ru] != "" || got.Welcome.Message[ru] != "Привет" ||
		got.Help.Title[ru] != "" || got.Help.Items[0].Content[ru] != "" || got.Menu.Items[0].Label[ru] != "" {
		t.Fatalf("explicit edits not applied: %+v", got)
	}
}
