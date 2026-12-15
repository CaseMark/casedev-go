// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package githubcomcasemarkcasedevgo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/CaseMark/casedev-go/internal/apijson"
	"github.com/CaseMark/casedev-go/internal/apiquery"
	"github.com/CaseMark/casedev-go/internal/param"
	"github.com/CaseMark/casedev-go/internal/requestconfig"
	"github.com/CaseMark/casedev-go/option"
)

// Durable, stateful legal agent sessions with sandboxed tools and files
//
// LincV1SessionService contains methods and other services that help with
// interacting with the casedev API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewLincV1SessionService] method instead.
type LincV1SessionService struct {
	Options []option.RequestOption
}

// NewLincV1SessionService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewLincV1SessionService(opts ...option.RequestOption) (r *LincV1SessionService) {
	r = &LincV1SessionService{}
	r.Options = opts
	return
}

// Creates a native Linc session in a sandboxed runtime with scoped Case.dev
// credentials. This endpoint starts the sandbox actor only; messages and event
// replay use separate endpoints.
func (r *LincV1SessionService) New(ctx context.Context, params LincV1SessionNewParams, opts ...option.RequestOption) (err error) {
	if params.AIReportingTags.Present {
		opts = append(opts, option.WithHeader("ai-reporting-tags", fmt.Sprintf("%v", params.AIReportingTags)))
	}
	if params.AIReportingUser.Present {
		opts = append(opts, option.WithHeader("ai-reporting-user", fmt.Sprintf("%v", params.AIReportingUser)))
	}
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	path := "linc/v1/sessions"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, nil, opts...)
	return err
}

// End native Linc session
func (r *LincV1SessionService) Delete(ctx context.Context, id string, body LincV1SessionDeleteParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("linc/v1/sessions/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, nil, opts...)
	return err
}

// Sends an abort RPC to the session runtime, ending the current turn while keeping
// the session alive. Body handling is intentionally lenient — cancel is a stop
// control, so unknown fields are ignored and an invalid or missing body is treated
// as empty rather than rejected.
func (r *LincV1SessionService) Cancel(ctx context.Context, id string, body LincV1SessionCancelParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("linc/v1/sessions/%s/cancel", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, nil, opts...)
	return err
}

// Removes all indexed conversation chunks for an owned Linc session and resets its
// indexing watermark.
func (r *LincV1SessionService) DeleteIndex(ctx context.Context, id string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("linc/v1/sessions/%s/index", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Removes all indexed conversation chunks belonging to the caller organization and
// ownerKey. Intended for user deletion and privacy compliance.
func (r *LincV1SessionService) DeleteOwnerIndex(ctx context.Context, body LincV1SessionDeleteOwnerIndexParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	path := "linc/v1/sessions/index"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, nil, opts...)
	return err
}

// Enqueues (or runs synchronously when sync=true) incremental conversation
// chunking and embedding for an owned Linc session.
func (r *LincV1SessionService) Index(ctx context.Context, id string, body LincV1SessionIndexParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("linc/v1/sessions/%s/index", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, nil, opts...)
	return err
}

// Runtime ingest endpoint for sandbox runtimes. Frames are persisted for replay;
// terminal frames emit the durable Linc session ended webhook.
func (r *LincV1SessionService) IngestEvents(ctx context.Context, id string, body LincV1SessionIngestEventsParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("linc/v1/sessions/%s/events/ingest", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, nil, opts...)
	return err
}

// Stops the conversation worker, applies a newly authorized object scope, revokes
// its prior managed credential, and resumes the same native conversation in its
// existing workspace.
func (r *LincV1SessionService) ReplaceScope(ctx context.Context, id string, body LincV1SessionReplaceScopeParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("linc/v1/sessions/%s/scope", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, nil, opts...)
	return err
}

// Returns full indexed conversation chunks by 0-based chunk index (maximum 10
// chunks per call) to expand surrounding context around a session search hit.
func (r *LincV1SessionService) GetChunks(ctx context.Context, id string, query LincV1SessionGetChunksParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("linc/v1/sessions/%s/chunks", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, nil, opts...)
	return err
}

// Returns persisted native Pi/Linc event envelopes after the requested cursor.
// Live delivery is handled by the Linc stream service.
func (r *LincV1SessionService) GetEvents(ctx context.Context, id string, query LincV1SessionGetEventsParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("linc/v1/sessions/%s/events", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, nil, opts...)
	return err
}

// Returns completed Pi/Linc message entries derived from durable native Linc
// events. This is the stable session-message read model for callers that need to
// persist or recover chat history without depending on a live SSE stream.
func (r *LincV1SessionService) GetMessages(ctx context.Context, id string, query LincV1SessionGetMessagesParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("linc/v1/sessions/%s/messages", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, nil, opts...)
	return err
}

// Get native Linc session state
func (r *LincV1SessionService) GetState(ctx context.Context, id string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("linc/v1/sessions/%s/state", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, nil, opts...)
	return err
}

// Search across indexed Linc conversation chunks using parallel semantic vector
// search (casemark/embed-v2) and full-text lexical search (english + normalized
// simple tokens for hard numbers, phone numbers, dates, and codes), fused via
// Reciprocal Rank Fusion.
func (r *LincV1SessionService) Search(ctx context.Context, body LincV1SessionSearchParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	path := "linc/v1/sessions/search"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, nil, opts...)
	return err
}

// Forwards a native Pi/Linc RPC command object to the sandbox-local Linc bridge
// unchanged. The route returns after Pi accepts or rejects the command; native
// events are read through the events endpoint.
func (r *LincV1SessionService) SendRpc(ctx context.Context, id string, body LincV1SessionSendRpcParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("linc/v1/sessions/%s/rpc", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, nil, opts...)
	return err
}

type LincV1SessionNewParams struct {
	// Optional server-enforced capability profile. read_only grants only
	// retrieval/inference service reads; session event ingestion remains bound to the
	// exact managed runtime credential.
	CapabilityPolicy param.Field[LincV1SessionNewParamsCapabilityPolicy] `json:"capabilityPolicy"`
	// Stable conversation identity within workspaceKey. Required in workspace mode and
	// idempotent for repeated creates.
	ConversationKey param.Field[string] `json:"conversationKey"`
	// Specific document template slugs to inject into the using-document-templates
	// skill.
	DocumentTemplateSlugs param.Field[[]string] `json:"documentTemplateSlugs"`
	// Optional caller-supplied executable tool files to install into .linc/extensions/
	// before the agent starts. Only supported for standalone sessions without
	// capabilityPolicy: read_only. Rejected with a 400 on persistent
	// (workspaceKey/conversationKey) or read_only sessions. At most 10 files, 64KB
	// each, 256KB total. Extension destinations and content hashes are recorded in the
	// session-created audit event; raw code is not logged.
	Extensions    param.Field[[]LincV1SessionNewParamsExtension] `json:"extensions"`
	IdleTimeoutMs param.Field[int64]                             `json:"idleTimeoutMs"`
	// When true, inject all active org document templates into the
	// using-document-templates skill.
	IncludeDocumentTemplates param.Field[bool] `json:"includeDocumentTemplates"`
	// Opt-in flag enabling asynchronous conversation chunking and hybrid RAG indexing
	// after each agent turn completes.
	IndexEnabled param.Field[bool]   `json:"indexEnabled"`
	Model        param.Field[string] `json:"model"`
	// Optional ordered availability fallbacks for this session. Requires an explicit
	// model. An empty array disables fallbacks; omission preserves existing runtime
	// behavior. Linc switches within the same session, preserving context.
	ModelFallbacks param.Field[[]string] `json:"modelFallbacks"`
	// Optional caller-defined opaque owner identifier used to scope cross-session
	// hybrid RAG search.
	OwnerKey param.Field[string] `json:"ownerKey"`
	// indefinite keeps the runtime and its saved state until the session (or, in
	// workspace mode, its last conversation) is deleted, so a chat can resume after
	// any idle gap. The default in workspace mode; standalone chats opt in with it,
	// one-off runs leave it unset. Raises an existing workspace to indefinite.
	// Mutually exclusive with runtimeRetentionDays.
	RuntimeRetention param.Field[LincV1SessionNewParamsRuntimeRetention] `json:"runtimeRetention"`
	// Days the runtime and its saved state are kept after the last activity. Defaults
	// to 1 for standalone sessions; workspace-mode conversations (workspaceKey) and
	// the C3 system key default to indefinite (see runtimeRetention). Once they are
	// deleted, commands to the session answer 410 linc_runtime_expired; its events
	// stay readable. A workspace keeps the value it was created with; a larger value
	// on a later conversation raises it. Applies to Vercel Sandbox runtimes; accepted
	// and stored on Daytona, where it has no effect. Mutually exclusive with
	// runtimeRetention.
	RuntimeRetentionDays param.Field[int64] `json:"runtimeRetentionDays"`
	// Optional caller-provided scoped Case.dev API key for the runtime.
	ScopedAPIKey param.Field[string] `json:"scopedApiKey"`
	// Processing tier for eligible OpenAI GPT models. Priority provides lower latency
	// at premium cost.
	ServiceTier param.Field[LincV1SessionNewParamsServiceTier] `json:"serviceTier"`
	// Defaults to local preinstallation. MCP is an opt-in, org-allowlisted rollout on
	// a separately pinned image; requires a new standalone session and no skillSlugs
	// preinstallation. Execution remains content-approval gated.
	SkillsDelivery param.Field[LincV1SessionNewParamsSkillsDelivery] `json:"skillsDelivery"`
	// Skills API slugs to install into the runtime sandbox before the native session
	// starts.
	SkillSlugs param.Field[[]string] `json:"skillSlugs"`
	// Optional flat string key-value tags stored on indexed session chunks for caller
	// filtering.
	Tags  param.Field[map[string]string] `json:"tags"`
	Title param.Field[string]            `json:"title"`
	// Legacy explicit whole-vault scope. Mutually exclusive with vaultScopes.
	VaultIDs param.Field[[]string] `json:"vaultIds"`
	// Exact object allowlist per vault. Empty objectIds denies object access for that
	// vault. Mutually exclusive with vaultIds.
	VaultScopes param.Field[[]LincV1SessionNewParamsVaultScope] `json:"vaultScopes"`
	// Opt-in persistent workspace identity. Requires conversationKey. Omit both fields
	// to preserve isolated legacy session behavior.
	WorkspaceKey    param.Field[string] `json:"workspaceKey"`
	AIReportingTags param.Field[string] `header:"ai-reporting-tags"`
	AIReportingUser param.Field[string] `header:"ai-reporting-user"`
}

func (r LincV1SessionNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Optional server-enforced capability profile. read_only grants only
// retrieval/inference service reads; session event ingestion remains bound to the
// exact managed runtime credential.
type LincV1SessionNewParamsCapabilityPolicy string

const (
	LincV1SessionNewParamsCapabilityPolicyReadOnly LincV1SessionNewParamsCapabilityPolicy = "read_only"
)

func (r LincV1SessionNewParamsCapabilityPolicy) IsKnown() bool {
	switch r {
	case LincV1SessionNewParamsCapabilityPolicyReadOnly:
		return true
	}
	return false
}

type LincV1SessionNewParamsExtension struct {
	// UTF-8 tool file content, at most 64KB.
	Content param.Field[string] `json:"content" api:"required"`
	// Bare .ts/.js filename or one-level subdir (e.g. create-automations.ts or
	// automations/index.ts). Each directory must include exactly one index.ts or
	// index.js entrypoint; helper files may accompany it. Platform names
	// (casedev/subagent), root index.ts/index.js, node_modules, hidden top-level
	// names, absolute paths, "..", and other extensions or nesting are rejected.
	Path param.Field[string] `json:"path" api:"required"`
}

func (r LincV1SessionNewParamsExtension) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// indefinite keeps the runtime and its saved state until the session (or, in
// workspace mode, its last conversation) is deleted, so a chat can resume after
// any idle gap. The default in workspace mode; standalone chats opt in with it,
// one-off runs leave it unset. Raises an existing workspace to indefinite.
// Mutually exclusive with runtimeRetentionDays.
type LincV1SessionNewParamsRuntimeRetention string

const (
	LincV1SessionNewParamsRuntimeRetentionIndefinite LincV1SessionNewParamsRuntimeRetention = "indefinite"
)

func (r LincV1SessionNewParamsRuntimeRetention) IsKnown() bool {
	switch r {
	case LincV1SessionNewParamsRuntimeRetentionIndefinite:
		return true
	}
	return false
}

// Processing tier for eligible OpenAI GPT models. Priority provides lower latency
// at premium cost.
type LincV1SessionNewParamsServiceTier string

const (
	LincV1SessionNewParamsServiceTierDefault  LincV1SessionNewParamsServiceTier = "default"
	LincV1SessionNewParamsServiceTierPriority LincV1SessionNewParamsServiceTier = "priority"
)

func (r LincV1SessionNewParamsServiceTier) IsKnown() bool {
	switch r {
	case LincV1SessionNewParamsServiceTierDefault, LincV1SessionNewParamsServiceTierPriority:
		return true
	}
	return false
}

// Defaults to local preinstallation. MCP is an opt-in, org-allowlisted rollout on
// a separately pinned image; requires a new standalone session and no skillSlugs
// preinstallation. Execution remains content-approval gated.
type LincV1SessionNewParamsSkillsDelivery string

const (
	LincV1SessionNewParamsSkillsDeliveryLocal LincV1SessionNewParamsSkillsDelivery = "local"
	LincV1SessionNewParamsSkillsDeliveryMcp   LincV1SessionNewParamsSkillsDelivery = "mcp"
)

func (r LincV1SessionNewParamsSkillsDelivery) IsKnown() bool {
	switch r {
	case LincV1SessionNewParamsSkillsDeliveryLocal, LincV1SessionNewParamsSkillsDeliveryMcp:
		return true
	}
	return false
}

type LincV1SessionNewParamsVaultScope struct {
	ObjectIDs param.Field[[]string] `json:"objectIds" api:"required"`
	VaultID   param.Field[string]   `json:"vaultId" api:"required"`
}

func (r LincV1SessionNewParamsVaultScope) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type LincV1SessionDeleteParams struct {
	// Why the session is being ended; recorded in the linc.session.ended event
	// payload. Unknown values fall back to user*deleted. The replaced*\* values
	// distinguish automatic session replacement (e.g. by C3) from a user-initiated
	// deletion.
	Reason param.Field[LincV1SessionDeleteParamsReason] `query:"reason"`
}

// URLQuery serializes [LincV1SessionDeleteParams]'s query parameters as
// `url.Values`.
func (r LincV1SessionDeleteParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Why the session is being ended; recorded in the linc.session.ended event
// payload. Unknown values fall back to user*deleted. The replaced*\* values
// distinguish automatic session replacement (e.g. by C3) from a user-initiated
// deletion.
type LincV1SessionDeleteParamsReason string

const (
	LincV1SessionDeleteParamsReasonUserDeleted                LincV1SessionDeleteParamsReason = "user_deleted"
	LincV1SessionDeleteParamsReasonReplacedScopeChanged       LincV1SessionDeleteParamsReason = "replaced_scope_changed"
	LincV1SessionDeleteParamsReasonReplacedMissingSession     LincV1SessionDeleteParamsReason = "replaced_missing_session"
	LincV1SessionDeleteParamsReasonReplacedRuntimeUnavailable LincV1SessionDeleteParamsReason = "replaced_runtime_unavailable"
)

func (r LincV1SessionDeleteParamsReason) IsKnown() bool {
	switch r {
	case LincV1SessionDeleteParamsReasonUserDeleted, LincV1SessionDeleteParamsReasonReplacedScopeChanged, LincV1SessionDeleteParamsReasonReplacedMissingSession, LincV1SessionDeleteParamsReasonReplacedRuntimeUnavailable:
		return true
	}
	return false
}

type LincV1SessionCancelParams struct {
	// Also clear queued steering/follow-up messages so the abort leaves the agent
	// fully idle. Cleared texts are returned in the `response.data.clearedQueue` field
	// of the response body. Without it, messages still queued when the abort settles
	// are auto-continued as a new run. Runtimes older than the Linc release that
	// supports this flag ignore it: the abort still happens but the queue is left
	// untouched.
	ClearQueue param.Field[bool] `json:"clearQueue"`
}

func (r LincV1SessionCancelParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type LincV1SessionDeleteOwnerIndexParams struct {
	// Opaque ownerKey whose indexed chunks should be purged.
	OwnerKey param.Field[string] `query:"ownerKey" api:"required"`
}

// URLQuery serializes [LincV1SessionDeleteOwnerIndexParams]'s query parameters as
// `url.Values`.
func (r LincV1SessionDeleteOwnerIndexParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type LincV1SessionIndexParams struct {
	ForceReindex param.Field[bool]              `json:"forceReindex"`
	OwnerKey     param.Field[string]            `json:"ownerKey"`
	Sync         param.Field[bool]              `json:"sync"`
	Tags         param.Field[map[string]string] `json:"tags"`
}

func (r LincV1SessionIndexParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type LincV1SessionIngestEventsParams struct {
	// Native Linc event frames to persist for replay.
	Frames param.Field[[]LincV1SessionIngestEventsParamsFrame] `json:"frames" api:"required"`
}

func (r LincV1SessionIngestEventsParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type LincV1SessionIngestEventsParamsFrame struct {
	// Native Linc event payload.
	Event param.Field[map[string]interface{}] `json:"event" api:"required"`
	// Monotonic native event sequence number.
	Seq param.Field[int64] `json:"seq" api:"required"`
	// Native Linc event type.
	Type param.Field[string] `json:"type" api:"required"`
}

func (r LincV1SessionIngestEventsParamsFrame) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type LincV1SessionReplaceScopeParams struct {
	// Legacy whole-vault scope. Mutually exclusive with vaultScopes.
	VaultIDs param.Field[[]string] `json:"vaultIds"`
	// Authoritative object allowlist for the next and later turns.
	VaultScopes param.Field[[]LincV1SessionReplaceScopeParamsVaultScope] `json:"vaultScopes"`
}

func (r LincV1SessionReplaceScopeParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type LincV1SessionReplaceScopeParamsVaultScope struct {
	ObjectIDs param.Field[[]string] `json:"objectIds" api:"required"`
	VaultID   param.Field[string]   `json:"vaultId" api:"required"`
}

func (r LincV1SessionReplaceScopeParamsVaultScope) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type LincV1SessionGetChunksParams struct {
	// 0-based ending chunk index (inclusive). Defaults to start. Maximum window is 10
	// chunks.
	End param.Field[int64] `query:"end"`
	// 0-based starting chunk index (inclusive).
	Start param.Field[int64] `query:"start"`
}

// URLQuery serializes [LincV1SessionGetChunksParams]'s query parameters as
// `url.Values`.
func (r LincV1SessionGetChunksParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type LincV1SessionGetEventsParams struct {
	// Alias for cursor. Ignored when cursor is also provided.
	AfterSeq param.Field[int64] `query:"afterSeq"`
	// Replay events with a sequence number greater than this cursor.
	Cursor param.Field[int64] `query:"cursor"`
	// Comma-separated Linc event types to omit from replay.
	ExcludeEventTypes param.Field[[]string] `query:"excludeEventTypes"`
	// Maximum number of events to return.
	Limit param.Field[int64] `query:"limit"`
	// asc (default) replays oldest first. desc returns the newest events first, still
	// after the cursor, so a small limit reads only the latest events.
	Order param.Field[LincV1SessionGetEventsParamsOrder] `query:"order"`
	// Comma-separated Linc event types to return; other types are omitted.
	Types param.Field[[]string] `query:"types"`
}

// URLQuery serializes [LincV1SessionGetEventsParams]'s query parameters as
// `url.Values`.
func (r LincV1SessionGetEventsParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// asc (default) replays oldest first. desc returns the newest events first, still
// after the cursor, so a small limit reads only the latest events.
type LincV1SessionGetEventsParamsOrder string

const (
	LincV1SessionGetEventsParamsOrderAsc  LincV1SessionGetEventsParamsOrder = "asc"
	LincV1SessionGetEventsParamsOrderDesc LincV1SessionGetEventsParamsOrder = "desc"
)

func (r LincV1SessionGetEventsParamsOrder) IsKnown() bool {
	switch r {
	case LincV1SessionGetEventsParamsOrderAsc, LincV1SessionGetEventsParamsOrderDesc:
		return true
	}
	return false
}

type LincV1SessionGetMessagesParams struct {
	// Alias for cursor. Ignored when cursor is also provided.
	AfterSeq param.Field[int64] `query:"afterSeq"`
	// Replay messages with a source event sequence number greater than this cursor.
	Cursor param.Field[int64] `query:"cursor"`
	// Maximum number of source events to scan for completed messages.
	Limit param.Field[int64] `query:"limit"`
}

// URLQuery serializes [LincV1SessionGetMessagesParams]'s query parameters as
// `url.Values`.
func (r LincV1SessionGetMessagesParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type LincV1SessionSearchParams struct {
	// Search query (concepts, ideas, decisions, or hard numbers).
	Query param.Field[string] `json:"query" api:"required"`
	// Optional Linc session IDs to exclude (for example, the active session).
	ExcludeSessionIDs   param.Field[[]string]                        `json:"excludeSessionIds"`
	MaxChunksPerSession param.Field[int64]                           `json:"maxChunksPerSession"`
	Method              param.Field[LincV1SessionSearchParamsMethod] `json:"method"`
	// Optional opaque owner scope set at session creation.
	OwnerKey param.Field[string] `json:"ownerKey"`
	// Optional allowlist of Linc session IDs to search.
	SessionIDs param.Field[[]string] `json:"sessionIds"`
	// Optional inclusive lower bound on chunk message timestamp (ISO-8601).
	Since param.Field[time.Time] `json:"since" format:"date-time"`
	// Optional flat key-value tag filter (JSONB containment).
	Tags param.Field[map[string]string] `json:"tags"`
	TopK param.Field[int64]             `json:"topK"`
	// Optional inclusive upper bound on chunk message timestamp (ISO-8601).
	Until param.Field[time.Time] `json:"until" format:"date-time"`
}

func (r LincV1SessionSearchParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type LincV1SessionSearchParamsMethod string

const (
	LincV1SessionSearchParamsMethodHybrid  LincV1SessionSearchParamsMethod = "hybrid"
	LincV1SessionSearchParamsMethodVector  LincV1SessionSearchParamsMethod = "vector"
	LincV1SessionSearchParamsMethodLexical LincV1SessionSearchParamsMethod = "lexical"
)

func (r LincV1SessionSearchParamsMethod) IsKnown() bool {
	switch r {
	case LincV1SessionSearchParamsMethodHybrid, LincV1SessionSearchParamsMethodVector, LincV1SessionSearchParamsMethodLexical:
		return true
	}
	return false
}

type LincV1SessionSendRpcParams struct {
	// Native Pi/Linc RPC command type. Prompt commands also require a string id for
	// idempotency.
	Type param.Field[string] `json:"type" api:"required"`
	// Command idempotency key. Required when type is prompt.
	ID param.Field[string] `json:"id"`
}

func (r LincV1SessionSendRpcParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}
