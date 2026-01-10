package client

import (
	"errors"
	"io"
	"net/http"
)

func DoRequest(client *http.Client, url string) (response []byte, err error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("unexpected status code: " + resp.Status)
	}

	// Read the response body
	response, err = io.ReadAll(resp.Body)
	return response, err
}
