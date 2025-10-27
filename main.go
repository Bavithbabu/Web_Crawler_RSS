package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Bavithbabu/WebCrawler/internal/database"
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type apiConfig struct {
	DB *database.Queries
}

func main() {
	fmt.Println("=== Web Crawler RSS Feed Demo ===")

	// Demo: Test RSS feed fetching
	fmt.Println("\n[Demo] Fetching RSS feed from: https://www.nasa.gov/rss/dyn/breaking_news.rss")
	feed, err := urlFeed("https://www.nasa.gov/rss/dyn/breaking_news.rss")
	if err != nil {
		log.Println("[Demo] Error fetching feed:", err)
		fmt.Println("\n⚠️  Note: This is just a demo. The server will start anyway.")
	} else {
		fmt.Printf("[Demo] ✅ Successfully fetched feed: %s\n", feed.Channel.Title)
		fmt.Printf("[Demo] Found %d posts\n", len(feed.Channel.Item))
		if len(feed.Channel.Item) > 0 {
			fmt.Printf("[Demo] Latest post: %s\n", feed.Channel.Item[0].Title)
		}
	}
	fmt.Println("\n" + strings.Repeat("=", 50) + "\n")

	// Load environment variables
	if err := godotenv.Load(".env"); err != nil {
		log.Printf("no .env loaded: %v", err)
	}
	portstring := os.Getenv("PORT")
	if portstring == "" {
		log.Fatal("Port is not found in enviromnet")
	}
	DBURL := os.Getenv("DB_URL")
	if DBURL == "" {
		log.Fatal("DB is not found in Environment")
	}
	conn, err := sql.Open("postgres", DBURL)
	if err != nil {
		log.Fatal("Can't connect to databse", err)
	}

	if err := conn.Ping(); err != nil {
		log.Fatal("can't ping database:", err)
	}

	db := database.New(conn)
	// use this api to create new user and add the content and
	// apiconfig is used in the /user router
	apiConfig := apiConfig{
		DB: db,
	}

	go startScrapping(db, 10, time.Minute)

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

	// We can change in future any changes for the new router version just add
	// new router and then go for adding path
	// Just to ping this server wether alive or not

	router.Route("/v1", func(r chi.Router) {
		r.Get("/healthz", handlerRediness)
		r.Get("/err", handlerErr)
		r.Post("/users", apiConfig.handlerCreateUser)
		r.Get("/users", apiConfig.middlewareAuth(apiConfig.handlergetUser))
		r.Post("/feeds", apiConfig.middlewareAuth(apiConfig.handlerCreateFeed))
		r.Get("/feeds", apiConfig.handlerGetFeeds)

		r.Get("/posts", apiConfig.middlewareAuth(apiConfig.handlerGetPostForUser))

		// A new Id is created for userid and feed_id in which user follows
		// to get the new feeds and map to user
		r.Post("/feed_follows", apiConfig.middlewareAuth(apiConfig.handlerCreateFeedFollow))
		// give an apikey and gett the feeds fo an authorized member we get from the above created function
		r.Get("/feed_follows", apiConfig.middlewareAuth(apiConfig.handlerGetFeedFollows))
		r.Delete("/feed_follows/{feedFollowID}", apiConfig.middlewareAuth(apiConfig.handlerDeleteFeedFollow))

	})

	log.Printf("Server started at port :%v", portstring)
	err = srv.ListenAndServe()

	if err != nil {
		log.Fatal(err)
	}
}
