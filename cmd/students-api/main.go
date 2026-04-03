package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yash-9-9-5/students-api/internal/config"
	"github.com/yash-9-9-5/students-api/internal/http/handlers/student"
	"github.com/yash-9-9-5/students-api/internal/storage/sqlite"
)

func main() {

	fmt.Println("Hello, Students API!")
	// here we will do the following steps:
	//load config
	// database setup
	// setup router
	// setup server

	//load config
	cfg := config.MustLoad() // load the config file using the MustLoad function, it will panic if there is an error loading the config file

	// database setup

	storage, err := sqlite.New(cfg) // create a new instance of the Sqlite struct using the New function, it will open the SQLite database and create the students table if it doesn't exist, we are passing the config to the New function so that it can use the storage path from the config file to open the database
	if err != nil {
		log.Fatalf("error creating storage: %s", err.Error())
	}

	slog.Info("storage created successfully", slog.String("env", cfg.Env), slog.String("version", "1.0.0")) // log a message indicating that the storage was created successfully

	// setup router
	router := http.NewServeMux() // create a new ServeMux, which is an HTTP request multiplexer that matches the URL of each incoming request against a list of registered patterns and calls the handler for the pattern that most closely matches the URL.

	router.HandleFunc("POST /api/students", student.New(storage))         // register the student handler for the /students endpoint
	router.HandleFunc("GET /api/students/{id}", student.GetById(storage)) // register the GetById handler for the /students/{id} endpoint, this will allow us to get a student by id when a GET request is made to this endpoint.
	router.HandleFunc("GET /api/students", student.GetList(storage))         // register the List handler for the /students endpoint, this will allow us to list all students when a GET request is made to this endpoint.
	// setup server

	server := http.Server{
		Addr:    cfg.Addr, // set the address for the server to listen on, we are getting this from the config file
		Handler: router,   // set the handler for the server to the router we created earlier
	}
	slog.Info("starting server...%s\n", slog.String("address", cfg.HttpServer.Addr)) // log a message indicating that the server is starting

	err = server.ListenAndServe() // start the server and listen for incoming requests, it will block until the server is stopped

	if err != nil { // if there is an error starting the server, panic
		log.Fatalf("error starting server: %s", err.Error())
	}
	// USE  " go run cmd/students-api/main.go -config config/local.yaml " to run the server with the local config file, or set the CONFIG_PATH environment variable to the path of the config file and run go run cmd/students-api/main.go
	// SUCCESFULLY running server indicates that apis are up and running, you can test it by sending a GET request to http://localhost:8082/ (or the address specified in the config file) and you should see the response "welcome to students api"

	//graceful shutdown can be implemented in production it means that when the server receives a shutdown signal, it will stop accepting new requests and wait for the existing requests to finish before shutting down the server. This can be implemented using the context package in Go, which allows you to create a context that can be cancelled when a shutdown signal is received. You can then pass this context to the server's ListenAndServe method, and when the context is cancelled, the server will stop accepting new requests and wait for the existing requests to finish before shutting down.

	done := make(chan os.Signal, 1) // create a channel to listen for shutdown signals

	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM) // notify the channel when an interrupt signal is received, this will allow us to listen for shutdown signals and gracefully shut down the server when a signal is received
	//sigint is the signal sent when the user presses Ctrl+C, and sigterm is the signal sent when the process is terminated by the operating system, we are listening for both signals to ensure that we can gracefully shut down the server in both cases

	go func() { // we are starting the server in a separate goroutine so that we can implement graceful shutdown, if we start the server in the main goroutine, it will block and we won't be able to listen for shutdown signals
		err := server.ListenAndServe()
		if err != nil {
			log.Fatalf("error starting server: %s", err.Error())
		}
	}()

	<-done // wait for a shutdown signal to be received, this will block until a signal is received

	slog.Info("shutting down server...") // log a message indicating that the server is shutting down

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second) // create a context with a timeout of 5 seconds, this will allow us to gracefully shut down the server within a certain time frame, if the server takes longer than the specified time to shut down, it will be forcefully shut down
	defer cancel()                                                          // cancel the context when the function returns, this will ensure that the context is properly cleaned up and any resources associated with it are released

	err = server.Shutdown(ctx) // gracefully shut down the server, this will stop accepting new requests and wait for existing requests to finish before shutting down the server
	if err != nil {
		slog.Error("error shutting down server", slog.String("error", err.Error())) // log an error message if there is an error shutting down the server
	}

	slog.Info("server stopped") // log a message indicating that the server has stopped

}
