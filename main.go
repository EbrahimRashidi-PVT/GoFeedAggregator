package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"rssagg/internal/database"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type apiConfig struct {
	DB *database.Queries // this is the database connection which is used to interact with the database in code created by sqlc
}

func main() {

	//rss
	//feed, err := urlToFeed("https://wagslane.dev/index.xml")
	//if err != nil {
	//	log.Fatal("Failed to fetch feed: ", err)
	//}
	//fmt.Println("Feed: ", feed)
	//////

	godotenv.Load(".env") // load environment variables from .env file

	portString := os.Getenv("PORT") // get the port number from the environment variabes
	if portString == "" {
		log.Fatal("PORT is not found in the environment variables") // if port not found in env file , program will break and shows this message
	}
	fmt.Println("Port: ", portString)
	//db
	dbURL := os.Getenv("DB_URL") // get the port number from the environment variables
	if dbURL == "" {
		log.Fatal("DB_URL is not found in the environment variables") // if port not found in env file , program will break and shows this message
	}

	conn, err := sql.Open("postgres", dbURL) // open a connection to the database
	if err != nil {
		log.Fatal("Failed to connect to the database: ", err)
	}

	queries := database.New(conn) // create a new database connection that is different than the one created by sql.Open becuase sql.Open only opens a connection but does not connect to the database

	apiCfg := apiConfig{ // now we have the DB connection and can pass it to handler functions
		DB: queries,
	}

	const collectionConcurrency = 10
	const collectionInterval = time.Minute
	go startScraping(queries, collectionConcurrency, collectionInterval)

	//

	router := chi.NewRouter() // create a new router and then attach this router to the server

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300, // Maximum value not ignored by any of major browsers
	}))
	///////////////////
	v1Router := chi.NewRouter()                // the purpose of this router is to group all the routes that start with /v1
	v1Router.Get("/healthz", handlerReadiness) // handle the readiness endpoint
	router.Mount("/v1", v1Router)              // mount the v1 router to the main router
	///////////////////error handler

	v1Router.Get("/err", handlerErr)

	///////////////////
	v1Router.Post("/users", apiCfg.handlerCreateUser)
	///////////////////
	//v1Router.Use(auth.Middleware(apiCfg.DB))
	///////////////////
	v1Router.Get("/users", apiCfg.middlewareAuth(apiCfg.handlerGetUser)) // pass the handler function to the middleware function
	v1Router.Post("/feeds", apiCfg.middlewareAuth(apiCfg.handlerCreateFeed))
	///////////////////
	v1Router.Get("/feeds", apiCfg.middlewareAuth(apiCfg.handlerGetFeeds)) ///***************
	///////////////////
	v1Router.Post("/feed_follows", apiCfg.middlewareAuth(apiCfg.handlerCreateFeedFollow))
	v1Router.Get("/feed_follows", apiCfg.middlewareAuth(apiCfg.handlerGetFeedFollows))
	v1Router.Delete("/feed_follows/{feedFollowID}", apiCfg.middlewareAuth(apiCfg.handlerDeleteFeedFollow))
	v1Router.Get("/posts", apiCfg.middlewareAuth(apiCfg.handlerGetPostsForUser))

	///////////////////

	srv := &http.Server{ // create a new server
		Handler: router,           // set the handler to the router that means all the routes will be handled by the router
		Addr:    ":" + portString, // set the address to listen on  and : means localhost
	}

	log.Printf("Server starting on port %v", portString) // log the port number and print it in the console

	err = srv.ListenAndServe() // start the server and listen on the port and serve the requests
	if err != nil {
		log.Fatal(err) // if there is an error, log it and exit the program
	}
}
