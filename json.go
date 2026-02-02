package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func responseWithError(w http.ResponseWriter, code int, msg string) { // responseWithError is a helper function to send an error response to the client
	if code > 499 {
		log.Println("Respoonding with 5XX error:", msg) // log the error
	}
	type errResponse struct {
		Error string `json:"error"` // define the error response struct with a single field Error of type string and tag json:"error" to be used by the json.Marshal function
	}
	responseWithJSON(w, code, errResponse{Error: msg}) // send the error response to the client
}

// responseWithJSON is a helper function to send a JSON response
// it takes a http.ResponseWriter, an int code, and an interface payload
// it encodes the payload as JSON and sends it as a response with the given code to the client
// if there is an error encoding the payload, it sends a 500 Internal Server Error response

func responseWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	dat, err := json.Marshal(payload) // encode the payload as JSON and store it in dat which is of type []byte
	if err != nil {
		log.Printf("Failed to encode JSON response: %v", payload) // log the error
		w.WriteHeader(500)
		return
	}
	w.Header().Add("Content-Type", "application/json") // set the content type to JSON
	w.WriteHeader(code)                                // this code is for success
	w.Write(dat)                                       // send the JSON response to the client which is of type []byte from the json.Marshal function
}
