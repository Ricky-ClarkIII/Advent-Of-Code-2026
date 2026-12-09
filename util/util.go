package util

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

const baseURL = "https://adventofcode.com/2026/day/%s/input"

func GetInput(day string) (string, error) {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	url := fmt.Sprintf(baseURL, day)

	client := &http.Client{}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Printf("Error creating HTTP request: %v\n", err)
		return "", err
	}

	// Use session token from environment variable
	req.Header.Add("Cookie", "session="+os.Getenv("AOC_SESSION"))

	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error making HTTP request: %v\n", err)
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var httpError error = errors.New(resp.Status)
		fmt.Printf("Unexpected HTTP status: %d\n", resp.StatusCode)
		return "", httpError
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response body: %v\n", err)
		return "", err
	}

	return string(body), nil
}

func ParseInts(s string) ([]int, error) {
	parts := strings.Fields(s)

	numbers := make([]int, 0, len(parts))
	for _, part := range parts {
		num, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			panic(fmt.Sprintf("invalid integer %q: %v", part, err))
		}
		numbers = append(numbers, num)
	}

	return numbers, nil
}
