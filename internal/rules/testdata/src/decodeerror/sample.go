package decodeerror

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type input struct {
	Book string
}

func lost(w http.ResponseWriter, r *http.Request) {
	var in input
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil { // want "decode error lost"
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
}

func lostInAClosure() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()
		if err != nil { // want "decode error lost"
			w.WriteHeader(http.StatusBadRequest)
		}
	}
}

func logged(w http.ResponseWriter, r *http.Request) {
	var in input
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		slog.Warn("decode loan", "error", err)
		http.Error(w, "bad request", http.StatusBadRequest)
	}
}

func otherFailure(w http.ResponseWriter, r *http.Request, lend func() error) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	err = lend()
	if err != nil {
		w.WriteHeader(http.StatusConflict)
	}
}

func notAHandler(text []byte) (input, bool) {
	var in input
	if err := json.Unmarshal(text, &in); err != nil {
		return input{}, false
	}
	return in, true
}
