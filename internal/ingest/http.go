package ingest

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

const maxBody = 4096

type markReq struct {
	Name string `json:"name"`
}

type timeReq struct {
	Name       string `json:"name"`
	DurationMS int64  `json:"duration_ms"`
}

// NewMux serves POST /mark, POST /time, GET /health, and GET /metrics.
// metrics is a separate handler so scrape failures cannot crash ingest.
func NewMux(sink Sink, metrics http.Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /mark", func(w http.ResponseWriter, r *http.Request) {
		var req markReq
		if err := decodeJSON(r, &req); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := sink.Mark(req.Name); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /time", func(w http.ResponseWriter, r *http.Request) {
		var req timeReq
		if err := decodeJSON(r, &req); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := sink.Time(req.Name, req.DurationMS); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, "ok\n")
	})
	if metrics != nil {
		mux.Handle("GET /metrics", metrics)
	}
	return mux
}

func decodeJSON(r *http.Request, dest any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(io.LimitReader(r.Body, maxBody))
	if err := dec.Decode(dest); err != nil {
		return err
	}
	return nil
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	msg = strings.TrimSpace(msg)
	_, _ = io.WriteString(w, `{"error":`+jsonQuote(msg)+`}`+"\n")
}

func jsonQuote(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		return `"error"`
	}
	return string(b)
}
