// Package miniapp verifies Telegram Mini App initData on the server.
package miniapp

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

var ErrInvalid = errors.New("miniapp: invalid or expired init data")

// Validate authenticates raw initData and enforces a positive maximum age.
// Valid data may be replayed during that interval.
func Validate(raw, token string, maxAge time.Duration) (url.Values, error) {
	return validate(raw, token, maxAge, time.Now())
}
func validate(raw, token string, maxAge time.Duration, now time.Time) (url.Values, error) {
	v, err := url.ParseQuery(raw)
	if err != nil || token == "" || maxAge <= 0 {
		return nil, ErrInvalid
	}
	var fields []string
	for k, a := range v {
		if len(a) != 1 || k == "" || strings.ContainsAny(k, "=\r\n") || strings.ContainsAny(a[0], "\r\n") {
			return nil, ErrInvalid
		}
		if k != "hash" {
			fields = append(fields, k)
		}
	}
	sum, err := hex.DecodeString(v.Get("hash"))
	if err != nil || len(sum) != sha256.Size {
		return nil, ErrInvalid
	}
	slices.Sort(fields)
	for i, k := range fields {
		fields[i] = k + "=" + v.Get(k)
	}
	secret := hmac.New(sha256.New, []byte("WebAppData"))
	secret.Write([]byte(token))
	mac := hmac.New(sha256.New, secret.Sum(nil))
	mac.Write([]byte(strings.Join(fields, "\n")))
	if !hmac.Equal(mac.Sum(nil), sum) {
		return nil, ErrInvalid
	}
	stamp, err := strconv.ParseInt(v.Get("auth_date"), 10, 64)
	if err != nil || stamp <= 0 || stamp > now.Unix() || time.Unix(stamp, 0).Before(now.Add(-maxAge)) {
		return nil, ErrInvalid
	}
	return v, nil
}
