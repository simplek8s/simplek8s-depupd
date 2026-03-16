package ntfy

import (
	"io"
	"net/http"

	log "github.com/sirupsen/logrus"
)

type Options struct {
	Click    string
	Icon     string
	Priority string
	Tags     string
}

func SendNotification(url string, msg io.Reader, opts *Options) error {
	log.Infof("Notifying via Ntfy at %q ...", url)

	req, _ := http.NewRequest(http.MethodPost, url, msg)
	if opts != nil {
		if opts.Click != "" {
			req.Header.Add("Click", opts.Click)
		}
		if opts.Icon != "" {
			req.Header.Add("Icon", opts.Icon)
		}
		if opts.Priority != "" {
			req.Header.Add("Priority", opts.Priority)
		}
		if opts.Tags != "" {
			req.Header.Add("Tags", opts.Tags)
		}
	}

	_, err := http.DefaultClient.Do(req)
	return err
}
