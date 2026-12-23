package httpapi

import (
	"net/http"
	"time"
)

type MBggApi struct {
	client    *http.Client
	bggApiKey string
	bggApiUrl string
}

func newMBggApi(apiKey, apiUrl string) *MBggApi {
	return &MBggApi{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		bggApiKey: apiKey,
		bggApiUrl: apiUrl,
	}
}

func (mBggApi *MBggApi) getCollection(w http.ResponseWriter, r *http.Request) {
	req, err := http.NewRequest(http.MethodGet, mBggApi.bggApiUrl, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp, err := mBggApi.client.Do(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
}
