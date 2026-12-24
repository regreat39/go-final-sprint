package server

import (
	"net/http"

	"final-sprint/pkg/api"
)

const webDir = "./web"

func StartServer(port, password, secret string) error {
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir(webDir)))
	api.Init(mux, password, secret)

	return http.ListenAndServe(":"+port, mux)
}
