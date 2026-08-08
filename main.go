package main

import (
	"bufio"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func PrintLogo() {
	logo := `
___________              __        _____     ____ ____ 
\__    ___/____    _____|  | __   /  |  |   /_   /_   |
  |    |  \__  \  /  ___/  |/ /  /   |  |_   |   ||   |
  |    |   / __ \_\___ \|    <  /    ^   /   |   ||   |
  |____|  (____  /____  >__|_ \ \____   | /\ |___||___|
               \/     \/     \/      |__| \/           
`
	fmt.Println(ColorGreen + logo + ColorReset)
}

func PrintSeparator() {
	fmt.Println(ColorGreen + "--------------------------------------------------" + ColorReset)
}

const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorPurple = "\033[35m"
	ColorCyan   = "\033[36m"
)

type Action int

const (
	GetIssueAction Action = iota
	CreateIssueAction
	CloseIssueAction
)

func init() {
	_ = godotenv.Load()
}

func main() {
	// example: https://api.github.com/repos/golang/go/issues/43513
	var owner, repo string
	var number int

	var action Action

	PrintLogo()

	fmt.Println(ColorCyan + "Select action:" + ColorReset)
	fmt.Println(ColorGreen + "0" + ColorReset + " get info about issue")
	fmt.Println(ColorGreen + "1" + ColorReset + " create issue")
	fmt.Println(ColorGreen + "2" + ColorReset + " close issue")

	fmt.Scan(&action)

	switch action {
	case GetIssueAction:
		// получение

		fmt.Println("Enter: owner, repo, number")
		fmt.Scan(&owner, &repo, &number)

		PrintSeparator()

		result, err := GetIssue(owner, repo, number)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("✅ Sucsess got Issue #%d!\n", result.Number)
		fmt.Printf("URL: %s\n", result.HTMLURL)
		fmt.Printf("Title: %s\n", result.Title)

	case CreateIssueAction:
		// создание

		fmt.Println("Enter: owner, repo")
		fmt.Scan(&owner, &repo) // Читаем только два слова

		var title, body string

		scanner := bufio.NewScanner(os.Stdin)
		scanner.Scan()

		fmt.Println("Enter title for new issue")
		scanner.Scan()
		title = scanner.Text()

		fmt.Println("Enter body for new issue")
		scanner.Scan()
		body = scanner.Text()

		PrintSeparator()

		payload := IssueRequest{
			Title: title,
			Body:  body,
		}

		result, err := PostIssue(owner, repo, payload)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("✅ Sucsess created Issue #%d!\n", result.Number)
		fmt.Printf("URL: %s\n", result.HTMLURL)
		fmt.Printf("Title: %s\n", result.Title)

	case CloseIssueAction:
		// закрытие

		fmt.Println("Enter: owner, repo, number")

		fmt.Scan(&owner, &repo, &number)

		PrintSeparator()

		payload := IssueUpdateRequest{
			State: "closed",
		}

		result, err := UpdateIssue(owner, repo, number, payload)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("✅ Sucsess closed Issue #%d!\n", result.Number)
		fmt.Printf("URL: %s\n", result.HTMLURL)
		fmt.Printf("Title: %s\n", result.Title)

	default:
		fmt.Println("Failed action")

	}
}
