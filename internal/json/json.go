package json

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

func Write(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("json encode error", "error", err)
	}
}

func Read(r *http.Request, data any) error {
	decorder := json.NewDecoder(r.Body)
	decorder.DisallowUnknownFields()
	return decorder.Decode(data)
}
