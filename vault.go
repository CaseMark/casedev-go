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

// Secure document storage with semantic search
//
// VaultService contains methods and other services that help with interacting with
// the casedev API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewVaultService] method instead.
type VaultService struct {
	Options []option.RequestOption
	// Vault object management, content access, and document operations
	Assemblies *VaultAssemblyService
	// Vault object management, content access, and document operations
	Zips *VaultZipService
	// Secure document storage with semantic search
	Folders *VaultFolderService
	Events  *VaultEventService
	// Secure document storage with semantic search
	Groups *VaultGroupService
	// Secure document storage with semantic search
	Multipart *VaultMultipartService
	Objects   *VaultObjectService
	// Vault-scoped persistent memory and semantic retrieval
	Memory *VaultMemoryService
}

// NewVaultService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewVaultService(opts ...option.RequestOption) (r *VaultService) {
	r = &VaultService{}
	r.Options = opts
	r.Assemblies = NewVaultAssemblyService(opts...)
	r.Zips = NewVaultZipService(opts...)
	r.Folders = NewVaultFolderService(opts...)
	r.Events = NewVaultEventService(opts...)
	r.Groups = NewVaultGroupService(opts...)
	r.Multipart = NewVaultMultipartService(opts...)
	r.Objects = NewVaultObjectService(opts...)
	r.Memory = NewVaultMemoryService(opts...)
	return
}

// Creates a new secure vault with dedicated S3 storage and vector search
// capabilities. Each vault provides isolated document storage with semantic search
// and OCR processing for legal document analysis and discovery.
func (r *VaultService) New(ctx context.Context, body VaultNewParams, opts ...option.RequestOption) (res *VaultNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "vault"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve detailed information about a specific vault, including storage
// configuration, chunking strategy, and usage statistics. Returns vault metadata,
// bucket information, and vector storage details.
func (r *VaultService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *VaultGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("vault/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Update vault settings including name, description, and group membership.
func (r *VaultService) Update(ctx context.Context, id string, body VaultUpdateParams, opts ...option.RequestOption) (res *VaultUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("vault/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// List all vaults for the authenticated organization. Returns vault metadata
// including name, description, storage configuration, and usage statistics.
// Pagination is opt-in: pass `limit` (1-200) to receive a bounded page, then
// replay `pagination.next_cursor` as `?cursor=` while `pagination.has_more` is
// true. A request with neither `limit` nor `cursor` still returns every vault, and
// `pagination.limit` is null. That default will become a bounded page in a future
// release — paginate now to avoid the change.
func (r *VaultService) List(ctx context.Context, query VaultListParams, opts ...option.RequestOption) (res *VaultListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "vault"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Permanently deletes a vault and all its contents including documents, vectors,
// graph data, and S3 buckets. This operation cannot be undone. For large vaults,
// use the async=true query parameter to queue deletion in the background.
func (r *VaultService) Delete(ctx context.Context, id string, body VaultDeleteParams, opts ...option.RequestOption) (res *VaultDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("vault/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, &res, opts...)
	return res, err
}

// Confirm whether a direct-to-S3 vault upload succeeded or failed. This endpoint
// emits vault.upload.completed or vault.upload.failed events and is idempotent for
// repeated confirmations. Conditional fields: when success=true, sizeBytes is
// required; when success=false, errorCode and errorMessage are required. These
// rules are enforced server-side with specific 400 responses.
func (r *VaultService) ConfirmUpload(ctx context.Context, id string, objectID string, body VaultConfirmUploadParams, opts ...option.RequestOption) (res *VaultConfirmUploadResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if objectID == "" {
		err = errors.New("missing required objectId parameter")
		return nil, err
	}
	path := fmt.Sprintf("vault/%s/upload/%s/confirm", id, objectID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Triggers ingestion workflow for a vault object to extract text, generate chunks,
// and create embeddings. For supported file types (PDF, DOCX, PPTX, XLSX, TXT,
// RTF, XML, HTML, Markdown, CSV/TSV, JSON/YAML/TOML, common source code files,
// ZIP, audio, video), processing happens asynchronously. ZIP archives always
// return a processing response, are unpacked recursively up to 5 levels, and each
// extracted file is created as an independent vault object and ingested via the
// normal pipeline. For unsupported types (images, etc.), the file is marked as
// completed immediately without text extraction.
func (r *VaultService) Ingest(ctx context.Context, id string, objectID string, body VaultIngestParams, opts ...option.RequestOption) (res *VaultIngestResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if objectID == "" {
		err = errors.New("missing required objectId parameter")
		return nil, err
	}
	path := fmt.Sprintf("vault/%s/ingest/%s", id, objectID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Search across vault documents using hybrid vector + BM25 search (default), fast
// vector similarity search, or a simple vector fallback. Returns matching chunks
// and their source documents.
func (r *VaultService) Search(ctx context.Context, id string, body VaultSearchParams, opts ...option.RequestOption) (res *VaultSearchResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("vault/%s/search", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Generate a presigned URL for uploading files directly to a vault's S3 storage.
// After uploading to S3, confirm the upload result via POST
// /vault/:vaultId/upload/:objectId/confirm before triggering ingestion.
func (r *VaultService) Upload(ctx context.Context, id string, params VaultUploadParams, opts ...option.RequestOption) (res *VaultUploadResponse, err error) {
	if params.IdempotencyKey.Present {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey)))
	}
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("vault/%s/upload", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

type VaultNewResponse struct {
	// Unique vault identifier
	ID string `json:"id"`
	// Vault creation timestamp
	CreatedAt time.Time `json:"createdAt" format:"date-time"`
	// Vault description
	Description string `json:"description"`
	// The resolved embedding profile for this vault. Null for storage-only vaults.
	EmbeddingProfile VaultNewResponseEmbeddingProfile `json:"embeddingProfile" api:"nullable"`
	// Whether vector indexing is enabled for this vault
	EnableIndexing bool `json:"enableIndexing"`
	// S3 bucket name for document storage
	FilesBucket string `json:"filesBucket"`
	// Vector search index name. Null for storage-only vaults.
	IndexName string `json:"indexName" api:"nullable"`
	// Vault display name
	Name string `json:"name"`
	// AWS region for storage
	Region string `json:"region"`
	// S3 bucket name for vector embeddings. Null for storage-only vaults.
	VectorBucket string               `json:"vectorBucket" api:"nullable"`
	JSON         vaultNewResponseJSON `json:"-"`
}

// vaultNewResponseJSON contains the JSON metadata for the struct
// [VaultNewResponse]
type vaultNewResponseJSON struct {
	ID               apijson.Field
	CreatedAt        apijson.Field
	Description      apijson.Field
	EmbeddingProfile apijson.Field
	EnableIndexing   apijson.Field
	FilesBucket      apijson.Field
	IndexName        apijson.Field
	Name             apijson.Field
	Region           apijson.Field
	VectorBucket     apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *VaultNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultNewResponseJSON) RawJSON() string {
	return r.raw
}

// The resolved embedding profile for this vault. Null for storage-only vaults.
type VaultNewResponseEmbeddingProfile struct {
	// Vector dimension used by this vault
	Dimensions int64 `json:"dimensions"`
	// Embedding model catalog key
	Model string `json:"model"`
	// Embedding provider
	Provider string                               `json:"provider"`
	JSON     vaultNewResponseEmbeddingProfileJSON `json:"-"`
}

// vaultNewResponseEmbeddingProfileJSON contains the JSON metadata for the struct
// [VaultNewResponseEmbeddingProfile]
type vaultNewResponseEmbeddingProfileJSON struct {
	Dimensions  apijson.Field
	Model       apijson.Field
	Provider    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *VaultNewResponseEmbeddingProfile) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultNewResponseEmbeddingProfileJSON) RawJSON() string {
	return r.raw
}

type VaultGetResponse struct {
	// Vault identifier
	ID string `json:"id" api:"required"`
	// Vault creation timestamp
	CreatedAt time.Time `json:"createdAt" api:"required" format:"date-time"`
	// S3 bucket for document storage
	FilesBucket string `json:"filesBucket" api:"required"`
	// Vault name
	Name string `json:"name" api:"required"`
	// AWS region
	Region string `json:"region" api:"required"`
	// Document chunking strategy configuration
	ChunkStrategy VaultGetResponseChunkStrategy `json:"chunkStrategy"`
	// Vault description
	Description string `json:"description"`
	// Search index name
	IndexName string `json:"indexName"`
	// KMS key for encryption
	KmsKeyID string `json:"kmsKeyId"`
	// Additional vault metadata
	Metadata interface{} `json:"metadata"`
	// Total storage size in bytes
	TotalBytes int64 `json:"totalBytes"`
	// Number of stored documents
	TotalObjects int64 `json:"totalObjects"`
	// Number of vector embeddings
	TotalVectors int64 `json:"totalVectors"`
	// Last update timestamp
	UpdatedAt time.Time `json:"updatedAt" format:"date-time"`
	// S3 bucket for vector embeddings
	VectorBucket string               `json:"vectorBucket" api:"nullable"`
	JSON         vaultGetResponseJSON `json:"-"`
}

// vaultGetResponseJSON contains the JSON metadata for the struct
// [VaultGetResponse]
type vaultGetResponseJSON struct {
	ID            apijson.Field
	CreatedAt     apijson.Field
	FilesBucket   apijson.Field
	Name          apijson.Field
	Region        apijson.Field
	ChunkStrategy apijson.Field
	Description   apijson.Field
	IndexName     apijson.Field
	KmsKeyID      apijson.Field
	Metadata      apijson.Field
	TotalBytes    apijson.Field
	TotalObjects  apijson.Field
	TotalVectors  apijson.Field
	UpdatedAt     apijson.Field
	VectorBucket  apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *VaultGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultGetResponseJSON) RawJSON() string {
	return r.raw
}

// Document chunking strategy configuration
type VaultGetResponseChunkStrategy struct {
	// Target size for each chunk in tokens
	ChunkSize int64 `json:"chunkSize"`
	// Chunking method (e.g., 'semantic', 'fixed')
	Method string `json:"method"`
	// Minimum chunk size in tokens
	MinChunkSize int64 `json:"minChunkSize"`
	// Number of overlapping tokens between chunks
	Overlap int64                             `json:"overlap"`
	JSON    vaultGetResponseChunkStrategyJSON `json:"-"`
}

// vaultGetResponseChunkStrategyJSON contains the JSON metadata for the struct
// [VaultGetResponseChunkStrategy]
type vaultGetResponseChunkStrategyJSON struct {
	ChunkSize    apijson.Field
	Method       apijson.Field
	MinChunkSize apijson.Field
	Overlap      apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *VaultGetResponseChunkStrategy) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultGetResponseChunkStrategyJSON) RawJSON() string {
	return r.raw
}

type VaultUpdateResponse struct {
	// Vault identifier
	ID string `json:"id"`
	// Document chunking strategy configuration
	ChunkStrategy interface{} `json:"chunkStrategy"`
	// Vault creation timestamp
	CreatedAt time.Time `json:"createdAt" format:"date-time"`
	// Vault description
	Description string `json:"description" api:"nullable"`
	// S3 bucket for document storage
	FilesBucket string `json:"filesBucket"`
	// Search index name
	IndexName string `json:"indexName"`
	// KMS key for encryption
	KmsKeyID string `json:"kmsKeyId"`
	// Additional vault metadata
	Metadata interface{} `json:"metadata"`
	// Vault name
	Name string `json:"name"`
	// AWS region
	Region string `json:"region"`
	// Total storage size in bytes
	TotalBytes int64 `json:"totalBytes"`
	// Number of stored documents
	TotalObjects int64 `json:"totalObjects"`
	// Number of vector embeddings
	TotalVectors int64 `json:"totalVectors"`
	// Last update timestamp
	UpdatedAt time.Time `json:"updatedAt" format:"date-time"`
	// S3 bucket for vector embeddings
	VectorBucket string                  `json:"vectorBucket" api:"nullable"`
	JSON         vaultUpdateResponseJSON `json:"-"`
}

// vaultUpdateResponseJSON contains the JSON metadata for the struct
// [VaultUpdateResponse]
type vaultUpdateResponseJSON struct {
	ID            apijson.Field
	ChunkStrategy apijson.Field
	CreatedAt     apijson.Field
	Description   apijson.Field
	FilesBucket   apijson.Field
	IndexName     apijson.Field
	KmsKeyID      apijson.Field
	Metadata      apijson.Field
	Name          apijson.Field
	Region        apijson.Field
	TotalBytes    apijson.Field
	TotalObjects  apijson.Field
	TotalVectors  apijson.Field
	UpdatedAt     apijson.Field
	VectorBucket  apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *VaultUpdateResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultUpdateResponseJSON) RawJSON() string {
	return r.raw
}

type VaultListResponse struct {
	Pagination VaultListResponsePagination `json:"pagination"`
	// Number of vaults in this response
	Total int64 `json:"total"`
	// Present only with `include_totals=true`. Covers every vault matching the
	// filters, across all pages.
	Totals VaultListResponseTotals  `json:"totals"`
	Vaults []VaultListResponseVault `json:"vaults"`
	JSON   vaultListResponseJSON    `json:"-"`
}

// vaultListResponseJSON contains the JSON metadata for the struct
// [VaultListResponse]
type vaultListResponseJSON struct {
	Pagination  apijson.Field
	Total       apijson.Field
	Totals      apijson.Field
	Vaults      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *VaultListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultListResponseJSON) RawJSON() string {
	return r.raw
}

type VaultListResponsePagination struct {
	HasMore    bool                            `json:"has_more"`
	Limit      int64                           `json:"limit" api:"nullable"`
	NextCursor string                          `json:"next_cursor" api:"nullable"`
	JSON       vaultListResponsePaginationJSON `json:"-"`
}

// vaultListResponsePaginationJSON contains the JSON metadata for the struct
// [VaultListResponsePagination]
type vaultListResponsePaginationJSON struct {
	HasMore     apijson.Field
	Limit       apijson.Field
	NextCursor  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *VaultListResponsePagination) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultListResponsePaginationJSON) RawJSON() string {
	return r.raw
}

// Present only with `include_totals=true`. Covers every vault matching the
// filters, across all pages.
type VaultListResponseTotals struct {
	TotalBytes   int64                       `json:"totalBytes"`
	TotalObjects int64                       `json:"totalObjects"`
	Vaults       int64                       `json:"vaults"`
	JSON         vaultListResponseTotalsJSON `json:"-"`
}

// vaultListResponseTotalsJSON contains the JSON metadata for the struct
// [VaultListResponseTotals]
type vaultListResponseTotalsJSON struct {
	TotalBytes   apijson.Field
	TotalObjects apijson.Field
	Vaults       apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *VaultListResponseTotals) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultListResponseTotalsJSON) RawJSON() string {
	return r.raw
}

type VaultListResponseVault struct {
	// Vault identifier
	ID string `json:"id"`
	// Vault creation timestamp
	CreatedAt time.Time `json:"createdAt" format:"date-time"`
	// Vault description
	Description string `json:"description"`
	// Vault name
	Name string `json:"name"`
	// Total storage size in bytes
	TotalBytes int64 `json:"totalBytes"`
	// Number of stored documents
	TotalObjects int64                      `json:"totalObjects"`
	JSON         vaultListResponseVaultJSON `json:"-"`
}

// vaultListResponseVaultJSON contains the JSON metadata for the struct
// [VaultListResponseVault]
type vaultListResponseVaultJSON struct {
	ID           apijson.Field
	CreatedAt    apijson.Field
	Description  apijson.Field
	Name         apijson.Field
	TotalBytes   apijson.Field
	TotalObjects apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *VaultListResponseVault) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultListResponseVaultJSON) RawJSON() string {
	return r.raw
}

type VaultDeleteResponse struct {
	DeletedVault VaultDeleteResponseDeletedVault `json:"deletedVault"`
	// Either 'deleted' or 'deletion_queued'
	Status  string                  `json:"status"`
	Success bool                    `json:"success"`
	JSON    vaultDeleteResponseJSON `json:"-"`
}

// vaultDeleteResponseJSON contains the JSON metadata for the struct
// [VaultDeleteResponse]
type vaultDeleteResponseJSON struct {
	DeletedVault apijson.Field
	Status       apijson.Field
	Success      apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *VaultDeleteResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultDeleteResponseJSON) RawJSON() string {
	return r.raw
}

type VaultDeleteResponseDeletedVault struct {
	ID             string                              `json:"id"`
	BytesFreed     int64                               `json:"bytesFreed"`
	Name           string                              `json:"name"`
	ObjectsDeleted int64                               `json:"objectsDeleted"`
	VectorsDeleted int64                               `json:"vectorsDeleted"`
	JSON           vaultDeleteResponseDeletedVaultJSON `json:"-"`
}

// vaultDeleteResponseDeletedVaultJSON contains the JSON metadata for the struct
// [VaultDeleteResponseDeletedVault]
type vaultDeleteResponseDeletedVaultJSON struct {
	ID             apijson.Field
	BytesFreed     apijson.Field
	Name           apijson.Field
	ObjectsDeleted apijson.Field
	VectorsDeleted apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *VaultDeleteResponseDeletedVault) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultDeleteResponseDeletedVaultJSON) RawJSON() string {
	return r.raw
}

type VaultConfirmUploadResponse struct {
	AlreadyConfirmed bool `json:"alreadyConfirmed"`
	// Present when autoIngest was requested on a successful confirmation
	Ingest   VaultConfirmUploadResponseIngest `json:"ingest"`
	ObjectID string                           `json:"objectId"`
	Status   VaultConfirmUploadResponseStatus `json:"status"`
	VaultID  string                           `json:"vaultId"`
	JSON     vaultConfirmUploadResponseJSON   `json:"-"`
}

// vaultConfirmUploadResponseJSON contains the JSON metadata for the struct
// [VaultConfirmUploadResponse]
type vaultConfirmUploadResponseJSON struct {
	AlreadyConfirmed apijson.Field
	Ingest           apijson.Field
	ObjectID         apijson.Field
	Status           apijson.Field
	VaultID          apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *VaultConfirmUploadResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultConfirmUploadResponseJSON) RawJSON() string {
	return r.raw
}

// Present when autoIngest was requested on a successful confirmation
type VaultConfirmUploadResponseIngest struct {
	Error      string                               `json:"error"`
	StatusCode int64                                `json:"statusCode"`
	Triggered  bool                                 `json:"triggered"`
	WorkflowID string                               `json:"workflowId" api:"nullable"`
	JSON       vaultConfirmUploadResponseIngestJSON `json:"-"`
}

// vaultConfirmUploadResponseIngestJSON contains the JSON metadata for the struct
// [VaultConfirmUploadResponseIngest]
type vaultConfirmUploadResponseIngestJSON struct {
	Error       apijson.Field
	StatusCode  apijson.Field
	Triggered   apijson.Field
	WorkflowID  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *VaultConfirmUploadResponseIngest) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultConfirmUploadResponseIngestJSON) RawJSON() string {
	return r.raw
}

type VaultConfirmUploadResponseStatus string

const (
	VaultConfirmUploadResponseStatusCompleted VaultConfirmUploadResponseStatus = "completed"
	VaultConfirmUploadResponseStatusFailed    VaultConfirmUploadResponseStatus = "failed"
)

func (r VaultConfirmUploadResponseStatus) IsKnown() bool {
	switch r {
	case VaultConfirmUploadResponseStatusCompleted, VaultConfirmUploadResponseStatusFailed:
		return true
	}
	return false
}

type VaultIngestResponse struct {
	// Human-readable status message
	Message string `json:"message" api:"required"`
	// ID of the vault object being processed
	ObjectID string `json:"objectId" api:"required"`
	// Current ingestion status. 'stored' for file types without text extraction (no
	// chunks/vectors created).
	Status VaultIngestResponseStatus `json:"status" api:"required"`
	// Workflow run ID for tracking progress. Null for file types that skip processing.
	WorkflowID string `json:"workflowId" api:"required,nullable"`
	// True when the document is waiting for ingestion capacity. It starts
	// automatically; workflowId is null until then.
	Queued bool                    `json:"queued"`
	JSON   vaultIngestResponseJSON `json:"-"`
}

// vaultIngestResponseJSON contains the JSON metadata for the struct
// [VaultIngestResponse]
type vaultIngestResponseJSON struct {
	Message     apijson.Field
	ObjectID    apijson.Field
	Status      apijson.Field
	WorkflowID  apijson.Field
	Queued      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *VaultIngestResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultIngestResponseJSON) RawJSON() string {
	return r.raw
}

// Current ingestion status. 'stored' for file types without text extraction (no
// chunks/vectors created).
type VaultIngestResponseStatus string

const (
	VaultIngestResponseStatusProcessing VaultIngestResponseStatus = "processing"
	VaultIngestResponseStatusStored     VaultIngestResponseStatus = "stored"
)

func (r VaultIngestResponseStatus) IsKnown() bool {
	switch r {
	case VaultIngestResponseStatusProcessing, VaultIngestResponseStatusStored:
		return true
	}
	return false
}

type VaultSearchResponse struct {
	// Relevant text chunks with similarity scores and page locations
	Chunks []VaultSearchResponseChunk `json:"chunks"`
	// Search method used
	Method string `json:"method"`
	// Original search query
	Query   string                      `json:"query"`
	Sources []VaultSearchResponseSource `json:"sources"`
	// ID of the searched vault
	VaultID string                  `json:"vault_id"`
	JSON    vaultSearchResponseJSON `json:"-"`
}

// vaultSearchResponseJSON contains the JSON metadata for the struct
// [VaultSearchResponse]
type vaultSearchResponseJSON struct {
	Chunks      apijson.Field
	Method      apijson.Field
	Query       apijson.Field
	Sources     apijson.Field
	VaultID     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *VaultSearchResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultSearchResponseJSON) RawJSON() string {
	return r.raw
}

type VaultSearchResponseChunk struct {
	// Index of the chunk within the document (0-based)
	ChunkIndex int64 `json:"chunk_index"`
	// Vector similarity distance (lower is more similar)
	Distance float64 `json:"distance"`
	// Source media timestamp for the last word in the chunk. Present only for
	// media-backed transcripts with real word timing.
	EndMs int64 `json:"end_ms"`
	// Filename of the chunk's source document; null when the vector's object ID no
	// longer matches a vault object (stale index entry)
	Filename string `json:"filename" api:"nullable"`
	// ID of the source document
	ObjectID string `json:"object_id"`
	// PDF page number where the chunk ends (1-indexed). Null for non-PDF documents or
	// documents ingested before page tracking was added.
	PageEnd int64 `json:"page_end" api:"nullable"`
	// PDF page number where the chunk begins (1-indexed). Null for non-PDF documents
	// or documents ingested before page tracking was added.
	PageStart int64 `json:"page_start" api:"nullable"`
	// Relevance score (deprecated, use distance or hybridScore)
	Score float64 `json:"score"`
	// Source identifier (deprecated, use object_id)
	Source string `json:"source"`
	// Source media timestamp for the first word in the chunk. Present only for
	// media-backed transcripts with real word timing.
	StartMs int64 `json:"start_ms"`
	// Passage of the chunk that best matches the query (up to 1,000 characters).
	// Shorter chunks are returned whole.
	Text string `json:"text"`
	// True when the chunk holds more text than was returned. Fetch the rest with GET
	// /vault/:id/objects/:objectId/chunks.
	TextTruncated bool `json:"text_truncated"`
	// Ending word index (0-based) in the OCR word list. Use with GET
	// /vault/:id/objects/:objectId/ocr-words to retrieve bounding boxes for
	// highlighting.
	WordEndIndex int64 `json:"word_end_index" api:"nullable"`
	// Starting word index (0-based) in the OCR word list. Use with GET
	// /vault/:id/objects/:objectId/ocr-words to retrieve bounding boxes for
	// highlighting.
	WordStartIndex int64                        `json:"word_start_index" api:"nullable"`
	JSON           vaultSearchResponseChunkJSON `json:"-"`
}

// vaultSearchResponseChunkJSON contains the JSON metadata for the struct
// [VaultSearchResponseChunk]
type vaultSearchResponseChunkJSON struct {
	ChunkIndex     apijson.Field
	Distance       apijson.Field
	EndMs          apijson.Field
	Filename       apijson.Field
	ObjectID       apijson.Field
	PageEnd        apijson.Field
	PageStart      apijson.Field
	Score          apijson.Field
	Source         apijson.Field
	StartMs        apijson.Field
	Text           apijson.Field
	TextTruncated  apijson.Field
	WordEndIndex   apijson.Field
	WordStartIndex apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *VaultSearchResponseChunk) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultSearchResponseChunkJSON) RawJSON() string {
	return r.raw
}

type VaultSearchResponseSource struct {
	ID                   string                        `json:"id"`
	ChunkCount           int64                         `json:"chunkCount"`
	CreatedAt            time.Time                     `json:"createdAt" format:"date-time"`
	Filename             string                        `json:"filename"`
	IngestionCompletedAt time.Time                     `json:"ingestionCompletedAt" format:"date-time"`
	PageCount            int64                         `json:"pageCount"`
	TextLength           int64                         `json:"textLength"`
	JSON                 vaultSearchResponseSourceJSON `json:"-"`
}

// vaultSearchResponseSourceJSON contains the JSON metadata for the struct
// [VaultSearchResponseSource]
type vaultSearchResponseSourceJSON struct {
	ID                   apijson.Field
	ChunkCount           apijson.Field
	CreatedAt            apijson.Field
	Filename             apijson.Field
	IngestionCompletedAt apijson.Field
	PageCount            apijson.Field
	TextLength           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *VaultSearchResponseSource) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultSearchResponseSourceJSON) RawJSON() string {
	return r.raw
}

type VaultUploadResponse struct {
	// True when this idempotency key already identifies a confirmed upload
	AlreadyUploaded bool `json:"alreadyUploaded"`
	// Whether the file will be automatically indexed
	AutoIndex bool `json:"auto_index"`
	// Whether the vault supports indexing. False for storage-only vaults.
	EnableIndexing bool `json:"enableIndexing"`
	// URL expiration time in seconds
	ExpiresIn float64 `json:"expiresIn"`
	// Client-defined provenance metadata associated with the file
	FileOrigin   map[string]interface{}          `json:"file_origin" api:"nullable"`
	Instructions VaultUploadResponseInstructions `json:"instructions" api:"nullable"`
	// Whether the file is marked as AI-generated work product
	IsAIGenerated bool `json:"is_ai_generated"`
	// Next API endpoint to call for processing
	NextStep string `json:"next_step" api:"nullable"`
	// Unique identifier for the uploaded object
	ObjectID string `json:"objectId"`
	// Folder path for hierarchy if provided
	Path string `json:"path" api:"nullable"`
	// S3 object key for the file
	S3Key string `json:"s3Key"`
	// Presigned URL for uploading the file
	UploadURL string                  `json:"uploadUrl" api:"nullable"`
	JSON      vaultUploadResponseJSON `json:"-"`
}

// vaultUploadResponseJSON contains the JSON metadata for the struct
// [VaultUploadResponse]
type vaultUploadResponseJSON struct {
	AlreadyUploaded apijson.Field
	AutoIndex       apijson.Field
	EnableIndexing  apijson.Field
	ExpiresIn       apijson.Field
	FileOrigin      apijson.Field
	Instructions    apijson.Field
	IsAIGenerated   apijson.Field
	NextStep        apijson.Field
	ObjectID        apijson.Field
	Path            apijson.Field
	S3Key           apijson.Field
	UploadURL       apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *VaultUploadResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultUploadResponseJSON) RawJSON() string {
	return r.raw
}

type VaultUploadResponseInstructions struct {
	Headers interface{}                         `json:"headers"`
	Method  string                              `json:"method"`
	Note    string                              `json:"note"`
	JSON    vaultUploadResponseInstructionsJSON `json:"-"`
}

// vaultUploadResponseInstructionsJSON contains the JSON metadata for the struct
// [VaultUploadResponseInstructions]
type vaultUploadResponseInstructionsJSON struct {
	Headers     apijson.Field
	Method      apijson.Field
	Note        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *VaultUploadResponseInstructions) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultUploadResponseInstructionsJSON) RawJSON() string {
	return r.raw
}

type VaultNewParams struct {
	// Display name for the vault
	Name param.Field[string] `json:"name" api:"required"`
	// Optional description of the vault's purpose
	Description param.Field[string] `json:"description"`
	// Optional embedding model for this vault. Defaults to casemark/embed-v1.
	// Determines the S3 Vectors index dimension and which model is used at both ingest
	// and search time. The vault is locked to this model after creation — use a
	// re-embed flow to change later. Ignored when enableIndexing is false. Note:
	// `casemark/llama-nemotron-embed-vl-1b-v2` is a deprecated alias for
	// `casemark/embed-v1` (retained for SDK backward compatibility); new integrations
	// should use `casemark/embed-v1` directly.
	EmbeddingModel param.Field[VaultNewParamsEmbeddingModel] `json:"embeddingModel"`
	// Enable vector indexing and search capabilities. Set to false for storage-only
	// vaults.
	EnableIndexing param.Field[bool] `json:"enableIndexing"`
	// Assign the vault to a vault group for access control. Required when using a
	// group-scoped API key.
	GroupID param.Field[string] `json:"groupId"`
	// Optional metadata to attach to the vault (e.g., { containsPHI: true } for HIPAA
	// compliance tracking)
	Metadata param.Field[interface{}] `json:"metadata"`
}

func (r VaultNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Optional embedding model for this vault. Defaults to casemark/embed-v1.
// Determines the S3 Vectors index dimension and which model is used at both ingest
// and search time. The vault is locked to this model after creation — use a
// re-embed flow to change later. Ignored when enableIndexing is false. Note:
// `casemark/llama-nemotron-embed-vl-1b-v2` is a deprecated alias for
// `casemark/embed-v1` (retained for SDK backward compatibility); new integrations
// should use `casemark/embed-v1` directly.
type VaultNewParamsEmbeddingModel string

const (
	VaultNewParamsEmbeddingModelOpenAITextEmbedding3Small        VaultNewParamsEmbeddingModel = "openai/text-embedding-3-small"
	VaultNewParamsEmbeddingModelOpenAITextEmbedding3Large        VaultNewParamsEmbeddingModel = "openai/text-embedding-3-large"
	VaultNewParamsEmbeddingModelVoyageVoyage3_5                  VaultNewParamsEmbeddingModel = "voyage/voyage-3.5"
	VaultNewParamsEmbeddingModelVoyageVoyageLaw2                 VaultNewParamsEmbeddingModel = "voyage/voyage-law-2"
	VaultNewParamsEmbeddingModelCohereEmbedV4_0                  VaultNewParamsEmbeddingModel = "cohere/embed-v4.0"
	VaultNewParamsEmbeddingModelGoogleGeminiEmbedding2           VaultNewParamsEmbeddingModel = "google/gemini-embedding-2"
	VaultNewParamsEmbeddingModelCasemarkEmbedV1                  VaultNewParamsEmbeddingModel = "casemark/embed-v1"
	VaultNewParamsEmbeddingModelCasemarkEmbedV2                  VaultNewParamsEmbeddingModel = "casemark/embed-v2"
	VaultNewParamsEmbeddingModelCasemarkEmbedV3                  VaultNewParamsEmbeddingModel = "casemark/embed-v3"
	VaultNewParamsEmbeddingModelCasemarkEmbedV4                  VaultNewParamsEmbeddingModel = "casemark/embed-v4"
	VaultNewParamsEmbeddingModelCasemarkLlamaNemotronEmbedVl1bV2 VaultNewParamsEmbeddingModel = "casemark/llama-nemotron-embed-vl-1b-v2"
)

func (r VaultNewParamsEmbeddingModel) IsKnown() bool {
	switch r {
	case VaultNewParamsEmbeddingModelOpenAITextEmbedding3Small, VaultNewParamsEmbeddingModelOpenAITextEmbedding3Large, VaultNewParamsEmbeddingModelVoyageVoyage3_5, VaultNewParamsEmbeddingModelVoyageVoyageLaw2, VaultNewParamsEmbeddingModelCohereEmbedV4_0, VaultNewParamsEmbeddingModelGoogleGeminiEmbedding2, VaultNewParamsEmbeddingModelCasemarkEmbedV1, VaultNewParamsEmbeddingModelCasemarkEmbedV2, VaultNewParamsEmbeddingModelCasemarkEmbedV3, VaultNewParamsEmbeddingModelCasemarkEmbedV4, VaultNewParamsEmbeddingModelCasemarkLlamaNemotronEmbedVl1bV2:
		return true
	}
	return false
}

type VaultUpdateParams struct {
	// New description for the vault. Set to null to remove.
	Description param.Field[string] `json:"description"`
	// Move the vault to a different group, or set to null to remove from its current
	// group.
	GroupID param.Field[string] `json:"groupId"`
	// New name for the vault
	Name param.Field[string] `json:"name"`
}

func (r VaultUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type VaultListParams struct {
	// Opaque continuation cursor from `pagination.next_cursor` of the previous page.
	// Must be replayed with the same API key scope and `query` that produced it.
	Cursor param.Field[string] `query:"cursor"`
	// When `true`, adds `totals` covering every vault matching the filters, not just
	// this page. Scans all objects in those vaults, so request it once per filter
	// change rather than on every page.
	IncludeTotals param.Field[bool] `query:"include_totals"`
	// Vaults per page (1-200). Omit to receive every vault. Supplying a cursor without
	// a limit uses 50.
	Limit param.Field[int64] `query:"limit"`
	// Case-insensitive substring match on the vault name.
	Query param.Field[string] `query:"query"`
}

// URLQuery serializes [VaultListParams]'s query parameters as `url.Values`.
func (r VaultListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type VaultDeleteParams struct {
	// If true and vault has many objects, queue deletion in background and return
	// immediately
	Async param.Field[bool] `query:"async"`
}

// URLQuery serializes [VaultDeleteParams]'s query parameters as `url.Values`.
func (r VaultDeleteParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type VaultConfirmUploadParams struct {
	// Whether the upload succeeded
	Success param.Field[bool] `json:"success" api:"required"`
	// When true and the object was uploaded with auto_index, trigger ingestion
	// immediately after a successful confirmation (no separate ingest call needed).
	// The ingest outcome is reported in the `ingest` response field; an ingest failure
	// does not fail the confirmation.
	AutoIngest param.Field[bool] `json:"autoIngest"`
	// Client-side error code. Required when success=false.
	ErrorCode param.Field[string] `json:"errorCode"`
	// Client-side error message. Required when success=false.
	ErrorMessage param.Field[string] `json:"errorMessage"`
	// S3 ETag for the uploaded object (optional if client cannot access ETag header).
	// Only meaningful when success=true.
	Etag param.Field[string] `json:"etag"`
	// Uploaded file size in bytes, including zero. Required when success=true and
	// verified against S3. Empty files can be stored and transferred, but cannot be
	// ingested.
	SizeBytes param.Field[int64] `json:"sizeBytes"`
}

func (r VaultConfirmUploadParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type VaultIngestParams struct {
	// Optional callback URL for asynchronous workflow completion.
	CallbackURL param.Field[string] `json:"callback_url" format:"uri"`
	// Optional PDF pages that must begin a new chunk segment. Overlap never crosses
	// these boundaries.
	PageBoundaries param.Field[[]int64] `json:"page_boundaries"`
}

func (r VaultIngestParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type VaultSearchParams struct {
	// Search query or question to find relevant documents
	Query param.Field[string] `json:"query" api:"required"`
	// Filters to narrow search results to specific documents
	Filters param.Field[VaultSearchParamsFilters] `json:"filters"`
	// Search method: 'hybrid' for combined vector + keyword ranking (default), 'fast'
	// for quick vector similarity search, 'vector' for a simple document listing
	// fallback
	Method param.Field[VaultSearchParamsMethod] `json:"method"`
	// Maximum number of results to return. Hybrid search supports 1 to 50; other
	// methods may support up to 100.
	TopK param.Field[int64] `json:"topK"`
}

func (r VaultSearchParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Filters to narrow search results to specific documents
type VaultSearchParamsFilters struct {
	// Filter to specific document(s) by object ID. Accepts a single ID or array of
	// IDs.
	ObjectID param.Field[VaultSearchParamsFiltersObjectIDUnion] `json:"object_id"`
	// Restrict vector-backed retrieval to chunks wholly contained in this inclusive
	// PDF page range. Supported by vector, hybrid, and fast methods.
	PageRange   param.Field[VaultSearchParamsFiltersPageRange] `json:"page_range"`
	ExtraFields map[string]interface{}                         `json:"-,extras"`
}

func (r VaultSearchParamsFilters) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Filter to specific document(s) by object ID. Accepts a single ID or array of
// IDs.
//
// Satisfied by [shared.UnionString], [VaultSearchParamsFiltersObjectIDArray].
type VaultSearchParamsFiltersObjectIDUnion interface {
	ImplementsVaultSearchParamsFiltersObjectIDUnion()
}

type VaultSearchParamsFiltersObjectIDArray []string

func (r VaultSearchParamsFiltersObjectIDArray) ImplementsVaultSearchParamsFiltersObjectIDUnion() {}

// Restrict vector-backed retrieval to chunks wholly contained in this inclusive
// PDF page range. Supported by vector, hybrid, and fast methods.
type VaultSearchParamsFiltersPageRange struct {
	Start param.Field[int64] `json:"start" api:"required"`
	End   param.Field[int64] `json:"end"`
}

func (r VaultSearchParamsFiltersPageRange) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Search method: 'hybrid' for combined vector + keyword ranking (default), 'fast'
// for quick vector similarity search, 'vector' for a simple document listing
// fallback
type VaultSearchParamsMethod string

const (
	VaultSearchParamsMethodHybrid VaultSearchParamsMethod = "hybrid"
	VaultSearchParamsMethodFast   VaultSearchParamsMethod = "fast"
	VaultSearchParamsMethodVector VaultSearchParamsMethod = "vector"
)

func (r VaultSearchParamsMethod) IsKnown() bool {
	switch r {
	case VaultSearchParamsMethodHybrid, VaultSearchParamsMethodFast, VaultSearchParamsMethodVector:
		return true
	}
	return false
}

type VaultUploadParams struct {
	// MIME type of the file (e.g., application/pdf, image/jpeg)
	ContentType param.Field[string] `json:"contentType" api:"required"`
	// Name of the file to upload
	Filename param.Field[string] `json:"filename" api:"required"`
	// Whether to automatically process and index the file for search
	AutoIndex param.Field[bool] `json:"auto_index"`
	// Optional client-defined provenance metadata. Returned with the object and
	// queryable through the object-list API.
	FileOrigin param.Field[map[string]interface{}] `json:"file_origin"`
	// Marks the file as AI-generated work product (e.g. uploaded by an agent) rather
	// than a user-provided source document. Persisted on the object and returned by
	// object listings so clients can distinguish provenance.
	IsAIGenerated param.Field[bool] `json:"is_ai_generated"`
	// Additional metadata to associate with the file
	Metadata param.Field[interface{}] `json:"metadata"`
	// Optional folder path, excluding the filename, for hierarchy preservation. Allows
	// integrations to maintain source folder structure from systems like NetDocs,
	// Clio, or Smokeball. Example: '/Discovery/Depositions/2024'
	Path param.Field[string] `json:"path"`
	// File size in bytes (optional, including zero, max 5GB for single PUT uploads).
	// When provided, enforces exact file size at S3 level. Empty files can be stored
	// and transferred, but cannot be ingested.
	SizeBytes      param.Field[int64]  `json:"sizeBytes"`
	IdempotencyKey param.Field[string] `header:"Idempotency-Key"`
}

func (r VaultUploadParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}
