package gitea

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type GiteaLabel struct {
	Color       string `json:"color:"`
	Description string `json:"description"`
	Exclusive   bool   `json:"exclusive"`
	Id          int64  `json:"id"`
	Name        string `json:"name"`
	Url         string `json:"url"`
}

type GiteaPullRequest struct {
	Assignee  string   `json:"assignee,omitempty"`
	Assignees []string `json:"assignees,omitempty"`
	Base      string   `json:"base"`
	Body      string   `json:"body,omitempty"`
	DueDate   string   `json:"due_date,omitempty"`
	Head      string   `json:"head"`
	Labels    []int64  `json:"labels,omitempty"`
	Milestone int64    `json:"milestone,omitempty"`
	Title     string   `json:"title"`
}

type GiteaAuth interface {
	SetReqAuth(req *http.Request) error
}

type GiteaAuthBasic struct {
	Username string
	Password string
	Totp     *string
}

func (gAuthBasic *GiteaAuthBasic) SetReqAuth(req *http.Request) (err error) {
	req.SetBasicAuth(gAuthBasic.Username, gAuthBasic.Password)
	if gAuthBasic.Totp != nil {
		req.Header.Set("X-GITEA-OTP", *gAuthBasic.Totp)
	}
	return
}

type Gitea struct {
	Endpoint string
	auth     GiteaAuth
}

func (g *Gitea) AuthBasic(username string, password string, totp *string) error {
	g.auth = &GiteaAuthBasic{
		Username: username,
		Password: password,
		Totp:     totp,
	}
	return nil
}

func (g *Gitea) GetAllLabels(owner string, repo string, page *int, limit *int) (labels []GiteaLabel, err error) {
	// Create request
	url := fmt.Sprintf("%s/repos/%s/%s/labels", g.Endpoint, owner, repo)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return
	}

	// Set request authentication
	if g.auth != nil {
		err = g.auth.SetReqAuth(req)
		if err != nil {
			return
		}
	}

	// Send request
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return
	}
	if res.Body != nil {
		defer res.Body.Close()
	}

	// Check response
	if res.StatusCode != http.StatusOK {
		err = fmt.Errorf("status %s", res.Status)
		return
	}

	// Fetch all response
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return
	}

	// Parse response
	err = json.Unmarshal(body, &labels)
	if err != nil {
		return
	}

	return
}

func (g *Gitea) CreatePullRequest(owner string, repo string, body GiteaPullRequest) (err error) {
	// Create request body
	b, err := json.Marshal(body)
	if err != nil {
		return
	}

	// Create request
	url := fmt.Sprintf("%s/repos/%s/%s/pulls", g.Endpoint, owner, repo)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(b))
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")
	if err != nil {
		return
	}

	// Set request authentication
	if g.auth != nil {
		err = g.auth.SetReqAuth(req)
		if err != nil {
			return
		}
	}

	// Send request
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return
	}
	if res.Body != nil {
		defer res.Body.Close()
	}

	response, _ := io.ReadAll(res.Body)
	println(string(response))

	// Check response
	if res.StatusCode != http.StatusCreated {
		err = fmt.Errorf("status %s", res.Status)
		return
	}

	return
}
