package ntfy

import (
	"io"
	"net/http"

	log "github.com/sirupsen/logrus"
)

func SendNotification(url string, msg io.Reader) error {
	log.Infof("Notifying via Ntfy at %q ...", url)
	req, _ := http.NewRequest(http.MethodPost, url, msg)
	_, err := http.DefaultClient.Do(req)
	return err
}
