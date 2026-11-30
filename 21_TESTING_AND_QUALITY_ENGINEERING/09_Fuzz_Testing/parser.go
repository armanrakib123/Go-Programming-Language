package fuzztesting

import (
	"errors"
	"strings"
)

func ParseKV(line string) (string, string, error) {
	k, v, ok := strings.Cut(line, "=")
	if !ok || k == "" {
		return "", "", errors.New("invalid kv")
	}
	return k, v, nil
}
