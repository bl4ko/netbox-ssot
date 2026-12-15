package utils

import (
	"crypto/tls"
	"fmt"
	"net/http"
)

func NewHTTPClient(validateCert bool, caFile string) (*http.Client, error) {
	httpClient := &http.Client{}
	if validateCert || caFile != "" {
		customCertPool, err := LoadExtraCert(caFile)
		if err != nil {
			return nil, fmt.Errorf("load extra cert: %s", err)
		}
		httpClient.Transport = &http.Transport{
			TLSClientConfig: &tls.Config{
				RootCAs:    customCertPool,
				MinVersion: tls.VersionTLS12,
			},
		}
	} else {
		httpClient.Transport = &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true, //nolint:gosec
			},
		}
	}
	return httpClient, nil
}
