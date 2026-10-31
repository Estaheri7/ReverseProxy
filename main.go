package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	username := flag.String("token", "", "print a one-hour JWT for this username")
	flag.Parse()

	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 32 {
		log.Fatal("JWT_SECRET must be at least 32 characters")
	}

	if *username != "" {
		fmt.Println(createToken(*username, secret))
		return
	}

	handler := newProxyHandler(secret)

	log.Println("JWT reverse proxy listening on :80")
	server := &http.Server{
		Addr:              ":80",
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
