package main

import (
    "github.com/stampersoftware/internal/config"
    "fmt"
)

func main() {
    c := config.Read()
    c.SetUser("jacob")
    c = config.Read()

    fmt.Printf("%+v\n", c)
}

