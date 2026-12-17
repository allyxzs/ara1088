package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const Porta = 10880

func jsonResp(w http.ResponseWriter, status int, corpo string) {
	w.Header().Set("content-type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	fmt.Fprint(w, corpo)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			jsonResp(w, 404, `{"ok":false,"error":"not found"}`)
			return
		}
		w.Header().Set("content-type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		jsonResp(w, 200, `{"ok":true,"agente":"ara1088","porta":10880}`)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		s, _ := RelatorioJSON(DemoTrechos())
		jsonResp(w, 200, s)
	})
	mux.HandleFunc("/api/assess", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			jsonResp(w, 405, `{"ok":false,"error":"POST only"}`)
			return
		}
		corpo, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			jsonResp(w, 400, `{"ok":false,"error":"bad body"}`)
			return
		}
		var trechos []Trecho
		if err := json.Unmarshal(corpo, &trechos); err != nil {
			jsonResp(w, 400, `{"ok":false,"error":"invalid JSON"}`)
			return
		}
		s, err := RelatorioJSON(trechos)
		if err != nil {
			jsonResp(w, 400, `{"ok":false,"error":"invalid segments"}`)
			return
		}
		jsonResp(w, 200, s)
	})
	return mux
}

func serve() error {
	fmt.Printf("ARA 1088 · Public Lighting Guardian — http://127.0.0.1:%d\n", Porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", Porta), handler())
}
