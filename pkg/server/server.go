package server

import (
	"final-sprint/pkg/api"
	"net/http"
)

const webDir = "./web"

func StartServer(port string) error {
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir(webDir)))
	api.Init(mux)

	return http.ListenAndServe(":"+port, mux)
}
