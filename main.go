package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"twelvefactor-go/internals/config"
)

func main(){

	// Number 11 logs --- we need to print out logs

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
	   log.Println("health endpoint called")
	   fmt.Fprintf(w, "OK")
   })

   log.Println("Application started on port 8080")
   
   // Number 11 logs ends here and don't try to print out personal infos like password, personal transaction

	/*// number 7 => port binding starts
	cfg := config.Load()

	db := database.Connect(cfg.DatabasePath)

	err := db.AutoMigrate(&models.User{}) 

	if err != nil {
		log.Fatal("migration failed", err)
	}
	
	htpp.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, "OK")
	
	log.Println("Started server on port", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+ cfg.Port, nil))
	
   }*/   // port binding ends

   // number 8 => Load balancer -- applicable when we use AWS
/*

   //number 9 starts here => desposibility
   cfg := config.Load()

   mux := http.NewServeMux()

   mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
	   fmt.Fprintf(w, "OK")
   })
   
   server := &http.Server {
	  Addr: ":" + cfg.Port,
	  Handler: mux,
   }

   go func() { // start server on separate go routine
		log.Println("starting server on port", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
   }()

   stop := make(chan os.Signal, 1)
   signal.Notify(stop, syscall.SIGABRT, syscall.SIGALRM)

   <- stop // if stop signal is in on the channel we created

   log.Println("shutdown signal recieved")

   ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
   
   defer cancel()

   if err := server.Shutdown(ctx); err != nil {
	  log.Fatal("Graceful shutdown failed", err)
   }

   log.Println("server stopped gracefully")

   //number 9 ends here=>

   // Number 10 Dev prod parity

   */


}
