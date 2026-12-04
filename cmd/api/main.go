package main

import (
	"fmt"
	"log"

	"github.com/EnesAybeyR/csinsight/internal/config"
)

func main() {
	var port int
	var err error
	port, err = config.Load()
	if err != nil {
		log.Fatal(err.Error())
	} else {
		fmt.Println(port)
	}
}
