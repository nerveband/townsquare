package server

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nerveband/townsquare/internal/store"
)

func TestSilentTelegramSetting(t *testing.T) {
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := &Server{DB: db}
	ctx := context.Background()
	if s.telegramSilent(ctx) {
		t.Fatal("silent delivery must be opt-in")
	}
	for _, tc := range []struct {
		value  string
		code   int
		silent bool
	}{
		{"1", 200, true}, {"yes", 400, true}, {"0", 200, false},
	} {
		w := httptest.NewRecorder()
		s.saveSettings(w, httptest.NewRequest("PATCH", "/api/v1/settings", strings.NewReader(`{"tg_silent":"`+tc.value+`"}`)))
		if w.Code != tc.code || s.telegramSilent(ctx) != tc.silent {
			t.Fatalf("value %s: %d %s", tc.value, w.Code, w.Body.String())
		}
	}
}
