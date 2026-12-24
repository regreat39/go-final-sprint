package api

import (
	"encoding/json"
	"log"
	"net/http"
)

var (
	cfgPassword string
	cfgSecret   string
)

func Init(mux *http.ServeMux, password, secret string) {
	cfgPassword = password
	cfgSecret = secret
	mux.HandleFunc("/api/nextdate", nextDateHandler)
	mux.HandleFunc("/api/task", auth(taskHandler))
	mux.HandleFunc("/api/tasks", auth(tasksHandler))
	mux.HandleFunc("/api/task/done", auth(doneTaskHandler))
	mux.HandleFunc("/api/signin", signinHandler)
}

func writeJSON(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	resp, err := json.Marshal(data)
	if err != nil {
		log.Printf("ошибка сериализации: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(code)
	if _, err := w.Write(resp); err != nil {
		log.Printf("ошибка записи ответа: %v", err)
	}
}
