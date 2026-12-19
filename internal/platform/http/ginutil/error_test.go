package ginutil

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dujiao-next/internal/platform/http/response"
	"github.com/gin-gonic/gin"
)

func TestRespondBindErrorLocalizesFieldsAndLength(t *testing.T) {
	for _, tc := range []struct{ lang, browser, body, want string }{
		{"", "", `{}`, "Электронная почта: обязательное поле"},
		{"ru-RU", "en-US", `{"email":"ok","amount":"1234"}`, "Сумма: максимальная длина в символах — 3"},
		{"", "fr, zh-HK;q=0.8", `{"email":"ok","amount":"1234"}`, "金額: 最多 3 個字元"},
		{"", "en-US", `{"email":"ok","quantity":4}`, "Quantity: maximum is 3"},
		{"ru", "", `{"email":"ok","request_id":"?!"}`, "Идентификатор запроса: укажите UUID или используйте только буквы и цифры"},
		{"", "zh-CN", `{}`, "邮箱: 不能为空"},
		{"", "", `{"email":"ok","ids":[]}`, "Идентификаторы: минимальное количество элементов — 1"},
		{"", "", `{`, "Неверные параметры запроса"},
	} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
		c.Request.Header.Set("X-Lang", tc.lang)
		c.Request.Header.Set("Accept-Language", tc.browser)
		var req struct {
			IDs       []uint `json:"ids" binding:"omitempty,min=1"`
			Email     string `json:"email" binding:"required"`
			Amount    string `json:"amount" binding:"max=3"`
			Quantity  int    `json:"quantity" binding:"max=3"`
			RequestID string `json:"request_id" binding:"omitempty,alphanumunicode|uuid"`
		}
		err := c.ShouldBindJSON(&req)
		if err == nil {
			t.Fatalf("unexpectedly accepted %s", tc.body)
		}
		RespondBindError(c, err)
		var got response.Response
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got.StatusCode != response.CodeBadRequest || got.Msg != tc.want {
			t.Errorf("for %s got %s, want %q", tc.body, w.Body, tc.want)
		}
	}
}
