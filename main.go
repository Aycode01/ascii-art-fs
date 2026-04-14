package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const usage = "Usage: go run . [STRING] [BANNER]\nEX: go run . something standard"

func main() {
	args := os.Args[1:]

	if len(args) == 0 || len(args) > 2 {
		fmt.Println(usage)
		return
	}

	text := args[0]
	bannerType := "standard"

	if len(args) == 2 {
		bannerType = args[1]
	}

	content, err := readBanner(bannerType)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Print(GenerateAscii(text, content))
}

func readBanner(bannerType string) ([]string, error) {
	file, err := os.Open("banner/" + bannerType + ".txt")
	if err != nil {
		return nil, fmt.Errorf("error opening file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var content []string
	for scanner.Scan() {
		content = append(content, scanner.Text())
	}
	return content, scanner.Err()
}

func GenerateAscii(text string, content []string) string {
	var result strings.Builder
	for _, val := range strings.Split(text, "\\n") {
		if val == "" {
			result.WriteString("\n")
			continue
		}
		for row := 0; row < 8; row++ {
			for i := 0; i < len(val); i++ {
				start := (int(val[i]-32)*9+1)
				result.WriteString(content[start+row])
			}
			result.WriteString("\n")
		}
	}
	return result.String()
}
