// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package githubcomcasemarkcasedevgo_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/CaseMark/casedev-go"
	"github.com/CaseMark/casedev-go/internal/testutil"
	"github.com/CaseMark/casedev-go/option"
)

func TestVaultZipNewWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := githubcomcasemarkcasedevgo.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Vault.Zips.New(
		context.TODO(),
		"id",
		githubcomcasemarkcasedevgo.VaultZipNewParams{
			Entries: githubcomcasemarkcasedevgo.F([]githubcomcasemarkcasedevgo.VaultZipNewParamsEntry{{
				ObjectID: githubcomcasemarkcasedevgo.F("objectId"),
				Path:     githubcomcasemarkcasedevgo.F("path"),
				VaultID:  githubcomcasemarkcasedevgo.F("vaultId"),
			}}),
			Filename:        githubcomcasemarkcasedevgo.F("filename"),
			IdempotencyKey:  githubcomcasemarkcasedevgo.F("x"),
			ClientReference: githubcomcasemarkcasedevgo.F("clientReference"),
		},
	)
	if err != nil {
		var apierr *githubcomcasemarkcasedevgo.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestVaultZipGet(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := githubcomcasemarkcasedevgo.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Vault.Zips.Get(
		context.TODO(),
		"id",
		"zipId",
	)
	if err != nil {
		var apierr *githubcomcasemarkcasedevgo.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
