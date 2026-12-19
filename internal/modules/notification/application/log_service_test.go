package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/dujiao-next/internal/constants"
	dashboard "github.com/dujiao-next/internal/modules/dashboard/contract"
	"github.com/dujiao-next/internal/modules/notification/application/format"
	"github.com/dujiao-next/internal/modules/notification/contract"
	"github.com/dujiao-next/internal/modules/notification/domain"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	settingsmessaging "github.com/dujiao-next/internal/modules/settings/schema/messaging"
	settingsstorefront "github.com/dujiao-next/internal/modules/settings/schema/storefront"
	"github.com/dujiao-next/internal/queue"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

type notificationSettingsStub struct {
	notification settingsmessaging.NotificationCenterSetting
	dashboard    settingsstorefront.DashboardSetting
}

func (s notificationSettingsStub) GetNotificationCenterSetting() (settingsmessaging.NotificationCenterSetting, error) {
	return s.notification, nil
}

func (s notificationSettingsStub) GetDashboardSetting() (settingsstorefront.DashboardSetting, error) {
	return s.dashboard, nil
}

type notificationEmailStub struct{}

func (notificationEmailStub) SendCustomEmail(recipient, _, _ string) error {
	if strings.Contains(recipient, "failure") {
		return errors.New("simulated email failure")
	}
	return nil
}

type telegramRecorder struct {
	message string
}

func (r *telegramRecorder) SendMessage(_ context.Context, _, message string) error {
	r.message = message
	return nil
}

type notificationFeishuCall struct {
	appID         string
	appSecret     string
	receiveIDType string
	receiveID     string
	message       string
}

type notificationFeishuStub struct {
	calls []notificationFeishuCall
}

func (s *notificationFeishuStub) SendMessage(_ context.Context, appID, appSecret, receiveIDType, receiveID, message string) error {
	s.calls = append(s.calls, notificationFeishuCall{
		appID:         appID,
		appSecret:     appSecret,
		receiveIDType: receiveIDType,
		receiveID:     receiveID,
		message:       message,
	})
	if strings.Contains(receiveID, "failure") {
		return errors.New("simulated feishu failure")
	}
	return nil
}

type notificationLogRepositoryStub struct {
	items []domain.NotificationLog
}

func (r *notificationLogRepositoryStub) Create(item *domain.NotificationLog) error {
	if item != nil {
		copy := *item
		copy.ID = uint(len(r.items) + 1)
		r.items = append(r.items, copy)
	}
	return nil
}

func (r *notificationLogRepositoryStub) ListAdmin(filter contract.LogListFilter) ([]domain.NotificationLog, int64, error) {
	result := make([]domain.NotificationLog, 0, len(r.items))
	for _, item := range r.items {
		if filter.EventType != "" && item.EventType != filter.EventType {
			continue
		}
		if filter.IsTest != nil && item.IsTest != *filter.IsTest {
			continue
		}
		result = append(result, item)
	}
	return result, int64(len(result)), nil
}

func setupLogService(t *testing.T) (*Service, *LogService) {
	t.Helper()
	logService := NewLogService(&notificationLogRepositoryStub{})
	setting := settingsmessaging.NotificationCenterSetting{
		DefaultLocale: constants.LocaleEnUS,
		Scenes: settingsmessaging.NotificationSceneSetting{
			OrderPaidSuccess: true,
			ExceptionAlert:   true,
		},
		Channels: settingsmessaging.NotificationChannelsSetting{
			Email: settingsmessaging.NotificationChannelSetting{
				Enabled:    true,
				Recipients: []string{"success@example.com", "failure@example.com"},
			},
		},
		Templates: settingsmessaging.NotificationTemplatesSetting{
			OrderPaidSuccess: settingsmessaging.NotificationSceneTemplate{
				ENUS: settingsmessaging.NotificationLocalizedTemplate{
					Title: "Order {{order_no}}",
					Body:  "Customer {{customer_email}}",
				},
			},
			ExceptionAlert: settingsmessaging.NotificationSceneTemplate{
				ENUS: settingsmessaging.NotificationLocalizedTemplate{
					Title: "Alert {{message}}",
					Body:  "{{message}}",
				},
			},
		},
	}
	service := NewService(notificationSettingsStub{notification: setting}, notificationEmailStub{}, nil, nil, logService, nil, nil)
	return service, logService
}

func TestServiceSendTestRecordsSuccessLog(t *testing.T) {
	service, logService := setupLogService(t)
	if err := service.SendTest(context.Background(), contract.TestSendInput{
		Channel: "email",
		Target:  "success@example.com",
		Scene:   constants.NotificationEventOrderPaidSuccess,
		Locale:  constants.LocaleEnUS,
	}); err != nil {
		t.Fatalf("SendTest failed: %v", err)
	}

	isTest := true
	items, total, err := logService.ListForAdmin(contract.LogListFilter{
		Page: 1, PageSize: 10, EventType: constants.NotificationEventOrderPaidSuccess, IsTest: &isTest,
	})
	if err != nil {
		t.Fatalf("list notification logs failed: %v", err)
	}
	if total != 1 || len(items) != 1 {
		t.Fatalf("expected 1 test log, total=%d len=%d", total, len(items))
	}
	if items[0].Status != notificationLogStatusSuccess || !items[0].IsTest {
		t.Fatalf("unexpected log: %#v", items[0])
	}
	if !strings.Contains(items[0].Title, "DJ202603230001") {
		t.Fatalf("title should include sample order no, got %s", items[0].Title)
	}
}

func TestOrderSummaryUsesCatalogFallbacks(t *testing.T) {
	items := []orderdomain.OrderItem{{
		TitleJSON:       jsonmap.JSON{"ru": "Подписка", "zh-CN": "订阅", "en-US": "Subscription"},
		SKUSnapshotJSON: jsonmap.JSON{"spec_values": map[string]any{"ru-RU": "Месяц", "zh-CN": "一个月"}},
		Quantity:        1, FulfillmentType: constants.FulfillmentTypeManual,
	}}
	for locale, want := range map[string]string{
		"ru-RU": "Подписка / Месяц", "zh-HK": "订阅 / 一个月", "en-GB": "Subscription / Месяц",
	} {
		got, _, _ := format.BuildOrderItemSummaries(items, locale)
		if !strings.Contains(got, want) {
			t.Errorf("summary for %q = %q, want %q", locale, got, want)
		}
	}
}

func TestRussianOrderSummary(t *testing.T) {
	items := []orderdomain.OrderItem{
		{
			TitleJSON:       jsonmap.JSON{"ru-RU": "Подписка", "zh-CN": "订阅"},
			SKUSnapshotJSON: jsonmap.JSON{"spec_values": map[string]any{"ru-RU": "На месяц", "en-US": "Monthly"}},
			Quantity:        2, FulfillmentType: constants.FulfillmentTypeAuto,
		},
		{
			TitleJSON: jsonmap.JSON{"en-US": "Legacy"}, Quantity: 1,
			FulfillmentType: constants.FulfillmentTypeUpstream,
		},
	}
	all, pending, counts := format.BuildOrderItemSummaries(items, "")
	if !strings.Contains(all, "Подписка / На месяц x2 [Автоматическая выдача]") ||
		!strings.Contains(pending, "Legacy x1 [Выдача через поставщика]") || strings.Contains(pending, "Подписка") {
		t.Fatalf("unexpected summaries: %q %q", all, pending)
	}
	if summary := format.BuildDeliverySummary("ru", counts); !strings.Contains(summary, "через поставщика — 1") {
		t.Fatalf("unexpected delivery summary: %q", summary)
	}
}

func TestRussianInventoryAndPaymentAlerts(t *testing.T) {
	settings := settingsmessaging.NotificationCenterDefaultSetting()
	settings.PaymentOrderAlertIntervalSeconds = 3600
	dashboardSettings := settingsstorefront.DashboardSetting{
		Alert: settingsstorefront.DashboardAlertSetting{
			LowStockThreshold: 5, OutOfStockProductsThreshold: 1,
			PendingPaymentOrdersThreshold: 2, PaymentsFailedThreshold: 3,
		},
	}
	payload := queue.NotificationDispatchPayload{EventType: constants.NotificationEventExceptionAlertCheck}
	inventory := format.BuildInventoryAlertDispatchPayloads(settings, dashboardSettings, payload, []dashboard.InventoryAlertRow{
		{ProductID: 1, AlertType: constants.NotificationAlertTypeOutOfStockProducts, ProductTitleJSON: jsonmap.JSON{"ru-RU": "Подписка"}},
		{ProductID: 2, AlertType: constants.NotificationAlertTypeLowStockProducts, AvailableStock: 2},
	})
	payments := format.BuildPaymentOrderAlertDispatchPayloads(settings, dashboardSettings, payload, dashboard.PaymentOrderAlertCountsRow{
		PendingPaymentOrders: 4, PaymentsFailed: 3,
	})
	if len(inventory) != 2 || len(payments) != 2 {
		t.Fatalf("unexpected alert counts: %d, %d", len(inventory), len(payments))
	}
	for _, alert := range inventory {
		data := alert.Data
		if format.NormalizeInventoryAlertTypeKey(fmt.Sprint(data["alert_type"])) != data["alert_type_key"] ||
			!strings.Contains(fmt.Sprint(data["message"]), "30 мин") || !strings.Contains(fmt.Sprint(data["affected_items_summary"]), "Остаток") {
			t.Errorf("unexpected inventory alert: %v", data)
		}
	}
	for _, alert := range payments {
		variables := format.BuildTemplateVariables(alert)
		if variables["alert_level"] != "Предупреждение" || alert.Data["alert_level"] != "warning" ||
			!strings.Contains(fmt.Sprint(variables["message"]), "1 ч") {
			t.Errorf("unexpected payment alert: %v", variables)
		}
	}
}

func TestRussianExceptionAlertVariables(t *testing.T) {
	for _, tc := range []struct {
		biz  string
		data map[string]any
		want string
	}{
		{constants.NotificationBizTypeReconciliation, map[string]any{"job_id": 18, "mismatched_count": 7}, "Сверка № 18"},
		{constants.NotificationBizTypeProcurement, map[string]any{"local_order_no": "DJ123"}, "у поставщика для заказа № DJ123"},
		{constants.NotificationBizTypePaymentCallback, map[string]any{"alert_type": "callback_unrecognized", "alert_level": "warning"}, "формат уведомления"},
	} {
		vars := format.BuildTemplateVariables(queue.NotificationDispatchPayload{
			EventType: constants.NotificationEventExceptionAlert, BizType: tc.biz, Data: tc.data,
		})
		if !strings.Contains(fmt.Sprint(vars["message"]), tc.want) || vars["alert_type"] == nil || vars["alert_type"] == "" {
			t.Errorf("unexpected exception alert: %v", vars)
		}
	}
}

func TestTelegramAlertUsesRecipientLanguage(t *testing.T) {
	settings := settingsmessaging.NotificationCenterDefaultSetting()
	settings.DefaultLocale = "zh-TW"
	settings.Channels.Telegram = settingsmessaging.NotificationChannelSetting{Enabled: true, Recipients: []string{"12345"}}
	recorder := &telegramRecorder{}
	service := NewService(notificationSettingsStub{notification: settings}, nil, nil, nil, nil, recorder, nil)
	for _, tc := range []struct{ locale, level, reconciliation, procurement, callback string }{
		{"ru", "Предупреждение", "Сверка № 18", "для заказа № DJ123", "формат уведомления"},
		{"en-US", "Warning", "Reconciliation #18", "order DJ123", "payment callback"},
		{"zh-CN", "警告", "对账任务 #18", "订单 DJ123", "支付回调"},
		{"", "警告", "對帳任務 #18", "訂單 DJ123", "支付回調"},
	} {
		for _, event := range []struct {
			biz  string
			data map[string]any
			want string
		}{
			{constants.NotificationBizTypeReconciliation, map[string]any{"job_id": 18, "mismatched_count": 7, "message": "对账任务 #18 完成，发现 7 项差异"}, tc.reconciliation},
			{constants.NotificationBizTypeProcurement, map[string]any{"local_order_no": "DJ123"}, tc.procurement},
			{constants.NotificationBizTypePaymentCallback, map[string]any{"alert_level": "warning", "alert_type": "callback_unrecognized", "message": "支付回调请求无法匹配已支持的回调格式"}, tc.callback},
		} {
			payload := queue.NotificationDispatchPayload{EventType: constants.NotificationEventExceptionAlert, BizType: event.biz, Locale: tc.locale, Force: true, Data: event.data}
			if err := service.Dispatch(t.Context(), payload); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(recorder.message, event.want) || (event.biz != constants.NotificationBizTypeProcurement && !strings.Contains(recorder.message, tc.level)) {
				t.Errorf("%q %s: %q", tc.locale, event.biz, recorder.message)
			}
		}
	}
}

func TestTelegramTitleOnlyNotificationIsSentOnce(t *testing.T) {
	settings := settingsmessaging.NotificationCenterDefaultSetting()
	settings.Channels.Telegram = settingsmessaging.NotificationChannelSetting{Enabled: true, Recipients: []string{"12345"}}
	settings.Templates.OrderPaidSuccess.RURU = settingsmessaging.NotificationLocalizedTemplate{Title: "Заказ {{order_no}}", Body: "{{missing}}"}
	recorder := &telegramRecorder{}
	service := NewService(notificationSettingsStub{notification: settings}, nil, nil, nil, nil, recorder, nil)
	if err := service.Dispatch(t.Context(), queue.NotificationDispatchPayload{
		EventType: constants.NotificationEventOrderPaidSuccess, Force: true, Data: map[string]any{"order_no": "DJ1"},
	}); err != nil {
		t.Fatal(err)
	}
	if recorder.message != "Заказ DJ1" {
		t.Errorf("unexpected Telegram message: %q", recorder.message)
	}
}

func TestTelegramEmptyTemplateFallbacks(t *testing.T) {
	settings := settingsmessaging.NotificationCenterDefaultSetting()
	settings.Templates.OrderPaidSuccess = settingsmessaging.NotificationSceneTemplate{}
	settings.Channels.Telegram = settingsmessaging.NotificationChannelSetting{Enabled: true, Recipients: []string{"12345"}}
	recorder := &telegramRecorder{}
	service := NewService(notificationSettingsStub{notification: settings}, nil, nil, nil, nil, recorder, nil)
	for _, tc := range []struct{ locale, test, live string }{
		{"ru-RU", "Тестовое уведомление", "Уведомление"},
		{"en-US", "Notification Test", "Notification"},
		{"zh-CN", "测试通知", "通知"},
		{"zh-TW", "測試通知", "通知"},
	} {
		if err := service.SendTest(t.Context(), contract.TestSendInput{
			Channel: "telegram", Target: "12345", Scene: constants.NotificationEventOrderPaidSuccess, Locale: tc.locale,
		}); err != nil {
			t.Fatal(err)
		}
		if recorder.message != tc.test {
			t.Errorf("test %s: %q", tc.locale, recorder.message)
		}
		if err := service.Dispatch(t.Context(), queue.NotificationDispatchPayload{
			EventType: constants.NotificationEventOrderPaidSuccess, Force: true, Locale: tc.locale,
		}); err != nil {
			t.Fatal(err)
		}
		if recorder.message != tc.live {
			t.Errorf("live %s: %q", tc.locale, recorder.message)
		}
	}
}

func TestRussianNotificationsUseConfiguredLocaleAndAllowOverrides(t *testing.T) {
	settings := settingsmessaging.NotificationCenterDefaultSetting()
	settings.Channels.Email = settingsmessaging.NotificationChannelSetting{Enabled: true, Recipients: []string{"shop@example.test"}}
	logs := &notificationLogRepositoryStub{}
	service := NewService(notificationSettingsStub{notification: settings}, notificationEmailStub{}, nil, nil, NewLogService(logs), nil, nil)
	for scene, text := range map[string]string{
		constants.NotificationEventOrderPaidSuccess:         "Автоматическая выдача",
		constants.NotificationEventManualFulfillmentPending: "Ручная выдача",
		constants.NotificationEventWalletRechargeSuccess:    "Сумма: 100.00 USD",
		constants.NotificationEventExceptionAlert:           "Низкий остаток товаров",
	} {
		if err := service.SendTest(t.Context(), contract.TestSendInput{
			Channel: "email", Target: "shop@example.test", Scene: scene,
		}); err != nil {
			t.Fatal(err)
		}
		log := logs.items[len(logs.items)-1]
		if log.Locale != "ru-RU" || !strings.Contains(log.Body, text) || strings.Contains(log.Body, "paid") {
			t.Errorf("unexpected %s sample: %q %q", scene, log.Title, log.Body)
		}
	}
	payload := queue.NotificationDispatchPayload{
		EventType: constants.NotificationEventManualFulfillmentPending, Force: true,
		Data: map[string]any{"order_status": "paid", "order_no": "DJ123"},
	}
	for _, tc := range []struct{ locale, title, status string }{
		{"", "Заказ ожидает ручной выдачи", "оплачен"},
		{"en-US", "Manual Fulfillment Required", "paid"},
		{"zh-CN", "待人工交付订单提醒", "已支付"},
		{"zh-HK", "待人工交付訂單提醒", "已支付"},
	} {
		payload.Locale = tc.locale
		if err := service.Dispatch(t.Context(), payload); err != nil {
			t.Fatal(err)
		}
		log := logs.items[len(logs.items)-1]
		if log.Title != tc.title || !strings.Contains(strings.ToLower(log.Body), tc.status) || payload.Data["order_status"] != "paid" {
			t.Errorf("unexpected dispatch: %q %q", log.Title, log.Body)
		}
	}
}

func TestServiceDispatchSingleEventRecordsPerRecipientResult(t *testing.T) {
	service, logService := setupLogService(t)
	setting, err := service.settingService.GetNotificationCenterSetting()
	if err != nil {
		t.Fatalf("get notification center setting failed: %v", err)
	}
	dispatchErr := service.dispatchSingleEvent(context.Background(), setting, queue.NotificationDispatchPayload{
		EventType: constants.NotificationEventOrderPaidSuccess,
		BizType:   constants.NotificationBizTypeOrder,
		BizID:     88,
		Locale:    constants.LocaleEnUS,
		Force:     true,
		Data: map[string]interface{}{
			"order_no":       "DJ-LOG-88",
			"customer_email": "member@example.com",
		},
	})
	if !errors.Is(dispatchErr, contract.ErrSendFailed) {
		t.Fatalf("expected send failure, got %v", dispatchErr)
	}

	items, total, err := logService.ListForAdmin(contract.LogListFilter{Page: 1, PageSize: 10, EventType: constants.NotificationEventOrderPaidSuccess})
	if err != nil {
		t.Fatalf("list notification logs failed: %v", err)
	}
	if total != 2 || len(items) != 2 {
		t.Fatalf("expected 2 recipient logs, total=%d len=%d", total, len(items))
	}
	statuses := map[string]string{}
	for _, item := range items {
		statuses[item.Recipient] = item.Status
	}
	if statuses["success@example.com"] != notificationLogStatusSuccess {
		t.Fatalf("success recipient status mismatch: %v", statuses)
	}
	if statuses["failure@example.com"] != notificationLogStatusFailed {
		t.Fatalf("failure recipient status mismatch: %v", statuses)
	}
}

func TestServiceDispatchSingleEventSendsFeishuAndRecordsEachRecipient(t *testing.T) {
	logService := NewLogService(&notificationLogRepositoryStub{})
	feishuSender := &notificationFeishuStub{}
	setting := settingsmessaging.NotificationCenterDefaultSetting()
	setting.DefaultLocale = constants.LocaleZhCN
	setting.Channels.Feishu = settingsmessaging.FeishuNotificationChannelSetting{
		Enabled:       true,
		AppID:         "cli_demo",
		AppSecret:     "secret",
		ReceiveIDType: settingsmessaging.FeishuReceiveIDTypeChatID,
		Recipients:    []string{"oc_success", "oc_failure"},
	}
	service := NewService(notificationSettingsStub{notification: setting}, nil, nil, nil, logService, nil, feishuSender)

	err := service.dispatchSingleEvent(context.Background(), setting, queue.NotificationDispatchPayload{
		EventType: constants.NotificationEventOrderPaidSuccess,
		BizType:   constants.NotificationBizTypeOrder,
		BizID:     99,
		Locale:    constants.LocaleZhCN,
		Force:     true,
		Data: map[string]interface{}{
			"order_no":       "DJ-FEISHU-99",
			"customer_email": "member@example.com",
		},
	})
	if !errors.Is(err, contract.ErrSendFailed) {
		t.Fatalf("expected one feishu failure, got %v", err)
	}
	if len(feishuSender.calls) != 2 {
		t.Fatalf("expected two feishu calls, got %d", len(feishuSender.calls))
	}
	firstCall := feishuSender.calls[0]
	if firstCall.appID != "cli_demo" || firstCall.appSecret != "secret" || firstCall.receiveIDType != settingsmessaging.FeishuReceiveIDTypeChatID {
		t.Fatalf("unexpected feishu credentials or id type: %#v", firstCall)
	}
	if !strings.Contains(firstCall.message, "DJ-FEISHU-99") {
		t.Fatalf("rendered feishu message missing order number: %q", firstCall.message)
	}

	items, total, listErr := logService.ListForAdmin(contract.LogListFilter{
		Page: 1, PageSize: 10, Channel: constants.NotificationChannelFeishu,
	})
	if listErr != nil {
		t.Fatalf("list feishu notification logs: %v", listErr)
	}
	if total != 2 || len(items) != 2 {
		t.Fatalf("expected two feishu logs, total=%d len=%d", total, len(items))
	}
	statuses := map[string]string{}
	for _, item := range items {
		statuses[item.Recipient] = item.Status
	}
	if statuses["oc_success"] != notificationLogStatusSuccess || statuses["oc_failure"] != notificationLogStatusFailed {
		t.Fatalf("unexpected feishu log statuses: %#v", statuses)
	}
}
