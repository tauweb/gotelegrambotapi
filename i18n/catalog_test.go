package i18n

import (
	"errors"
	"strings"
	"testing"
)

func TestCatalog(t *testing.T) {
	c, err := Load("EN", strings.NewReader(`{"en":{"hello":"Hi {{.Name}}","help":"Help"},"es":{"hello":"Hola, {{.Name}}"},"es-ES":{"local":"Región"}}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ lang, key, want string }{
		{"ES_es", "local", "Región"}, {"es-ES", "hello", "Hola, Ana"}, {"es-MX", "hello", "Hola, Ana"}, {"es", "help", "Help"}, {"de", "hello", "Hi Ana"}, {"", "help", "Help"},
	} {
		t.Run(tc.lang+tc.key, func(t *testing.T) {
			t.Parallel()
			s, e := c.Text(tc.lang, tc.key, map[string]string{"Name": "Ana"})
			if e != nil || s != tc.want {
				t.Fatal(s, e)
			}
		})
	}
	if _, e := c.Text("es", "missing", nil); !errors.Is(e, ErrMissing) {
		t.Fatal(e)
	}
	if s, e := c.Text("es", "hello", map[string]string{}); e == nil || s != "" {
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
