package utils

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
)

func GetIDFromPath(r *http.Request) (int, error) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		return 0, errors.New("invalid path")
	}

	id, err := strconv.Atoi(parts[4])
	if err != nil {
		return 0, err
	}

	return id, nil
}
