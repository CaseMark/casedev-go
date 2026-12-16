// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package githubcomcasemarkcasedevgo_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/CaseMark/casedev-go"
	"github.com/CaseMark/casedev-go/internal/testutil"
	"github.com/CaseMark/casedev-go/option"
)

func TestVaultObjectGet(t *testing.T) {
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
	_, err := client.Vault.Objects.Get(
		context.TODO(),
		"id",
		"objectId",
	)
	if err != nil {
		var apierr *githubcomcasemarkcasedevgo.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestVaultObjectUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.Vault.Objects.Update(
		context.TODO(),
		"id",
		"objectId",
		githubcomcasemarkcasedevgo.VaultObjectUpdateParams{
			Filename: githubcomcasemarkcasedevgo.F("deposition-smith-2024.pdf"),
			Metadata: githubcomcasemarkcasedevgo.F[any](map[string]interface{}{}),
			Path:     githubcomcasemarkcasedevgo.F("/Discovery/Depositions"),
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

func TestVaultObjectListWithOptionalParams(t *testing.T) {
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
	_, err := client.Vault.Objects.List(
		context.TODO(),
		"id",
		githubcomcasemarkcasedevgo.VaultObjectListParams{
			Cursor:             githubcomcasemarkcasedevgo.F("cursor"),
			FileOrigin:         githubcomcasemarkcasedevgo.F(`{"provider":"clio"}`),
			IncludeTotals:      githubcomcasemarkcasedevgo.F(true),
			IncludeUnconfirmed: githubcomcasemarkcasedevgo.F(true),
			Limit:              githubcomcasemarkcasedevgo.F(int64(1)),
			Query:              githubcomcasemarkcasedevgo.F("query"),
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

func TestVaultObjectDeleteWithOptionalParams(t *testing.T) {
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
	_, err := client.Vault.Objects.Delete(
		context.TODO(),
		"id",
		"objectId",
		githubcomcasemarkcasedevgo.VaultObjectDeleteParams{
			Force: githubcomcasemarkcasedevgo.F(githubcomcasemarkcasedevgo.VaultObjectDeleteParamsForceTrue),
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

func TestVaultObjectAppendWithOptionalParams(t *testing.T) {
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
	_, err := client.Vault.Objects.Append(
		context.TODO(),
		"id",
		"objectId",
		githubcomcasemarkcasedevgo.VaultObjectAppendParams{
			AppendObjectIDs: githubcomcasemarkcasedevgo.F([]string{"string"}),
			BackLinks:       githubcomcasemarkcasedevgo.F(true),
			BackLinksText:   githubcomcasemarkcasedevgo.F("backLinksText"),
			Bates: githubcomcasemarkcasedevgo.F(githubcomcasemarkcasedevgo.VaultObjectAppendParamsBates{
				Enabled: githubcomcasemarkcasedevgo.F(true),
				PadTo:   githubcomcasemarkcasedevgo.F(int64(0)),
				Prefix:  githubcomcasemarkcasedevgo.F("prefix"),
				Start:   githubcomcasemarkcasedevgo.F(int64(1)),
				Suffix:  githubcomcasemarkcasedevgo.F("suffix"),
			}),
			ClientReference: githubcomcasemarkcasedevgo.F("clientReference"),
			Mode:            githubcomcasemarkcasedevgo.F(githubcomcasemarkcasedevgo.VaultObjectAppendParamsModeSync),
			RewriteLinks:    githubcomcasemarkcasedevgo.F(true),
			IdempotencyKey:  githubcomcasemarkcasedevgo.F("x"),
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

func TestVaultObjectNewPresignedURLWithOptionalParams(t *testing.T) {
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
	_, err := client.Vault.Objects.NewPresignedURL(
		context.TODO(),
		"id",
		"objectId",
		githubcomcasemarkcasedevgo.VaultObjectNewPresignedURLParams{
			ContentDisposition: githubcomcasemarkcasedevgo.F("contentDisposition"),
			ContentType:        githubcomcasemarkcasedevgo.F("contentType"),
			ExpiresIn:          githubcomcasemarkcasedevgo.F(int64(60)),
			Operation:          githubcomcasemarkcasedevgo.F(githubcomcasemarkcasedevgo.VaultObjectNewPresignedURLParamsOperationGet),
			SizeBytes:          githubcomcasemarkcasedevgo.F(int64(1)),
			Variant:            githubcomcasemarkcasedevgo.F(githubcomcasemarkcasedevgo.VaultObjectNewPresignedURLParamsVariantOriginal),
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

func TestVaultObjectDownloadWithOptionalParams(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte("abc"))
	}))
	defer server.Close()
	baseURL := server.URL
	client := githubcomcasemarkcasedevgo.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	resp, err := client.Vault.Objects.Download(
		context.TODO(),
		"id",
		"objectId",
		githubcomcasemarkcasedevgo.VaultObjectDownloadParams{
			Format: githubcomcasemarkcasedevgo.F(githubcomcasemarkcasedevgo.VaultObjectDownloadParamsFormatOriginal),
		},
	)
	if err != nil {
		var apierr *githubcomcasemarkcasedevgo.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
	defer resp.Body.Close()

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		var apierr *githubcomcasemarkcasedevgo.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
	if !bytes.Equal(b, []byte("abc")) {
		t.Fatalf("return value not %s: %s", "abc", b)
	}
}

func TestVaultObjectGetChunksWithOptionalParams(t *testing.T) {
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
	_, err := client.Vault.Objects.GetChunks(
		context.TODO(),
		"id",
		"objectId",
		githubcomcasemarkcasedevgo.VaultObjectGetChunksParams{
			End:   githubcomcasemarkcasedevgo.F(int64(0)),
			Start: githubcomcasemarkcasedevgo.F(int64(0)),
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

func TestVaultObjectGetOcrWordsWithOptionalParams(t *testing.T) {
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
	_, err := client.Vault.Objects.GetOcrWords(
		context.TODO(),
		"id",
		"objectId",
		githubcomcasemarkcasedevgo.VaultObjectGetOcrWordsParams{
			Page:      githubcomcasemarkcasedevgo.F(int64(0)),
			WordEnd:   githubcomcasemarkcasedevgo.F(int64(0)),
			WordStart: githubcomcasemarkcasedevgo.F(int64(0)),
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

func TestVaultObjectGetPagesWithOptionalParams(t *testing.T) {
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
	_, err := client.Vault.Objects.GetPages(
		context.TODO(),
		"id",
		"objectId",
		githubcomcasemarkcasedevgo.VaultObjectGetPagesParams{
			End:   githubcomcasemarkcasedevgo.F(int64(0)),
			Start: githubcomcasemarkcasedevgo.F(int64(0)),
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

func TestVaultObjectGetText(t *testing.T) {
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
	_, err := client.Vault.Objects.GetText(
		context.TODO(),
		"id",
		"objectId",
	)
	if err != nil {
		var apierr *githubcomcasemarkcasedevgo.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestVaultObjectMergeWithOptionalParams(t *testing.T) {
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
	_, err := client.Vault.Objects.Merge(
		context.TODO(),
		"id",
		githubcomcasemarkcasedevgo.VaultObjectMergeParams{
			Filename:        githubcomcasemarkcasedevgo.F("filename"),
			SourceObjectIDs: githubcomcasemarkcasedevgo.F([]string{"string"}),
			SourceRendition: githubcomcasemarkcasedevgo.F(githubcomcasemarkcasedevgo.VaultObjectMergeParamsSourceRenditionOriginal),
			IdempotencyKey:  githubcomcasemarkcasedevgo.F("x"),
			Bates: githubcomcasemarkcasedevgo.F(githubcomcasemarkcasedevgo.VaultObjectMergeParamsBates{
				PadTo:  githubcomcasemarkcasedevgo.F(int64(0)),
				Prefix: githubcomcasemarkcasedevgo.F("prefix"),
				Start:  githubcomcasemarkcasedevgo.F(int64(1)),
				Suffix: githubcomcasemarkcasedevgo.F("suffix"),
			}),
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

func TestVaultObjectMoveWithOptionalParams(t *testing.T) {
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
	_, err := client.Vault.Objects.Move(
		context.TODO(),
		"id",
		githubcomcasemarkcasedevgo.VaultObjectMoveParams{
			DestinationVaultID: githubcomcasemarkcasedevgo.F("destinationVaultId"),
			Mode:               githubcomcasemarkcasedevgo.F(githubcomcasemarkcasedevgo.VaultObjectMoveParamsModeMove),
			ObjectIDs:          githubcomcasemarkcasedevgo.F([]string{"string"}),
			IdempotencyKey:     githubcomcasemarkcasedevgo.F("Idempotency-Key"),
			Path:               githubcomcasemarkcasedevgo.F("path"),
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

func TestVaultObjectOrganizeWithOptionalParams(t *testing.T) {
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
	_, err := client.Vault.Objects.Organize(
		context.TODO(),
		"id",
		githubcomcasemarkcasedevgo.VaultObjectOrganizeParams{
			Body: githubcomcasemarkcasedevgo.VaultObjectOrganizeParamsBodyObject{
				ObjectIDs: githubcomcasemarkcasedevgo.F([]string{"string"}),
				Path:      githubcomcasemarkcasedevgo.F("path"),
				ExpectedPaths: githubcomcasemarkcasedevgo.F(map[string]string{
					"foo": "string",
				}),
			},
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

func TestVaultObjectToPdfWithOptionalParams(t *testing.T) {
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
	err := client.Vault.Objects.ToPdf(
		context.TODO(),
		"id",
		"objectId",
		githubcomcasemarkcasedevgo.VaultObjectToPdfParams{
			Force: githubcomcasemarkcasedevgo.F(true),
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
