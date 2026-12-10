package certificate_test

import (
	"testing"

	"github.com/go-gandi/go-gandi/certificate"
	"github.com/go-gandi/go-gandi/config"
	"gopkg.in/h2non/gock.v1"
)

func TestListCertificates(t *testing.T) {
	defer gock.Off()
	gock.New("https://api.gandi.net/v5/").
		Get("/certificate/issued-certs").
		Reply(200).
		JSON([]map[string]any{{"id": "cert1", "cn": "example.com"}})

	client := certificate.New(config.Config{})
	certs, err := client.ListCertificates()
	if err != nil {
		t.Fatal(err)
	}
	if len(certs) != 1 || certs[0].ID != "cert1" {
		t.Fatalf("unexpected certs: %#v", certs)
	}
}
