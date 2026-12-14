package portfolio

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/db"
)

type Profile struct {
	Name     string `json:"name"`
	Language string `json:"language"`
	Headline string `json:"headline"`
	About    string `json:"about"`
	Location string `json:"location"`
}

type Experience struct {
	ID             string   `json:"id"`
	Company        string   `json:"company"`
	Title          string   `json:"title"`
	EmploymentType string   `json:"employment_type"`
	StartedMonth   string   `json:"started_month"`
	EndedMonth     *string  `json:"ended_month"`
	CompanyURL     string   `json:"company_url"`
	Highlights     []string `json:"highlights"`
}

type Education struct {
	ID          string `json:"id"`
	School      string `json:"school"`
	Degree      string `json:"degree"`
	Field       string `json:"field"`
	StartedYear int    `json:"started_year"`
	EndedYear   int    `json:"ended_year"`
}

type Project struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`
}

type Link struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	URL   string `json:"url"`
}

type Content struct {
	Profile     Profile      `json:"profile"`
	Experiences []Experience `json:"experiences"`
	Education   []Education  `json:"education"`
	Skills      []string     `json:"featured_skills"`
	Projects    []Project    `json:"projects"`
	Links       []Link       `json:"links"`
	ResumeURL   string       `json:"resume_url"`
}

const defaultDraft = "{\n  \"profile\": {\"name\": \"Behnam Mirzaei\", \"headline\": \"Software Engineer\", \"language\": \"en\"}\n}"

type storedContent struct {
	Draft     string `db:"draft"`
	Published string `db:"published"`
	Version   int64  `db:"version"`
}

func load(ctx context.Context) (storedContent, error) {
	return db.SelectOne[storedContent](ctx, "SELECT draft, published, version FROM portfolio_content WHERE id = 1")
}

func decode(raw string) (Content, error) {
	var content Content
	if err := json.Unmarshal([]byte(raw), &content); err != nil {
		return content, errors.New("Enter valid résumé JSON.")
	}
	if strings.TrimSpace(content.Profile.Name) == "" || strings.TrimSpace(content.Profile.Headline) == "" {
		return content, errors.New("Name and headline are required.")
	}
	for _, role := range content.Experiences {
		if role.Company == "" || role.Title == "" {
			return content, errors.New("Each experience needs a company and role.")
		}
		if _, err := time.Parse("2006-01", role.StartedMonth); err != nil {
			return content, fmt.Errorf("%s needs a start date in YYYY-MM format.", role.Company)
		}
		if role.EndedMonth != nil {
			if _, err := time.Parse("2006-01", *role.EndedMonth); err != nil || *role.EndedMonth < role.StartedMonth {
				return content, fmt.Errorf("%s needs a valid end date on or after the start date.", role.Company)
			}
		}
		if !validURL(role.CompanyURL, false) {
			return content, fmt.Errorf("%s needs a valid company URL.", role.Company)
		}
	}
	for _, project := range content.Projects {
		if project.Title == "" || !validURL(project.URL, false) {
			return content, errors.New("Each project needs a title and a valid URL if provided.")
		}
	}
	for _, link := range content.Links {
		if link.Label == "" || link.URL == "" || !validURL(link.URL, true) {
			return content, errors.New("Each contact link needs a label and an HTTP, HTTPS, or email link.")
		}
	}
	if !validURL(content.ResumeURL, false) {
		return content, errors.New("Enter a valid résumé URL.")
	}
	return content, nil
}

func validURL(raw string, emailAllowed bool) bool {
	if raw == "" {
		return true
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if emailAllowed && u.Scheme == "mailto" {
		return u.Opaque != ""
	}
	return (u.Scheme == "https" || u.Scheme == "http") && u.Hostname() != "" && u.User == nil
}
