package router

import (
	"github/Aviral-235/Url_shortner_GO/controller"

	"github.com/gorilla/mux"
)

func Router() *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/", controller.Greetings).Methods("GET")
	r.HandleFunc("/shortenUrl", controller.Shorten_url).Methods("POST")
	r.HandleFunc("/redirectUrl/{id}", controller.Redirect).Methods("GET")
	r.HandleFunc("/statsUrl/{id}", controller.StatsUrl).Methods("GET")
	r.HandleFunc("/shortenUrlWithAlias", controller.ShortenUrlWithAlias).Methods("POST")

	return r
}
