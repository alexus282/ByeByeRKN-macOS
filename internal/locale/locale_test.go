package locale

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode"
)

func TestPreferred(t *testing.T) {
	for tag, want := range map[string]string{
		"de-DE,fa-IR,ru-RU": "fa", "ru_RU,en-US": "ru", "EN-gb,fa": "en", "ar,zh": "en", "": "en",
	} {
		if got := Preferred(strings.Split(tag, ",")); got != want {
			t.Errorf("%s: got %q, want %q", tag, got, want)
		}
	}
}

func TestCatalog(t *testing.T) {
	var web map[string][]string
	if err := json.Unmarshal([]byte(WebJSON()), &web); err != nil {
		t.Fatal(err)
	}
	for source, pair := range web {
		if len(pair) != 2 || Text("ru", source) != source {
			t.Errorf("invalid entry %q", source)
			continue
		}
		for i, lang := range []string{"en", "fa"} {
			translated := Text(lang, source)
			if strings.TrimSpace(translated) == "" || translated != pair[i] || strings.ContainsFunc(translated, func(r rune) bool { return unicode.Is(unicode.Cyrillic, r) }) {
				t.Errorf("%s: %q = %q", lang, source, translated)
			}
		}
	}
}

func TestStatusWithParameters(t *testing.T) {
	for _, tc := range []struct{ lang, source, want string }{
		{"en", "Проверяю WARP · QUIC · MTU 1280", "Checking WARP · QUIC · MTU 1280"},
		{"fa", "Подключено · Германия", "متصل · آلمان"},
		{"en", "Нет ответа на пробы WARP. Повтор через 24 с", "No response to WARP checks. Retry in 24 seconds"},
		{"fa", "Повтор через 12 с", "تلاش مجدد پس از 12 ثانیه"},
		{"ru", "Подключено · Германия", "Подключено · Германия"},
	} {
		if got := Text(tc.lang, tc.source); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.lang, got, tc.want)
		}
	}
}
