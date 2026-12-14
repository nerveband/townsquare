package tgbot

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-telegram/bot"
)

func TestSilentText(t *testing.T) {
	for _, silent := range []bool{false, true} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if got := r.FormValue("disable_notification"); (got == "true") != silent {
				t.Errorf("silent=%t: disable_notification=%q", silent, got)
			}
			w.Write([]byte(`{"ok":true,"result":{"message_id":7}}`))
		}))
		defer srv.Close()
		b, err := bot.New("123:test", bot.WithSkipGetMe(), bot.WithServerURL(srv.URL))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := (&Bot{b: b}).Send(context.Background(), "tgbot:123", "Hello", nil, silent); err != nil {
			t.Fatal(err)
		}
	}
}
