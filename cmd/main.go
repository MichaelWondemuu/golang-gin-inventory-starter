package main

import (
    "log"

    "github.com/michaelwondemuu/golang-gin-inventory-starter/internal/server"
)

func main() {
    if err := server.Run(); err != nil {
        log.Fatal(err)
    }
}
