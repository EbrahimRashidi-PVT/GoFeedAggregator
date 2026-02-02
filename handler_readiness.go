package main

import "net/http"

func handlerReadiness(w http.ResponseWriter, r *http.Request) { // handle the readiness endpoint
	responseWithJSON(w, 200, struct{}{}) // send a 200 OK response and an empty struct as the payload to show that the server is ready
}
