package i18n

import (
	"errors"
	"strings"
	"testing"
)

func TestCatalog(t *testing.T) {
	c, err := Load("EN", strings.NewReader(`{"en":{"hello":"Hi {{.Name}}","help":"Help"},"ru":{"hello":"Привет, {{.Name}}"},"ru-RU":{"local":"Регион"}}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ lang, key, want string }{
		{"RU_ru", "local", "Регион"}, {"ru-RU", "hello", "Привет, Аня"}, {"ru-KZ", "hello", "Привет, Аня"}, {"ru", "help", "Help"}, {"de", "hello", "Hi Аня"}, {"", "help", "Help"},
	} {
		t.Run(tc.lang+tc.key, func(t *testing.T) {
			t.Parallel()
			s, e := c.Text(tc.lang, tc.key, map[string]string{"Name": "Аня"})
			if e != nil || s != tc.want {
				t.Fatal(s, e)
			}
		})
	}
	if _, e := c.Text("ru", "missing", nil); !errors.Is(e, ErrMissing) {
		t.Fatal(e)
	}
	if s, e := c.Text("ru", "hello", map[string]string{}); e == nil || s != "" {
		t.Fatal(s, e)
	}
}
func TestInvalidCatalog(t *testing.T) {
	for _, input := range []string{`{}`, `{"en":{"hi":"{{"}}`, `{"en":{"hi":"Hi"},"EN":{"hi":"Hi"}}`, `{"en":{"hi":"Hi"}} {}`} {
		if _, e := Load("en", strings.NewReader(input)); e == nil {
			t.Fatal(input)
		}
	}
}
