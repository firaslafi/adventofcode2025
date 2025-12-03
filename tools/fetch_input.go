package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run fetch_pinut.go [day]")
		return
	}

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	day := os.Args[1]

	session, keyExists := os.LookupEnv("AOC_SESSION")
	if !keyExists {
		panic("AOC_SESSION environment variable is not set")
	}

	if session == "" {
		panic("AOC_SESSION environment variable is empty")
	}

	url := fmt.Sprintf("https://adventofcode.com/2025/day/%s/input", day)

	req, _ := http.NewRequest("GET", url, nil)
	req.AddCookie(&http.Cookie{Name: "session", Value: session})

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}

	defer resp.Body.Close()

	outPath := fmt.Sprintf("internal/day%02s/input.txt", day)
	os.MkdirAll(fmt.Sprintf("internal/day%02s", day), 0o775)

	out, _ := os.Create(outPath)
	defer out.Close()

	io.Copy(out, resp.Body)
	fmt.Println("Dowloaded:", outPath)
}
