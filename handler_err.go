package main

import "net/http"

func handlerErr(w http.ResponseWriter, r *http.Request) {
	respondWithError(w, 400, "Somthing went wrong,Check by printing the error")
}
