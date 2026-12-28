package server

import (
	"context"
	"testing"

	"github.com/annetutil/gnetcli/pkg/credentials"
)

func TestBuildCredsWithPrivateKeyKeepsKeyAndPassword(t *testing.T) {
	creds, err := BuildCredsWithPrivateKey("host", "netbox", "reserve", "PRIVATE-KEY", false, nil)
	if err != nil {
		t.Fatalf("BuildCredsWithPrivateKey: %v", err)
	}
	login, err := creds.GetUsername()
	if err != nil || login != "netbox" {
		t.Fatalf("login = %q, %v", login, err)
	}
	if len(creds.GetPrivateKeys()) != 1 || string(creds.GetPrivateKeys()[0]) != "PRIVATE-KEY" {
		t.Fatalf("private keys = %q", creds.GetPrivateKeys())
	}
	passwords := creds.GetPasswords(context.Background())
	if len(passwords) != 1 || passwords[0].Value() != "reserve" {
		t.Fatalf("passwords = %v", passwords)
	}
	var _ credentials.Credentials = creds
}
