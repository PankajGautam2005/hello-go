package main

import (
    "fmt"
    "time"
)

func main() {
    name := "Pankaj Gautam"
    today := time.Now().Format("02-01-2006")

    fmt.Printf("Hello, %s! Today is %s\n", name, today)
}