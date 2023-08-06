package github

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/jlsalvador/simplek8s-depupd/pkg/common"
	log "github.com/sirupsen/logrus"
)

type GithubUser struct {
	Login             string `json:"login"`
	Id                int    `json:"id"`
	NodeId            string `json:"node_id"`
	AvatarUrl         string `json:"avatar_url"`
	GravatarId        string `json:"gravatar_id"`
	Url               string `json:"url"`
	HtmlUrl           string `json:"html_url"`
	FollowersUrl      string `json:"followers_url"`
	FollowingUrl      string `json:"following_url"`
	GistsUrl          string `json:"gists_url"`
	StarredUrl        string `json:"starred_url"`
	SubscriptionsUrl  string `json:"subscriptions_url"`
	OrganizationsUrl  string `json:"organizations_url"`
	ReposUrl          string `json:"repos_url"`
	EventsUrl         string `json:"events_url"`
	ReceivedEventsUrl string `json:"received_events_url"`
	Type              string `json:"type"`
	SiteAdmin         bool   `json:"site_admin"`
}

type GithubAsset struct {
	Url                string     `json:"url"`
	Id                 int        `json:"id"`
	NodeId             string     `json:"node_id"`
	Name               string     `json:"name"`
	Label              string     `json:"label"`
	Uploader           GithubUser `json:"uploader"`
	ContentType        string     `json:"content_type"`
	State              string     `json:"state"`
	Size               int        `json:"size"`
	DownloadCount      int        `json:"download_count"`
	CreatedAt          string     `json:"created_at"`
	UpdatedAt          string     `json:"uploaded_at"`
	BrowserDownloadUrl string     `json:"browser_download_url"`
}

type GithubReactions struct {
	Url        string `json:"url"`
	TotalCount int    `json:"total_count"`
	Plus1      int    `json:"+1"`
	Minus1     int    `json:"-1"`
	Laugh      int    `json:"laugh"`
	Hooray     int    `json:"hooray"`
	Confused   int    `json:"confused"`
	Heart      int    `json:"heart"`
	Rocket     int    `json:"rocket"`
	Eyes       int    `json:"eyes"`
}

type GithubLatestRelease struct {
	Url             string          `json:"url"`
	AssetsUrl       string          `json:"assets_url"`
	UploadUrl       string          `json:"upload_url"`
	HtmlUrl         string          `json:"html_url"`
	Id              int             `json:"id"`
	Author          GithubUser      `json:"author"`
	NodeId          string          `json:"node_id"`
	TagName         string          `json:"tag_name"`
	TargetCommitish string          `json:"target_commitish"`
	Name            string          `json:"name"`
	Draft           bool            `json:"draft"`
	Prerelease      bool            `json:"prerelease"`
	CreatedAt       string          `json:"created_at"`
	PublishedAt     string          `json:"published_at"`
	Assets          []GithubAsset   `json:"assets"`
	TarballUrl      string          `json:"tarball_url"`
	ZipballUrl      string          `json:"zipball_url"`
	Body            string          `json:"body"`
	Reactions       GithubReactions `json:"reactions"`
}

func FetchGithubLatestTagName(project string, token *string) (tagName string, err error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", project)

	var request *http.Request
	request, err = http.NewRequest(http.MethodGet, url, nil)
	common.CheckIfError(err)

	if token != nil && len(*token) > 0 {
		request.Header.Add("Authorization", fmt.Sprintf("Bearer %s", *token))
	}

	var response *http.Response
	response, err = http.DefaultClient.Do(request)
	common.CheckIfError(err)
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		err = fmt.Errorf("http status code want %d, got %d", http.StatusOK, response.StatusCode)
		log.WithField("body", func() string {
			r, _ := io.ReadAll(response.Body)
			return string(r)
		}()).Error(err)
		return
	}

	release := &GithubLatestRelease{}
	err = json.NewDecoder(response.Body).Decode(release)
	common.CheckIfError(err)
	log.Debug(release)

	tagName = release.TagName
	return
}
