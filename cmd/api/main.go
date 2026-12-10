package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/EnesAybeyR/csinsight/internal/config"
	"github.com/EnesAybeyR/csinsight/internal/httpapi"
)

func main() {
	var port int
	var err error
	port, err = config.Load()
	if err != nil {
		log.Fatal(err.Error())
	}
	addr := fmt.Sprintf(":%d", port)

	r := httpapi.GetRouter()
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal("server failed to start ")
	}
}
