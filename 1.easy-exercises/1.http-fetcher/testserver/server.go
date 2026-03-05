package testserver

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

type Pokemon struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Weight  int    `json:"weight"`
	Height  int    `json:"height"`
	Trainer string `json:"trainer,omitempty"`
}

func handler(w http.ResponseWriter, r *http.Request) {

	q := r.URL.Query()

	// optional delay
	delayStr := q.Get("delay")
	if delayStr != "" {
		delay, err := strconv.Atoi(delayStr)
		if err != nil {
			http.Error(w, "invalid delay", http.StatusBadRequest)
			return
		}

		select {
		case <-time.After(time.Duration(delay) * time.Second):
		case <-r.Context().Done():
			return
		}
	}

	// optional name
	name := q.Get("name")
	pokemon := Pokemon{}

	switch name {
	case "mew":
		pokemon = Pokemon{
			ID:     151,
			Name:   name,
			Weight: 40,
			Height: 4,
		}
	case "mew-extra-fields":
		pokemon = Pokemon{
			ID:      151,
			Name:    name,
			Weight:  40,
			Height:  4,
			Trainer: "Ash",
		}
	case "mew-with-trailing":

		pokemon = Pokemon{
			ID:     151,
			Name:   name,
			Weight: 40,
			Height: 4,
		}

		w.Header().Set("Content-Type", "application/json")

		enc := json.NewEncoder(w)
		_ = enc.Encode(pokemon)

		w.Write([]byte("TRAILING_DATA"))

		return

	default:
		http.Error(w, "pokemon not found", http.StatusNotFound)
		return
	}

	resp := pokemon

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func Start(addr string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handler)

	return http.ListenAndServe(addr, mux)
}
