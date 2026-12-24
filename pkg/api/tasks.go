package api

import (
	"net/http"

	"final-sprint/pkg/db"
)

const tasksLim = 50

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "неверный метод", http.StatusMethodNotAllowed)
		return
	}
	tasks, err := db.Tasks(tasksLim)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, TasksResp{Tasks: tasks})
}
