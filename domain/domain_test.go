package domain_test

import (
	"testing"

	"github.com/go-gandi/go-gandi/config"
	"github.com/go-gandi/go-gandi/domain"
	"gopkg.in/h2non/gock.v1"
)

func TestListDomains(t *testing.T) {
	defer gock.Off()
	gock.New("https://api.gandi.net/v5/").
		Get("/domain/domains").
		Reply(200).
		JSON([]map[string]any{{"fqdn": "example.com", "id": "d1"}})

	client := domain.New(config.Config{})
	domains, err := client.ListDomains()
	if err != nil {
		t.Fatal(err)
	}
	if len(domains) != 1 || domains[0].FQDN != "example.com" {
		t.Fatalf("unexpected domains: %#v", domains)
	}
}

func TestGetDomain(t *testing.T) {
	defer gock.Off()
	gock.New("https://api.gandi.net/v5/").
		Get("/domain/domains/example.com").
		Reply(200).
		JSON(map[string]any{"fqdn": "example.com", "id": "d1"})

	client := domain.New(config.Config{})
	d, err := client.GetDomain("example.com")
	if err != nil {
		t.Fatal(err)
	}
	if d.FQDN != "example.com" {
		t.Fatalf("unexpected domain: %#v", d)
	}
}
