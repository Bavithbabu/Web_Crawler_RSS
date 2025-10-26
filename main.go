package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("Lets build the server for this:")

	godotenv.Load(".env")
	portstring := os.Getenv("PORT")
	if portstring == "" {
		log.Fatal("Port is not found in enviromnet")
	}
	fmt.Println("Port Addrese :", portstring)
	router := chi.NewRouter()

	router.Use(
		middleware.Logger,
		middleware.Recoverer,
		middleware.AllowContentType("application/json", "application/x-www-form-urlencoded"),
		middleware.SetHeader("Access-Control-Allow-Origin", "*"),
		middleware.SetHeader("Access-Control-Allow-Methods", "GET, POST, OPTIONS"),
		middleware.SetHeader("Access-Control-Allow-Headers", "Content-Type"),
	)

	srv := &http.Server{
		Handler: router,
		Addr:    ":" + portstring,
	}
	//
	v1router := chi.NewRouter()
	router.HandleFunc("/ready", handlerRediness)
	router.Mount("/v1", v1router)

	log.Printf("Server started at port :%v", portstring)
	err := srv.ListenAndServe()

	if err != nil {
		log.Fatal(err)
	}
}
