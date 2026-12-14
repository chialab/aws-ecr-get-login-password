//go:build integration

package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/chialab/aws-ecr-get-login-password/ecr"
)

// Integration tests run against AWS Emulator (https://docs.aws.amazon.com/emulator/latest/userguide/),
// never against real AWS: see CONTRIBUTING.md. They check that the printed password logs in to
// the registry, as "docker login --username AWS --password-stdin" would.

const (
	emulatorAccount = "000000000000"
	registryAPI     = "registry/2.0"
	registryUser    = "AWS" // what users pass to docker login --username
)

func TestIntegration(t *testing.T) {
	t.Parallel()

	if os.Getenv("AWS_ENDPOINT_URL") == "" {
		t.Skip("AWS_ENDPOINT_URL is not set: run against AWS Emulator, see CONTRIBUTING.md")
	}

	cfg := emulatorConfig(t)
	registry, password := printPassword(t)

	tests := []struct {
		name     string
		password string
		status   int
	}{
		{name: "PrintedPassword", password: password, status: http.StatusOK},
		{name: "WrongPassword", password: password + "x", status: http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// cfg.HTTPClient trusts AWS_CA_BUNDLE, and the registry endpoint is the emulator's.
			checkLogin(t, cfg.HTTPClient, registry, tt.password, tt.status)
		})
	}
}

// emulatorConfig loads the AWS configuration and checks it points to the emulator.
func emulatorConfig(t *testing.T) aws.Config {
	t.Helper()

	cfg, err := config.LoadDefaultConfig(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	identity, err := sts.NewFromConfig(cfg).GetCallerIdentity(t.Context(), &sts.GetCallerIdentityInput{})
	if err != nil {
		t.Fatal(err)
	}

	if aws.ToString(identity.Account) != emulatorAccount {
		t.Fatalf("refusing to run against account %s: not AWS Emulator", aws.ToString(identity.Account))
	}

	return cfg
}

// printPassword runs the command and returns the registry it got a token for and the printed password.
func printPassword(t *testing.T) (string, string) {
	t.Helper()

	var (
		token          *ecr.AuthorizationToken
		stdout, stderr bytes.Buffer
	)

	getToken := func(ctx context.Context) (*ecr.AuthorizationToken, error) {
		var err error

		token, err = ecr.GetToken(ctx)
		if err != nil {
			return nil, fmt.Errorf("getting token: %w", err)
		}

		return token, nil
	}

	code := run(t.Context(), nil, &stdout, &stderr, getToken)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d: %s", code, stderr.String())
	}

	password, found := strings.CutSuffix(stdout.String(), "\n")
	if !found || password == "" || strings.Contains(password, "\n") {
		t.Fatalf("expected the password and a newline on stdout, got %q", stdout.String())
	}

	return strings.TrimSuffix(aws.ToString(token.ProxyEndpoint), "/"), password
}

// checkLogin checks that GET /v2/ on registry with password answers status, as a registry.
func checkLogin(t *testing.T, client aws.HTTPClient, registry, password string, status int) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, registry+"/v2/", nil)
	if err != nil {
		t.Fatal(err)
	}

	req.SetBasicAuth(registryUser, password)

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}

	_ = resp.Body.Close()

	if resp.StatusCode != status {
		t.Errorf("expected status %d, got %d", status, resp.StatusCode)
	}

	api := resp.Header.Get("Docker-Distribution-Api-Version")
	if api != registryAPI {
		t.Errorf("expected Docker-Distribution-API-Version %q, got %q", registryAPI, api)
	}
}
