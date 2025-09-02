package routes

import (
	"net/http"

	"github.com/Jackson-SM/Pluto/cmd/api/handler"
)

func SetupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", handler.MainHandler)
}