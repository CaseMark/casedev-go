// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package githubcomcasemarkcasedevgo_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/CaseMark/casedev-go"
	"github.com/CaseMark/casedev-go/internal/testutil"
	"github.com/CaseMark/casedev-go/option"
)

func TestLincV1SessionNewWithOptionalParams(t *testing.T) {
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
	err := client.Linc.V1.Sessions.New(context.TODO(), githubcomcasemarkcasedevgo.LincV1SessionNewParams{
		CapabilityPolicy:      githubcomcasemarkcasedevgo.F(githubcomcasemarkcasedevgo.LincV1SessionNewParamsCapabilityPolicyReadOnly),
		ConversationKey:       githubcomcasemarkcasedevgo.F("conversationKey"),
		DocumentTemplateSlugs: githubcomcasemarkcasedevgo.F([]string{"string"}),
		Extensions: githubcomcasemarkcasedevgo.F([]githubcomcasemarkcasedevgo.LincV1SessionNewParamsExtension{{
			Content: githubcomcasemarkcasedevgo.F("content"),
			Path:    githubcomcasemarkcasedevgo.F("path"),
		}}),
		IdleTimeoutMs:            githubcomcasemarkcasedevgo.F(int64(0)),
		IncludeDocumentTemplates: githubcomcasemarkcasedevgo.F(true),
		IndexEnabled:             githubcomcasemarkcasedevgo.F(true),
		Model:                    githubcomcasemarkcasedevgo.F("model"),
		ModelFallbacks:           githubcomcasemarkcasedevgo.F([]string{"string"}),
		OwnerKey:                 githubcomcasemarkcasedevgo.F("ownerKey"),
		RuntimeRetention:         githubcomcasemarkcasedevgo.F(githubcomcasemarkcasedevgo.LincV1SessionNewParamsRuntimeRetentionIndefinite),
		RuntimeRetentionDays:     githubcomcasemarkcasedevgo.F(int64(1)),
		ScopedAPIKey:             githubcomcasemarkcasedevgo.F("scopedApiKey"),
		ServiceTier:              githubcomcasemarkcasedevgo.F(githubcomcasemarkcasedevgo.LincV1SessionNewParamsServiceTierDefault),
		SkillsDelivery:           githubcomcasemarkcasedevgo.F(githubcomcasemarkcasedevgo.LincV1SessionNewParamsSkillsDeliveryLocal),
		SkillSlugs:               githubcomcasemarkcasedevgo.F([]string{"string"}),
		Tags: githubcomcasemarkcasedevgo.F(map[string]string{
			"foo": "string",
		}),
		Title:    githubcomcasemarkcasedevgo.F("title"),
		VaultIDs: githubcomcasemarkcasedevgo.F([]string{"string"}),
		VaultScopes: githubcomcasemarkcasedevgo.F([]githubcomcasemarkcasedevgo.LincV1SessionNewParamsVaultScope{{
			ObjectIDs: githubcomcasemarkcasedevgo.F([]string{"string"}),
			VaultID:   githubcomcasemarkcasedevgo.F("vaultId"),
		}}),
		WorkspaceKey:    githubcomcasemarkcasedevgo.F("workspaceKey"),
		AIReportingTags: githubcomcasemarkcasedevgo.F("ai-reporting-tags"),
		AIReportingUser: githubcomcasemarkcasedevgo.F("ai-reporting-user"),
	})
	if err != nil {
		var apierr *githubcomcasemarkcasedevgo.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestLincV1SessionDeleteWithOptionalParams(t *testing.T) {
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
	err := client.Linc.V1.Sessions.Delete(
		context.TODO(),
		"id",
		githubcomcasemarkcasedevgo.LincV1SessionDeleteParams{
			Reason: githubcomcasemarkcasedevgo.F(githubcomcasemarkcasedevgo.LincV1SessionDeleteParamsReasonUserDeleted),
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

func TestLincV1SessionCancelWithOptionalParams(t *testing.T) {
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
	err := client.Linc.V1.Sessions.Cancel(
		context.TODO(),
		"id",
		githubcomcasemarkcasedevgo.LincV1SessionCancelParams{
			ClearQueue: githubcomcasemarkcasedevgo.F(true),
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

func TestLincV1SessionDeleteIndex(t *testing.T) {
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
	err := client.Linc.V1.Sessions.DeleteIndex(context.TODO(), "id")
	if err != nil {
		var apierr *githubcomcasemarkcasedevgo.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestLincV1SessionDeleteOwnerIndex(t *testing.T) {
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
	err := client.Linc.V1.Sessions.DeleteOwnerIndex(context.TODO(), githubcomcasemarkcasedevgo.LincV1SessionDeleteOwnerIndexParams{
		OwnerKey: githubcomcasemarkcasedevgo.F("ownerKey"),
	})
	if err != nil {
		var apierr *githubcomcasemarkcasedevgo.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestLincV1SessionIndexWithOptionalParams(t *testing.T) {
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
	err := client.Linc.V1.Sessions.Index(
		context.TODO(),
		"id",
		githubcomcasemarkcasedevgo.LincV1SessionIndexParams{
			ForceReindex: githubcomcasemarkcasedevgo.F(true),
			OwnerKey:     githubcomcasemarkcasedevgo.F("ownerKey"),
			Sync:         githubcomcasemarkcasedevgo.F(true),
			Tags: githubcomcasemarkcasedevgo.F(map[string]string{
				"foo": "string",
			}),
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

func TestLincV1SessionIngestEvents(t *testing.T) {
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
	err := client.Linc.V1.Sessions.IngestEvents(
		context.TODO(),
		"id",
		githubcomcasemarkcasedevgo.LincV1SessionIngestEventsParams{
			Frames: githubcomcasemarkcasedevgo.F([]githubcomcasemarkcasedevgo.LincV1SessionIngestEventsParamsFrame{{
				Event: githubcomcasemarkcasedevgo.F(map[string]interface{}{
					"foo": "bar",
				}),
				Seq:  githubcomcasemarkcasedevgo.F(int64(1)),
				Type: githubcomcasemarkcasedevgo.F("type"),
			}}),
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

func TestLincV1SessionReplaceScopeWithOptionalParams(t *testing.T) {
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
	err := client.Linc.V1.Sessions.ReplaceScope(
		context.TODO(),
		"id",
		githubcomcasemarkcasedevgo.LincV1SessionReplaceScopeParams{
			VaultIDs: githubcomcasemarkcasedevgo.F([]string{"string"}),
			VaultScopes: githubcomcasemarkcasedevgo.F([]githubcomcasemarkcasedevgo.LincV1SessionReplaceScopeParamsVaultScope{{
				ObjectIDs: githubcomcasemarkcasedevgo.F([]string{"string"}),
				VaultID:   githubcomcasemarkcasedevgo.F("vaultId"),
			}}),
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

func TestLincV1SessionGetChunksWithOptionalParams(t *testing.T) {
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
	err := client.Linc.V1.Sessions.GetChunks(
		context.TODO(),
		"id",
		githubcomcasemarkcasedevgo.LincV1SessionGetChunksParams{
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

func TestLincV1SessionGetEventsWithOptionalParams(t *testing.T) {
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
	err := client.Linc.V1.Sessions.GetEvents(
		context.TODO(),
		"id",
		githubcomcasemarkcasedevgo.LincV1SessionGetEventsParams{
			AfterSeq:          githubcomcasemarkcasedevgo.F(int64(0)),
			Cursor:            githubcomcasemarkcasedevgo.F(int64(0)),
			ExcludeEventTypes: githubcomcasemarkcasedevgo.F([]string{"string"}),
			Limit:             githubcomcasemarkcasedevgo.F(int64(1)),
			Order:             githubcomcasemarkcasedevgo.F(githubcomcasemarkcasedevgo.LincV1SessionGetEventsParamsOrderAsc),
			Types:             githubcomcasemarkcasedevgo.F([]string{"string"}),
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

func TestLincV1SessionGetMessagesWithOptionalParams(t *testing.T) {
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
	err := client.Linc.V1.Sessions.GetMessages(
		context.TODO(),
		"id",
		githubcomcasemarkcasedevgo.LincV1SessionGetMessagesParams{
			AfterSeq: githubcomcasemarkcasedevgo.F(int64(0)),
			Cursor:   githubcomcasemarkcasedevgo.F(int64(0)),
			Limit:    githubcomcasemarkcasedevgo.F(int64(1)),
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

func TestLincV1SessionGetState(t *testing.T) {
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
	err := client.Linc.V1.Sessions.GetState(context.TODO(), "id")
	if err != nil {
		var apierr *githubcomcasemarkcasedevgo.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestLincV1SessionSearchWithOptionalParams(t *testing.T) {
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
	err := client.Linc.V1.Sessions.Search(context.TODO(), githubcomcasemarkcasedevgo.LincV1SessionSearchParams{
		Query:               githubcomcasemarkcasedevgo.F("x"),
		ExcludeSessionIDs:   githubcomcasemarkcasedevgo.F([]string{"string"}),
		MaxChunksPerSession: githubcomcasemarkcasedevgo.F(int64(1)),
		Method:              githubcomcasemarkcasedevgo.F(githubcomcasemarkcasedevgo.LincV1SessionSearchParamsMethodHybrid),
		OwnerKey:            githubcomcasemarkcasedevgo.F("ownerKey"),
		SessionIDs:          githubcomcasemarkcasedevgo.F([]string{"string"}),
		Since:               githubcomcasemarkcasedevgo.F(time.Now()),
		Tags: githubcomcasemarkcasedevgo.F(map[string]string{
			"foo": "string",
		}),
		TopK:  githubcomcasemarkcasedevgo.F(int64(1)),
		Until: githubcomcasemarkcasedevgo.F(time.Now()),
	})
	if err != nil {
		var apierr *githubcomcasemarkcasedevgo.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestLincV1SessionSendRpcWithOptionalParams(t *testing.T) {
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
	err := client.Linc.V1.Sessions.SendRpc(
		context.TODO(),
		"id",
		githubcomcasemarkcasedevgo.LincV1SessionSendRpcParams{
			Type: githubcomcasemarkcasedevgo.F("type"),
			ID:   githubcomcasemarkcasedevgo.F("id"),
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
