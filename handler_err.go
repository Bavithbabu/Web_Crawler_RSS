package main

import "net/http"

func handlerErr(w http.ResponseWriter, r *http.Request) {
	respondWithError(w, 200, "Somthing wnet wrong,Check by printing the error")
}
