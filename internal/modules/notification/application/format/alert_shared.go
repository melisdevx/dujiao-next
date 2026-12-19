package format

import (
	"fmt"
	"strings"

	"github.com/dujiao-next/internal/constants"
	settingsstorefront "github.com/dujiao-next/internal/modules/settings/schema/storefront"
)

func thresholdValueByAlertType(setting settingsstorefront.DashboardAlertSetting, alertType string) int64 {
	switch alertType {
	case constants.NotificationAlertTypeOutOfStockProducts:
		return setting.OutOfStockProductsThreshold
	case constants.NotificationAlertTypeLowStockProducts:
		return setting.LowStockThreshold
	case constants.NotificationAlertTypePendingOrders:
		return setting.PendingPaymentOrdersThreshold
	case constants.NotificationAlertTypePaymentsFailed:
		return setting.PaymentsFailedThreshold
	default:
		return 0
	}
}

func isInventoryAlertType(alertType string) bool {
	switch strings.ToLower(strings.TrimSpace(alertType)) {
	case constants.NotificationAlertTypeOutOfStockProducts, constants.NotificationAlertTypeLowStockProducts:
		return true
	default:
		return false
	}
}

func alertTypeLabelByType(locale, alertType string) string {
	switch alertType {
	case constants.NotificationAlertTypeOutOfStockProducts:
		return localizedNotificationText(locale, "售罄商品", "售罄商品", "Out of Stock", "Товары закончились")
	case constants.NotificationAlertTypeLowStockProducts:
		return localizedNotificationText(locale, "低库存商品", "低庫存商品", "Low Stock", "Низкий остаток товаров")
	case constants.NotificationAlertTypePendingOrders:
		return localizedNotificationText(locale, "待支付订单", "待支付訂單", "Pending Payment", "Заказы в ожидании оплаты")
	case constants.NotificationAlertTypePaymentsFailed:
		return localizedNotificationText(locale, "支付失败", "支付失敗", "Payment Failed", "Неудачные платежи")
	default:
		return alertType
	}
}

func notificationAlertLevel(locale, level string) string {
	switch level {
	case "error":
		return localizedNotificationText(locale, "错误", "錯誤", "Error", "Ошибка")
	case "warning":
		return localizedNotificationText(locale, "警告", "警告", "Warning", "Предупреждение")
	}
	return level
}

// Translate only the template copy, keeping the queued codes intact for deduplication.
func localizeAlert(locale string, data map[string]interface{}) {
	switch data["biz_type"] {
	case constants.NotificationBizTypeReconciliation:
		data["alert_type"] = localizedNotificationText(locale, "对账差异", "對帳差異", "Reconciliation discrepancies", "Расхождения при сверке")
		data["alert_level"] = "warning"
		if id, count := toString(data["job_id"]), toString(data["mismatched_count"]); id != "" && count != "" {
			data["alert_value"] = data["mismatched_count"]
			data["message"] = fmt.Sprintf(localizedNotificationText(locale,
				"对账任务 #%s 完成，发现 %s 项差异", "對帳任務 #%s 完成，發現 %s 項差異",
				"Reconciliation #%s complete. Discrepancies found: %s.",
				"Сверка № %s завершена. Найдено расхождений — %s."), id, count)
		}
	case constants.NotificationBizTypeProcurement:
		data["alert_type"] = localizedNotificationText(locale, "采购失败", "採購失敗", "Procurement failed", "Ошибка закупки")
		data["alert_level"] = "error"
		if orderNo := toString(data["local_order_no"]); orderNo != "" && toString(data["message"]) == "" {
			data["message"] = fmt.Sprintf(localizedNotificationText(locale,
				"订单 %s 的上游采购失败。", "訂單 %s 的上游採購失敗。",
				"Could not procure the items for order %s.",
				"Не удалось оформить закупку у поставщика для заказа № %s."), orderNo)
		}
	case constants.NotificationBizTypePaymentCallback:
		switch key := toString(data["alert_type"]); key {
		case "callback_unrecognized":
			data["alert_type"] = localizedNotificationText(locale, "未知支付回调格式", "未知支付回調格式", "Unknown payment callback format", "Неизвестный формат уведомления об оплате")
			data["message"] = localizedNotificationText(locale,
				"支付回调请求无法匹配已支持的回调格式", "支付回調請求無法匹配已支援的回調格式",
				"The payment callback did not match a supported format.",
				"Не удалось распознать формат уведомления от платёжной системы.")
		case "epay_payer_ip_mismatch":
			data["alert_type"] = localizedNotificationText(locale, "易支付 IP 不匹配", "易支付 IP 不相符", "Epay IP mismatch", "Несовпадение IP-адресов в Epay")
			data["message"] = localizedNotificationText(locale,
				"易支付下单 IP 与支付 IP 校验未通过，已拒绝完成订单", "易支付下單 IP 與支付 IP 驗證未通過，已拒絕完成訂單",
				"The checkout and payment IP addresses differ. The order was not completed.",
				"IP-адреса при оформлении и оплате заказа не совпадают. Заказ не завершён.")
		default:
			for _, suffix := range []string{"_callback_handle_failed", "_webhook_handle_failed"} {
				if provider, ok := strings.CutSuffix(key, suffix); ok {
					data["alert_type"] = localizedNotificationText(locale, "支付回调处理失败", "支付回調處理失敗", "Payment callback failed", "Ошибка обработки уведомления об оплате") + " (" + provider + ")"
					break
				}
			}
		}
	}
	if level := toString(data["alert_level"]); level != "" {
		data["alert_level"] = notificationAlertLevel(locale, level)
	}
	for _, key := range []string{"alert_value", "alert_threshold"} {
		if toString(data[key]) == "" {
			data[key] = "—"
		}
	}
}

func NormalizeInventoryAlertTypeKey(value string) string {
	normalized := strings.ToLower(strings.TrimSpace(value))
	inventoryAlertTypes := []string{
		constants.NotificationAlertTypeOutOfStockProducts,
		constants.NotificationAlertTypeLowStockProducts,
	}
	for _, alertType := range inventoryAlertTypes {
		if normalized == strings.ToLower(strings.TrimSpace(alertType)) {
			return alertType
		}
		for _, locale := range constants.SupportedLocales {
			label := strings.ToLower(strings.TrimSpace(alertTypeLabelByType(locale, alertType)))
			if normalized == label {
				return alertType
			}
		}
	}
	return ""
}

func ResolveInventoryAlertTypeKey(data map[string]interface{}) string {
	if len(data) == 0 {
		return ""
	}
	if key := NormalizeInventoryAlertTypeKey(toString(data["alert_type_key"])); key != "" {
		return key
	}
	return NormalizeInventoryAlertTypeKey(toString(data["alert_type"]))
}

func toString(value interface{}) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprintf("%v", value))
}

func formatAlertInterval(locale string, seconds int) string {
	switch {
	case seconds%3600 == 0:
		hours := seconds / 3600
		return localizedNotificationText(locale, fmt.Sprintf("%d 小时", hours), fmt.Sprintf("%d 小時", hours), fmt.Sprintf("%d hours", hours), fmt.Sprintf("%d ч", hours))
	case seconds%60 == 0:
		minutes := seconds / 60
		return localizedNotificationText(locale, fmt.Sprintf("%d 分钟", minutes), fmt.Sprintf("%d 分鐘", minutes), fmt.Sprintf("%d minutes", minutes), fmt.Sprintf("%d мин", minutes))
	default:
		return localizedNotificationText(locale, fmt.Sprintf("%d 秒", seconds), fmt.Sprintf("%d 秒", seconds), fmt.Sprintf("%d seconds", seconds), fmt.Sprintf("%d с", seconds))
	}
}
