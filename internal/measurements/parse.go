package measurements

import (
	"errors"
	"strings"
	"unicode/utf8"
)

var ErrFormat = errors.New("expected a station name and a decimal reading between -99.9 and 99.9")

func Parse(line string) (string, int, error) {
	name, raw, ok := strings.Cut(line, ";")
	if !ok || len(name) == 0 || len(name) > 100 || !utf8.ValidString(name) {
		return "", 0, ErrFormat
	}
	sign := 1
	if strings.HasPrefix(raw, "-") {
		sign = -1
		raw = raw[1:]
	}
	if len(raw) < 3 || len(raw) > 4 || raw[len(raw)-2] != '.' {
		return "", 0, ErrFormat
	}
	value := 0
	for i := 0; i < len(raw); i++ {
		if i == len(raw)-2 {
			continue
		}
		if raw[i] < '0' || raw[i] > '9' {
			return "", 0, ErrFormat
		}
		value = value*10 + int(raw[i]-'0')
	}
	return name, value * sign, nil
}
