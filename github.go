package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

const (
	IssuesURL   = "https://api.github.com/search/issues"
	IssueGetURL = "https://api.github.com/repos"
)

var githubTokenRegex = regexp.MustCompile(`^(ghp_[a-zA-Z0-9]{36,40}|github_pat_[a-zA-Z0-9_]{80,90}|gho_[a-zA-Z0-9]{36,40})$`)

type IssuesSearchResult struct {
	TotalCount int `json:"total_count"`
	Items      []*Issue
}

type Issue struct {
	Number    int
	HTMLURL   string `json:"html_url"`
	Title     string
	State     string
	User      *User
	CreatedAt time.Time `json:"created_at"`
	Body      string
}

type User struct {
	Login   string
	HTMLURL string `json:"html_url"`
}

type IssueRequest struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type IssueUpdateRequest struct {
	Title string `json:"title,omitempty"`
	Body  string `json:"body,omitempty"`
	State string `json:"state,omitempty"`
}

func GetToken() (string, error) {
	token := strings.TrimSpace(os.Getenv("GITHUB_TOKEN"))
	if token == "" {
		return "", fmt.Errorf("переменная окружения GITHUB_TOKEN не задана")
	}

	if !githubTokenRegex.MatchString(token) {
		return "", fmt.Errorf("неверный формат GITHUB_TOKEN (ожидается ghp_... или github_pat_...)")
	}

	return token, nil
}

func SearchIssues(terms []string) (*IssuesSearchResult, error) {
	q := url.QueryEscape(strings.Join(terms, " ")) // склеиваем элементы слайса в одну строку

	resp, err := http.Get(IssuesURL + "?q=" + q) // составляем и отправляем get запрос
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("Failed request: %s", resp.Status)
	}

	var result IssuesSearchResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		resp.Body.Close()
		return nil, err
	}

	resp.Body.Close()
	return &result, nil
}

func GetIssue(owner, repo string, number int) (*Issue, error) {
	// example: https://api.github.com/repos/golang/go/issues/43513
	url := fmt.Sprintf("%s/%s/%s/issues/%d", IssueGetURL, owner, repo, number)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close() // закрываем соединение когда сделаем return ниже

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Failed request: %s", resp.Status)
	}

	var result Issue
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

func PostIssue(owner, repo string, payload IssueRequest) (*Issue, error) {
	// ps тк в структуре 2 поля (она tiny), то оптимальнее ее передавать по значению
	// https://api.github.com/repos/{owner}/{repo}/issues

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed marshaling: %s", err)
	}

	url := fmt.Sprintf("%s/%s/%s/issues", IssueGetURL, owner, repo)

	// Создаем запрос
	req, err := http.NewRequest(
		"POST",
		url,
		bytes.NewReader(data),
	)
	if err != nil {
		return nil, err
	}

	token, err := GetToken()
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "token "+token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	// Отправляем запрос
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("Failed request: %s", resp.Status)
	}

	var result Issue
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

func UpdateIssue(owner, repo string, number int, payload IssueUpdateRequest) (*Issue, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("Failed marshaling JSON: %s", err)
	}

	url := fmt.Sprintf("%s/%s/%s/issues/%d", IssueGetURL, owner, repo, number)

	// Создаем запрос
	req, err := http.NewRequest(
		"PATCH",
		url,
		bytes.NewReader(data),
	)
	if err != nil {
		return nil, err
	}

	token, err := GetToken()
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "token "+token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	// Отправляем запрос
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Failed request: %s", resp.Status)
	}

	var result Issue
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}
