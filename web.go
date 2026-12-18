
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Local server, 127.0.0.1 only, no external calls.
func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pageHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, "{\"ok\":true,\"agente\":\"ara1516\",\"porta\":15160}")
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Demo())
	})
	mux.HandleFunc("/api/score", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "{\"error\":\"POST only\"}", http.StatusMethodNotAllowed)
			return
		}
		var p Profile
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, "{\"error\":%q}", err.Error())
			return
		}
		res, err := Analyze(p)
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, "{\"error\":%q}", err.Error())
			return
		}
		json.NewEncoder(w).Encode(res)
	})
	return mux
}

func serve() error {
	fmt.Println("ARA 1516 at http://127.0.0.1:15160")
	return http.ListenAndServe("127.0.0.1:15160", handler())
}
