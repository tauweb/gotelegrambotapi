package miniapp

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type User struct {
	ID           int64  `json:"id"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	Username     string `json:"username"`
	LanguageCode string `json:"language_code"`
	IsPremium    bool   `json:"is_premium"`
}
type userKey struct{}

func UserFromContext(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(userKey{}).(User)
	return u, ok
}

// Auth accepts Authorization: tma <raw initData>. A verified user is required.
func Auth(token string, age time.Duration, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		headers := r.Header.Values("Authorization")
		if len(headers) == 1 {
			scheme, raw, ok := strings.Cut(headers[0], " ")
			if ok && strings.EqualFold(scheme, "tma") {
				v, err := Validate(raw, token, age)
				var u User
				if err == nil && json.Unmarshal([]byte(v.Get("user")), &u) == nil && u.ID > 0 {
					next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, u)))
					return
				}
			}
		}
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	})
}
