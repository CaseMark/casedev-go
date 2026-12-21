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

// VaultObjectService contains methods and other services that help with
// interacting with the casedev API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewVaultObjectService] method instead.
type VaultObjectService struct {
	Options []option.RequestOption
}

// NewVaultObjectService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewVaultObjectService(opts ...option.RequestOption) (r *VaultObjectService) {
	r = &VaultObjectService{}
	r.Options = opts
	return
}

// Retrieves metadata for a specific document in a vault and generates a temporary
// download URL. The download URL expires after 1 hour for security. This endpoint
// also updates the file size if it wasn't previously calculated.
func (r *VaultObjectService) Get(ctx context.Context, id string, objectID string, opts ...option.RequestOption) (res *VaultObjectGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if objectID == "" {
		err = errors.New("missing required objectId parameter")
		return nil, err
	}
	path := fmt.Sprintf("vault/%s/objects/%s", id, objectID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Update a document's filename, folder path, or metadata. Use this to rename files
// or organize them into virtual folders. The path is a folder, not a complete file
// path, and is stored separately from the filename.
func (r *VaultObjectService) Update(ctx context.Context, id string, objectID string, body VaultObjectUpdateParams, opts ...option.RequestOption) (res *VaultObjectUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if objectID == "" {
		err = errors.New("missing required objectId parameter")
		return nil, err
	}
	path := fmt.Sprintf("vault/%s/objects/%s", id, objectID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Retrieve the objects stored in a specific vault, oldest first, including
// document metadata, ingestion status, and processing statistics. Pass `limit` to
// page through large vaults: when `pagination.has_more` is true, the response is
// incomplete and `pagination.next_cursor` fetches the rest.
func (r *VaultObjectService) List(ctx context.Context, id string, query VaultObjectListParams, opts ...option.RequestOption) (res *VaultObjectListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("vault/%s/objects", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Permanently deletes a document from the vault including all associated vectors,
// chunks, graph data, and the original file. This operation cannot be undone.
func (r *VaultObjectService) Delete(ctx context.Context, id string, objectID string, body VaultObjectDeleteParams, opts ...option.RequestOption) (res *VaultObjectDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if objectID == "" {
		err = errors.New("missing required objectId parameter")
		return nil, err
	}
	path := fmt.Sprintf("vault/%s/objects/%s", id, objectID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, &res, opts...)
	return res, err
}

// Merges one or more PDF vault objects onto the end of an existing PDF vault
// object. Sync mode is the default and overwrites the target in place before
// returning. Async mode returns 202 immediately and reports completion through
// vault.object.append webhooks. Optionally rewrites citation links in the original
// target into internal PDF jumps and adds back links on appended pages. The target
// object’s ingestion state is not affected; appended pages are not searchable.
func (r *VaultObjectService) Append(ctx context.Context, id string, objectID string, params VaultObjectAppendParams, opts ...option.RequestOption) (res *VaultObjectAppendResponse, err error) {
	if params.IdempotencyKey.Present {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey)))
	}
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if objectID == "" {
		err = errors.New("missing required objectId parameter")
		return nil, err
	}
	path := fmt.Sprintf("vault/%s/objects/%s/append", id, objectID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Generate presigned URLs for direct S3 operations (GET, PUT, DELETE, HEAD) on
// vault objects. This allows secure, time-limited access to files without proxying
// through the API. Essential for large document uploads/downloads in legal
// workflows.
func (r *VaultObjectService) NewPresignedURL(ctx context.Context, id string, objectID string, body VaultObjectNewPresignedURLParams, opts ...option.RequestOption) (res *VaultObjectNewPresignedURLResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if objectID == "" {
		err = errors.New("missing required objectId parameter")
		return nil, err
	}
	path := fmt.Sprintf("vault/%s/objects/%s/presigned-url", id, objectID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Downloads a file from a vault by redirecting to a short-lived presigned S3 URL.
// Useful for retrieving contracts, depositions, case files, and other legal
// documents stored in your vault. With format=pdf, a spreadsheet or presentation
// downloads as its PDF version (see POST /vault/{id}/objects/{objectId}/pdf); a
// PDF downloads as usual.
func (r *VaultObjectService) Download(ctx context.Context, id string, objectID string, query VaultObjectDownloadParams, opts ...option.RequestOption) (res *http.Response, err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "application/octet-stream")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if objectID == "" {
		err = errors.New("missing required objectId parameter")
		return nil, err
	}
	path := fmt.Sprintf("vault/%s/objects/%s/download", id, objectID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Retrieves full extracted chunk text for a processed vault object. Use this after
// search when a truncated preview is not enough and you need the exact chunk text
// or adjacent chunks for surrounding context such as tables, exhibit lists, or
// multi-part passages.
func (r *VaultObjectService) GetChunks(ctx context.Context, id string, objectID string, query VaultObjectGetChunksParams, opts ...option.RequestOption) (res *VaultObjectGetChunksResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if objectID == "" {
		err = errors.New("missing required objectId parameter")
		return nil, err
	}
	path := fmt.Sprintf("vault/%s/objects/%s/chunks", id, objectID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Retrieves word-level OCR bounding box data for a processed PDF document. Each
// word includes its text, normalized bounding box coordinates (0-1 range),
// confidence score, and global word index. Use this data to highlight specific
// text ranges in a PDF viewer based on word indices from search results.
func (r *VaultObjectService) GetOcrWords(ctx context.Context, id string, objectID string, query VaultObjectGetOcrWordsParams, opts ...option.RequestOption) (res *VaultObjectGetOcrWordsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if objectID == "" {
		err = errors.New("missing required objectId parameter")
		return nil, err
	}
	path := fmt.Sprintf("vault/%s/objects/%s/ocr-words", id, objectID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Retrieves the raw text of a processed vault object split by page. The object
// must have completed ingestion before pages can be retrieved — for PDFs this
// requires the OCR pipeline to have finished writing the per-page sidecar, so
// freshly uploaded PDFs return 400 with the current `ingestionStatus` until
// processing completes. For PDFs this returns the per-page OCR text. For plain
// text files (txt, md, source code, court reporter transcripts) the text is split
// using right-aligned page-number markers when present (preserving the original
// document numbering, including continuations like Volume 2 starting at page 234),
// falling back to form-feed (\f) page-break characters, and finally a single page
// if neither signal is present. Use the optional `start` and `end` query
// parameters to fetch a specific inclusive page range. Pages with no text are
// omitted.
func (r *VaultObjectService) GetPages(ctx context.Context, id string, objectID string, query VaultObjectGetPagesParams, opts ...option.RequestOption) (res *VaultObjectGetPagesResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if objectID == "" {
		err = errors.New("missing required objectId parameter")
		return nil, err
	}
	path := fmt.Sprintf("vault/%s/objects/%s/pages", id, objectID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Retrieves the full extracted text content from a processed vault object,
// page-numbered (--- Page N --- markers) when the source document is paginated.
// Useful for document review, analysis, or export. The object must have completed
// processing before text can be retrieved.
func (r *VaultObjectService) GetText(ctx context.Context, id string, objectID string, opts ...option.RequestOption) (res *VaultObjectGetTextResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if objectID == "" {
		err = errors.New("missing required objectId parameter")
		return nil, err
	}
	path := fmt.Sprintf("vault/%s/objects/%s/text", id, objectID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Starts an asynchronous merge that creates a new PDF vault object. Source objects
// are unchanged. Missing searchable PDF renditions are generated on demand before
// combining. Completion is reported through vault.object.merge webhooks.
func (r *VaultObjectService) Merge(ctx context.Context, id string, params VaultObjectMergeParams, opts ...option.RequestOption) (res *VaultObjectMergeResponse, err error) {
	if params.IdempotencyKey.Present {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey)))
	}
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("vault/%s/objects/merge", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Copies storage and search data without downloading the file through the client.
// Moves preserve object IDs; copies return new IDs. Extracted ZIP children travel
// with their parent. Retry failed objects with the same Idempotency-Key;
// successful objects are replayed without transfer. Object ID order does not
// affect the key.
func (r *VaultObjectService) Move(ctx context.Context, id string, params VaultObjectMoveParams, opts ...option.RequestOption) (res *VaultObjectMoveResponse, err error) {
	if params.IdempotencyKey.Present {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey)))
	}
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("vault/%s/objects/move", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Atomically moves up to 500 files to a folder. Authoritative transcription
// results follow source media. Selecting a transcription result requires selecting
// its source media too. Source and destination folders remain durable even when
// empty. Metadata only; requires vault-wide write access and vault ownership.
func (r *VaultObjectService) Organize(ctx context.Context, id string, body VaultObjectOrganizeParams, opts ...option.RequestOption) (res *VaultObjectOrganizeResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("vault/%s/objects/organize", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Starts making the PDF version of a spreadsheet (.xlsx, .xlsm, .xlsb, .xls, .ods,
// .numbers, .csv, .tsv), presentation (.pptx, .pptm, .ppt, .odp) or Word document
// (.docx, .docm, .doc, .rtf, .odt). Spreadsheets and presentations get one
// automatically when ingested. Word documents get one only on request. You can
// also request a PDF for objects stored without ingestion. Use force=true to
// remake a completed PDF. Each visible sheet prints on landscape Letter at 100%
// scale, down the rows and then across the columns, with no repeated header rows.
// Hidden sheets, rows and columns are left out and listed. A presentation prints
// one page per visible slide at the slide's own size, without speaker notes.
// Hidden slides are left out, and `sheets` is empty. A Word document prints every
// page at its own page size, without comments. Its `sheets` list is empty and
// nothing is skipped. The PDF is a copy. The object, its text and its search index
// are unchanged. Completion is reported through vault.object.pdf.completed or
// vault.object.pdf.failed. Download it with GET
// /vault/{id}/objects/{objectId}/download?format=pdf.
func (r *VaultObjectService) ToPdf(ctx context.Context, id string, objectID string, body VaultObjectToPdfParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	if objectID == "" {
		err = errors.New("missing required objectId parameter")
		return err
	}
	path := fmt.Sprintf("vault/%s/objects/%s/pdf", id, objectID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, nil, opts...)
	return err
}

type VaultObjectGetResponse struct {
	// Object ID
	ID string `json:"id" api:"required"`
	// MIME type
	ContentType string `json:"contentType" api:"required"`
	// Upload timestamp
	CreatedAt time.Time `json:"createdAt" api:"required" format:"date-time"`
	// Presigned S3 download URL
	DownloadURL string `json:"downloadUrl" api:"required"`
	// URL expiration time in seconds
	ExpiresIn int64 `json:"expiresIn" api:"required"`
	// Original filename
	Filename string `json:"filename" api:"required"`
	// Processing status (pending, processing, completed, failed)
	IngestionStatus string `json:"ingestionStatus" api:"required"`
	// Vault ID
	VaultID string `json:"vaultId" api:"required"`
	// Number of text chunks created
	ChunkCount int64 `json:"chunkCount"`
	// Client-defined provenance metadata associated with the file
	FileOrigin map[string]interface{} `json:"file_origin" api:"nullable"`
	// Error details when ingestion fails
	IngestionError string `json:"ingestionError" api:"nullable"`
	// Whether the file was marked as AI-generated work product at upload time
	IsAIGenerated bool `json:"is_ai_generated"`
	// Additional metadata
	Metadata interface{} `json:"metadata"`
	// Number of pages (for documents)
	PageCount int64 `json:"pageCount"`
	// Optional folder path for hierarchy preservation
	Path string `json:"path" api:"nullable"`
	// File size in bytes
	SizeBytes int64 `json:"sizeBytes"`
	// Length of extracted text
	TextLength int64 `json:"textLength"`
	// Object ID of the completed transcript (if available)
	TranscriptObjectID string `json:"transcript_object_id" api:"nullable"`
	// Number of embedding vectors generated
	VectorCount int64                      `json:"vectorCount"`
	JSON        vaultObjectGetResponseJSON `json:"-"`
}

// vaultObjectGetResponseJSON contains the JSON metadata for the struct
// [VaultObjectGetResponse]
type vaultObjectGetResponseJSON struct {
	ID                 apijson.Field
	ContentType        apijson.Field
	CreatedAt          apijson.Field
	DownloadURL        apijson.Field
	ExpiresIn          apijson.Field
	Filename           apijson.Field
	IngestionStatus    apijson.Field
	VaultID            apijson.Field
	ChunkCount         apijson.Field
	FileOrigin         apijson.Field
	IngestionError     apijson.Field
	IsAIGenerated      apijson.Field
	Metadata           apijson.Field
	PageCount          apijson.Field
	Path               apijson.Field
	SizeBytes          apijson.Field
	TextLength         apijson.Field
	TranscriptObjectID apijson.Field
	VectorCount        apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *VaultObjectGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectGetResponseJSON) RawJSON() string {
	return r.raw
}

type VaultObjectUpdateResponse struct {
	// Object ID
	ID string `json:"id"`
	// MIME type
	ContentType string `json:"contentType"`
	// Updated filename
	Filename string `json:"filename"`
	// Processing status
	IngestionStatus string `json:"ingestionStatus"`
	// Full metadata object
	Metadata interface{} `json:"metadata"`
	// Folder path for hierarchy preservation
	Path string `json:"path" api:"nullable"`
	// File size in bytes
	SizeBytes int64 `json:"sizeBytes"`
	// Last update timestamp
	UpdatedAt time.Time `json:"updatedAt" format:"date-time"`
	// Vault ID
	VaultID string                        `json:"vaultId"`
	JSON    vaultObjectUpdateResponseJSON `json:"-"`
}

// vaultObjectUpdateResponseJSON contains the JSON metadata for the struct
// [VaultObjectUpdateResponse]
type vaultObjectUpdateResponseJSON struct {
	ID              apijson.Field
	ContentType     apijson.Field
	Filename        apijson.Field
	IngestionStatus apijson.Field
	Metadata        apijson.Field
	Path            apijson.Field
	SizeBytes       apijson.Field
	UpdatedAt       apijson.Field
	VaultID         apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *VaultObjectUpdateResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectUpdateResponseJSON) RawJSON() string {
	return r.raw
}

type VaultObjectListResponse struct {
	// Number of objects in this response. Equals the vault total only when
	// `pagination.has_more` is false; use `totals.objects` for the total across pages.
	Count      float64                           `json:"count" api:"required"`
	Objects    []VaultObjectListResponseObject   `json:"objects" api:"required"`
	Pagination VaultObjectListResponsePagination `json:"pagination" api:"required"`
	// The ID of the vault
	VaultID string `json:"vaultId" api:"required"`
	// Present only with `include_totals=true`. Covers every object matching the
	// filters, across all pages.
	Totals VaultObjectListResponseTotals `json:"totals"`
	JSON   vaultObjectListResponseJSON   `json:"-"`
}

// vaultObjectListResponseJSON contains the JSON metadata for the struct
// [VaultObjectListResponse]
type vaultObjectListResponseJSON struct {
	Count       apijson.Field
	Objects     apijson.Field
	Pagination  apijson.Field
	VaultID     apijson.Field
	Totals      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *VaultObjectListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectListResponseJSON) RawJSON() string {
	return r.raw
}

type VaultObjectListResponseObject struct {
	// Unique object identifier
	ID string `json:"id" api:"required"`
	// MIME type of the document
	ContentType string `json:"contentType" api:"required"`
	// Document upload timestamp
	CreatedAt time.Time `json:"createdAt" api:"required" format:"date-time"`
	// Original filename of the uploaded document
	Filename string `json:"filename" api:"required"`
	// Processing status of the document
	IngestionStatus string `json:"ingestionStatus" api:"required"`
	// Number of text chunks created for vectorization
	ChunkCount float64 `json:"chunkCount"`
	// Client-defined provenance metadata associated with the file
	FileOrigin map[string]interface{} `json:"file_origin" api:"nullable"`
	// Canonical folder path, excluding the filename even for legacy ZIP imports.
	FolderPath string `json:"folderPath"`
	// Processing completion timestamp
	IngestionCompletedAt time.Time `json:"ingestionCompletedAt" format:"date-time"`
	// Failure reason when ingestion status is a failed state
	IngestionError string `json:"ingestionError" api:"nullable"`
	// When ingestion processing began
	IngestionStartedAt time.Time `json:"ingestionStartedAt" api:"nullable" format:"date-time"`
	// Durable workflow run ID for the active or last ingestion attempt. Null while a
	// dispatch claim is being reconciled or when no workflow applies.
	IngestionWorkflowID string `json:"ingestionWorkflowId" api:"nullable"`
	// Whether the file was marked as AI-generated work product at upload time
	IsAIGenerated bool `json:"is_ai_generated"`
	// Custom metadata associated with the document
	Metadata interface{} `json:"metadata"`
	// Number of pages in the document
	PageCount float64 `json:"pageCount"`
	// Optional folder path for hierarchy preservation from source systems
	Path string `json:"path" api:"nullable"`
	// File size in bytes
	SizeBytes float64 `json:"sizeBytes"`
	// Custom tags associated with the document
	Tags []string `json:"tags"`
	// Total character count of extracted text
	TextLength float64 `json:"textLength"`
	// Number of vectors generated for semantic search
	VectorCount float64                           `json:"vectorCount"`
	JSON        vaultObjectListResponseObjectJSON `json:"-"`
}

// vaultObjectListResponseObjectJSON contains the JSON metadata for the struct
// [VaultObjectListResponseObject]
type vaultObjectListResponseObjectJSON struct {
	ID                   apijson.Field
	ContentType          apijson.Field
	CreatedAt            apijson.Field
	Filename             apijson.Field
	IngestionStatus      apijson.Field
	ChunkCount           apijson.Field
	FileOrigin           apijson.Field
	FolderPath           apijson.Field
	IngestionCompletedAt apijson.Field
	IngestionError       apijson.Field
	IngestionStartedAt   apijson.Field
	IngestionWorkflowID  apijson.Field
	IsAIGenerated        apijson.Field
	Metadata             apijson.Field
	PageCount            apijson.Field
	Path                 apijson.Field
	SizeBytes            apijson.Field
	Tags                 apijson.Field
	TextLength           apijson.Field
	VectorCount          apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *VaultObjectListResponseObject) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectListResponseObjectJSON) RawJSON() string {
	return r.raw
}

type VaultObjectListResponsePagination struct {
	// Whether more objects exist beyond this page.
	HasMore bool `json:"has_more" api:"required"`
	// Page size applied, or null when every object was returned.
	Limit int64 `json:"limit" api:"required,nullable"`
	// Pass as `cursor` to fetch the next page. Null on the final page.
	NextCursor string                                `json:"next_cursor" api:"required,nullable"`
	JSON       vaultObjectListResponsePaginationJSON `json:"-"`
}

// vaultObjectListResponsePaginationJSON contains the JSON metadata for the struct
// [VaultObjectListResponsePagination]
type vaultObjectListResponsePaginationJSON struct {
	HasMore     apijson.Field
	Limit       apijson.Field
	NextCursor  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *VaultObjectListResponsePagination) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectListResponsePaginationJSON) RawJSON() string {
	return r.raw
}

// Present only with `include_totals=true`. Covers every object matching the
// filters, across all pages.
type VaultObjectListResponseTotals struct {
	// Number of matching objects
	Objects int64 `json:"objects"`
	// Combined size of matching objects
	TotalBytes float64                           `json:"totalBytes"`
	JSON       vaultObjectListResponseTotalsJSON `json:"-"`
}

// vaultObjectListResponseTotalsJSON contains the JSON metadata for the struct
// [VaultObjectListResponseTotals]
type vaultObjectListResponseTotalsJSON struct {
	Objects     apijson.Field
	TotalBytes  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *VaultObjectListResponseTotals) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectListResponseTotalsJSON) RawJSON() string {
	return r.raw
}

type VaultObjectDeleteResponse struct {
	DeletedObject VaultObjectDeleteResponseDeletedObject `json:"deletedObject"`
	Success       bool                                   `json:"success"`
	JSON          vaultObjectDeleteResponseJSON          `json:"-"`
}

// vaultObjectDeleteResponseJSON contains the JSON metadata for the struct
// [VaultObjectDeleteResponse]
type vaultObjectDeleteResponseJSON struct {
	DeletedObject apijson.Field
	Success       apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *VaultObjectDeleteResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectDeleteResponseJSON) RawJSON() string {
	return r.raw
}

type VaultObjectDeleteResponseDeletedObject struct {
	// Deleted object ID
	ID string `json:"id"`
	// Original filename
	Filename string `json:"filename"`
	// Size of deleted file in bytes
	SizeBytes int64 `json:"sizeBytes"`
	// Number of vectors deleted
	VectorsDeleted int64                                      `json:"vectorsDeleted"`
	JSON           vaultObjectDeleteResponseDeletedObjectJSON `json:"-"`
}

// vaultObjectDeleteResponseDeletedObjectJSON contains the JSON metadata for the
// struct [VaultObjectDeleteResponseDeletedObject]
type vaultObjectDeleteResponseDeletedObjectJSON struct {
	ID             apijson.Field
	Filename       apijson.Field
	SizeBytes      apijson.Field
	VectorsDeleted apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *VaultObjectDeleteResponseDeletedObject) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectDeleteResponseDeletedObjectJSON) RawJSON() string {
	return r.raw
}

type VaultObjectAppendResponse struct {
	ID string `json:"id"`
	// Last 1-indexed page added by this append operation.
	AppendedPageEnd int64 `json:"appendedPageEnd"`
	// First 1-indexed page added by this append operation.
	AppendedPageStart int64                         `json:"appendedPageStart"`
	Bates             interface{}                   `json:"bates"`
	Checksum          string                        `json:"checksum"`
	ContentType       string                        `json:"contentType"`
	CreatedAt         time.Time                     `json:"createdAt" format:"date-time"`
	DownloadURL       string                        `json:"downloadUrl"`
	ExpiresIn         int64                         `json:"expiresIn"`
	Filename          string                        `json:"filename"`
	IngestionStatus   string                        `json:"ingestionStatus"`
	Metadata          interface{}                   `json:"metadata"`
	ObjectID          string                        `json:"objectId"`
	PageCount         int64                         `json:"pageCount"`
	SizeBytes         int64                         `json:"sizeBytes"`
	VaultID           string                        `json:"vaultId"`
	JSON              vaultObjectAppendResponseJSON `json:"-"`
}

// vaultObjectAppendResponseJSON contains the JSON metadata for the struct
// [VaultObjectAppendResponse]
type vaultObjectAppendResponseJSON struct {
	ID                apijson.Field
	AppendedPageEnd   apijson.Field
	AppendedPageStart apijson.Field
	Bates             apijson.Field
	Checksum          apijson.Field
	ContentType       apijson.Field
	CreatedAt         apijson.Field
	DownloadURL       apijson.Field
	ExpiresIn         apijson.Field
	Filename          apijson.Field
	IngestionStatus   apijson.Field
	Metadata          apijson.Field
	ObjectID          apijson.Field
	PageCount         apijson.Field
	SizeBytes         apijson.Field
	VaultID           apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *VaultObjectAppendResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectAppendResponseJSON) RawJSON() string {
	return r.raw
}

type VaultObjectNewPresignedURLResponse struct {
	// URL expiration timestamp
	ExpiresAt time.Time `json:"expiresAt" format:"date-time"`
	// URL expiration time in seconds
	ExpiresIn int64 `json:"expiresIn"`
	// Original filename
	Filename string `json:"filename"`
	// Usage instructions and examples
	Instructions interface{}                                `json:"instructions"`
	Metadata     VaultObjectNewPresignedURLResponseMetadata `json:"metadata"`
	// The object identifier
	ObjectID string `json:"objectId"`
	// The operation type
	Operation string `json:"operation"`
	// The presigned URL for direct S3 access
	PresignedURL string `json:"presignedUrl"`
	// S3 object key
	S3Key string `json:"s3Key"`
	// Which file the URL points at
	Variant VaultObjectNewPresignedURLResponseVariant `json:"variant"`
	// The vault identifier
	VaultID string                                 `json:"vaultId"`
	JSON    vaultObjectNewPresignedURLResponseJSON `json:"-"`
}

// vaultObjectNewPresignedURLResponseJSON contains the JSON metadata for the struct
// [VaultObjectNewPresignedURLResponse]
type vaultObjectNewPresignedURLResponseJSON struct {
	ExpiresAt    apijson.Field
	ExpiresIn    apijson.Field
	Filename     apijson.Field
	Instructions apijson.Field
	Metadata     apijson.Field
	ObjectID     apijson.Field
	Operation    apijson.Field
	PresignedURL apijson.Field
	S3Key        apijson.Field
	Variant      apijson.Field
	VaultID      apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *VaultObjectNewPresignedURLResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectNewPresignedURLResponseJSON) RawJSON() string {
	return r.raw
}

type VaultObjectNewPresignedURLResponseMetadata struct {
	Bucket      string `json:"bucket"`
	ContentType string `json:"contentType"`
	Region      string `json:"region"`
	// Size of the file the URL points at
	SizeBytes int64                                          `json:"sizeBytes"`
	JSON      vaultObjectNewPresignedURLResponseMetadataJSON `json:"-"`
}

// vaultObjectNewPresignedURLResponseMetadataJSON contains the JSON metadata for
// the struct [VaultObjectNewPresignedURLResponseMetadata]
type vaultObjectNewPresignedURLResponseMetadataJSON struct {
	Bucket      apijson.Field
	ContentType apijson.Field
	Region      apijson.Field
	SizeBytes   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *VaultObjectNewPresignedURLResponseMetadata) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectNewPresignedURLResponseMetadataJSON) RawJSON() string {
	return r.raw
}

// Which file the URL points at
type VaultObjectNewPresignedURLResponseVariant string

const (
	VaultObjectNewPresignedURLResponseVariantOriginal VaultObjectNewPresignedURLResponseVariant = "original"
	VaultObjectNewPresignedURLResponseVariantView     VaultObjectNewPresignedURLResponseVariant = "view"
)

func (r VaultObjectNewPresignedURLResponseVariant) IsKnown() bool {
	switch r {
	case VaultObjectNewPresignedURLResponseVariantOriginal, VaultObjectNewPresignedURLResponseVariantView:
		return true
	}
	return false
}

type VaultObjectGetChunksResponse struct {
	// Full chunk objects for the requested range
	Chunks []VaultObjectGetChunksResponseChunk `json:"chunks" api:"required"`
	// The object ID
	ObjectID string `json:"object_id" api:"required"`
	// Total number of chunks stored for the object
	TotalChunks int64 `json:"total_chunks" api:"required"`
	// The vault ID
	VaultID string                           `json:"vault_id" api:"required"`
	JSON    vaultObjectGetChunksResponseJSON `json:"-"`
}

// vaultObjectGetChunksResponseJSON contains the JSON metadata for the struct
// [VaultObjectGetChunksResponse]
type vaultObjectGetChunksResponseJSON struct {
	Chunks      apijson.Field
	ObjectID    apijson.Field
	TotalChunks apijson.Field
	VaultID     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *VaultObjectGetChunksResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectGetChunksResponseJSON) RawJSON() string {
	return r.raw
}

type VaultObjectGetChunksResponseChunk struct {
	// Chunk index within the document
	Index int64 `json:"index" api:"required"`
	// Last page covered by the chunk, if page mapping is available
	PageEnd int64 `json:"page_end" api:"required,nullable"`
	// First page covered by the chunk, if page mapping is available
	PageStart int64 `json:"page_start" api:"required,nullable"`
	// Full text for the chunk
	Text string `json:"text" api:"required"`
	// Last OCR word index covered by the chunk, if available
	WordEndIndex int64 `json:"word_end_index" api:"required,nullable"`
	// First OCR word index covered by the chunk, if available
	WordStartIndex int64 `json:"word_start_index" api:"required,nullable"`
	// Source media timestamp for the last word in the chunk. Present only for
	// media-backed transcripts with real word timing.
	EndMs int64 `json:"end_ms"`
	// Source media timestamp for the first word in the chunk. Present only for
	// media-backed transcripts with real word timing.
	StartMs int64                                 `json:"start_ms"`
	JSON    vaultObjectGetChunksResponseChunkJSON `json:"-"`
}

// vaultObjectGetChunksResponseChunkJSON contains the JSON metadata for the struct
// [VaultObjectGetChunksResponseChunk]
type vaultObjectGetChunksResponseChunkJSON struct {
	Index          apijson.Field
	PageEnd        apijson.Field
	PageStart      apijson.Field
	Text           apijson.Field
	WordEndIndex   apijson.Field
	WordStartIndex apijson.Field
	EndMs          apijson.Field
	StartMs        apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *VaultObjectGetChunksResponseChunk) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectGetChunksResponseChunkJSON) RawJSON() string {
	return r.raw
}

type VaultObjectGetOcrWordsResponse struct {
	// When the OCR data was extracted
	CreatedAt time.Time `json:"createdAt" format:"date-time"`
	// The object ID
	ObjectID string `json:"objectId"`
	// Total number of pages in the document
	PageCount int64 `json:"pageCount"`
	// Per-page word data with bounding boxes
	Pages []VaultObjectGetOcrWordsResponsePage `json:"pages"`
	// Total number of words extracted from the document
	TotalWords int64                              `json:"totalWords"`
	JSON       vaultObjectGetOcrWordsResponseJSON `json:"-"`
}

// vaultObjectGetOcrWordsResponseJSON contains the JSON metadata for the struct
// [VaultObjectGetOcrWordsResponse]
type vaultObjectGetOcrWordsResponseJSON struct {
	CreatedAt   apijson.Field
	ObjectID    apijson.Field
	PageCount   apijson.Field
	Pages       apijson.Field
	TotalWords  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *VaultObjectGetOcrWordsResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectGetOcrWordsResponseJSON) RawJSON() string {
	return r.raw
}

type VaultObjectGetOcrWordsResponsePage struct {
	// Page number (1-indexed)
	Page  int64                                     `json:"page"`
	Words []VaultObjectGetOcrWordsResponsePagesWord `json:"words"`
	JSON  vaultObjectGetOcrWordsResponsePageJSON    `json:"-"`
}

// vaultObjectGetOcrWordsResponsePageJSON contains the JSON metadata for the struct
// [VaultObjectGetOcrWordsResponsePage]
type vaultObjectGetOcrWordsResponsePageJSON struct {
	Page        apijson.Field
	Words       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *VaultObjectGetOcrWordsResponsePage) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectGetOcrWordsResponsePageJSON) RawJSON() string {
	return r.raw
}

type VaultObjectGetOcrWordsResponsePagesWord struct {
	// Bounding box [x0, y0, x1, y1] normalized to 0-1 range
	Bbox []float64 `json:"bbox"`
	// OCR confidence score (0-1)
	Confidence float64 `json:"confidence" api:"nullable"`
	// The word text
	Text string `json:"text"`
	// Global word index across the entire document (0-based)
	WordIndex int64                                       `json:"wordIndex"`
	JSON      vaultObjectGetOcrWordsResponsePagesWordJSON `json:"-"`
}

// vaultObjectGetOcrWordsResponsePagesWordJSON contains the JSON metadata for the
// struct [VaultObjectGetOcrWordsResponsePagesWord]
type vaultObjectGetOcrWordsResponsePagesWordJSON struct {
	Bbox        apijson.Field
	Confidence  apijson.Field
	Text        apijson.Field
	WordIndex   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *VaultObjectGetOcrWordsResponsePagesWord) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectGetOcrWordsResponsePagesWordJSON) RawJSON() string {
	return r.raw
}

type VaultObjectGetPagesResponse struct {
	Metadata VaultObjectGetPagesResponseMetadata `json:"metadata" api:"required"`
	// Per-page OCR text in ascending page order
	Pages []VaultObjectGetPagesResponsePage `json:"pages" api:"required"`
	JSON  vaultObjectGetPagesResponseJSON   `json:"-"`
}

// vaultObjectGetPagesResponseJSON contains the JSON metadata for the struct
// [VaultObjectGetPagesResponse]
type vaultObjectGetPagesResponseJSON struct {
	Metadata    apijson.Field
	Pages       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *VaultObjectGetPagesResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectGetPagesResponseJSON) RawJSON() string {
	return r.raw
}

type VaultObjectGetPagesResponseMetadata struct {
	Filename string `json:"filename" api:"required"`
	ObjectID string `json:"object_id" api:"required"`
	// Total number of pages with extracted text in the document
	PageCount int64 `json:"page_count" api:"required"`
	// Number of pages returned after applying the range filter
	ReturnedPages int64 `json:"returned_pages" api:"required"`
	// Where the page text came from. `ocr` for PDFs (per-page OCR sidecar). `txt` for
	// plain-text files split on form-feed (\f) characters.
	Source  VaultObjectGetPagesResponseMetadataSource `json:"source" api:"required"`
	VaultID string                                    `json:"vault_id" api:"required"`
	// Echoes the end query param if provided
	End int64 `json:"end" api:"nullable"`
	// Echoes the start query param if provided
	Start int64                                   `json:"start" api:"nullable"`
	JSON  vaultObjectGetPagesResponseMetadataJSON `json:"-"`
}

// vaultObjectGetPagesResponseMetadataJSON contains the JSON metadata for the
// struct [VaultObjectGetPagesResponseMetadata]
type vaultObjectGetPagesResponseMetadataJSON struct {
	Filename      apijson.Field
	ObjectID      apijson.Field
	PageCount     apijson.Field
	ReturnedPages apijson.Field
	Source        apijson.Field
	VaultID       apijson.Field
	End           apijson.Field
	Start         apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *VaultObjectGetPagesResponseMetadata) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectGetPagesResponseMetadataJSON) RawJSON() string {
	return r.raw
}

// Where the page text came from. `ocr` for PDFs (per-page OCR sidecar). `txt` for
// plain-text files split on form-feed (\f) characters.
type VaultObjectGetPagesResponseMetadataSource string

const (
	VaultObjectGetPagesResponseMetadataSourceOcr VaultObjectGetPagesResponseMetadataSource = "ocr"
	VaultObjectGetPagesResponseMetadataSourceTxt VaultObjectGetPagesResponseMetadataSource = "txt"
)

func (r VaultObjectGetPagesResponseMetadataSource) IsKnown() bool {
	switch r {
	case VaultObjectGetPagesResponseMetadataSourceOcr, VaultObjectGetPagesResponseMetadataSourceTxt:
		return true
	}
	return false
}

type VaultObjectGetPagesResponsePage struct {
	// Page number (1-indexed)
	Page int64 `json:"page" api:"required"`
	// OCR text for this page
	Text string                              `json:"text" api:"required"`
	JSON vaultObjectGetPagesResponsePageJSON `json:"-"`
}

// vaultObjectGetPagesResponsePageJSON contains the JSON metadata for the struct
// [VaultObjectGetPagesResponsePage]
type vaultObjectGetPagesResponsePageJSON struct {
	Page        apijson.Field
	Text        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *VaultObjectGetPagesResponsePage) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectGetPagesResponsePageJSON) RawJSON() string {
	return r.raw
}

type VaultObjectGetTextResponse struct {
	Metadata VaultObjectGetTextResponseMetadata `json:"metadata" api:"required"`
	// Full concatenated text content from all chunks
	Text string                         `json:"text" api:"required"`
	JSON vaultObjectGetTextResponseJSON `json:"-"`
}

// vaultObjectGetTextResponseJSON contains the JSON metadata for the struct
// [VaultObjectGetTextResponse]
type vaultObjectGetTextResponseJSON struct {
	Metadata    apijson.Field
	Text        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *VaultObjectGetTextResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectGetTextResponseJSON) RawJSON() string {
	return r.raw
}

type VaultObjectGetTextResponseMetadata struct {
	// Number of text chunks the document was split into
	ChunkCount int64 `json:"chunk_count" api:"required"`
	// Original filename of the document
	Filename string `json:"filename" api:"required"`
	// Total character count of the extracted text
	Length int64 `json:"length" api:"required"`
	// The object ID
	ObjectID string `json:"object_id" api:"required"`
	// The vault ID
	VaultID string `json:"vault_id" api:"required"`
	// When the document processing completed
	IngestionCompletedAt time.Time                              `json:"ingestion_completed_at" format:"date-time"`
	JSON                 vaultObjectGetTextResponseMetadataJSON `json:"-"`
}

// vaultObjectGetTextResponseMetadataJSON contains the JSON metadata for the struct
// [VaultObjectGetTextResponseMetadata]
type vaultObjectGetTextResponseMetadataJSON struct {
	ChunkCount           apijson.Field
	Filename             apijson.Field
	Length               apijson.Field
	ObjectID             apijson.Field
	VaultID              apijson.Field
	IngestionCompletedAt apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *VaultObjectGetTextResponseMetadata) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectGetTextResponseMetadataJSON) RawJSON() string {
	return r.raw
}

type VaultObjectMergeResponse struct {
	ClientReference string                         `json:"clientReference"`
	ObjectID        string                         `json:"objectId"`
	Status          VaultObjectMergeResponseStatus `json:"status"`
	WorkflowID      string                         `json:"workflowId"`
	JSON            vaultObjectMergeResponseJSON   `json:"-"`
}

// vaultObjectMergeResponseJSON contains the JSON metadata for the struct
// [VaultObjectMergeResponse]
type vaultObjectMergeResponseJSON struct {
	ClientReference apijson.Field
	ObjectID        apijson.Field
	Status          apijson.Field
	WorkflowID      apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *VaultObjectMergeResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectMergeResponseJSON) RawJSON() string {
	return r.raw
}

type VaultObjectMergeResponseStatus string

const (
	VaultObjectMergeResponseStatusProcessing VaultObjectMergeResponseStatus = "processing"
)

func (r VaultObjectMergeResponseStatus) IsKnown() bool {
	switch r {
	case VaultObjectMergeResponseStatusProcessing:
		return true
	}
	return false
}

type VaultObjectMoveResponse struct {
	DestinationVaultID string                      `json:"destinationVaultId"`
	Mode               string                      `json:"mode"`
	Results            []interface{}               `json:"results"`
	SourceVaultID      string                      `json:"sourceVaultId"`
	JSON               vaultObjectMoveResponseJSON `json:"-"`
}

// vaultObjectMoveResponseJSON contains the JSON metadata for the struct
// [VaultObjectMoveResponse]
type vaultObjectMoveResponseJSON struct {
	DestinationVaultID apijson.Field
	Mode               apijson.Field
	Results            apijson.Field
	SourceVaultID      apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *VaultObjectMoveResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectMoveResponseJSON) RawJSON() string {
	return r.raw
}

type VaultObjectOrganizeResponse struct {
	FolderPaths []string                          `json:"folderPaths"`
	Moves       []VaultObjectOrganizeResponseMove `json:"moves"`
	JSON        vaultObjectOrganizeResponseJSON   `json:"-"`
}

// vaultObjectOrganizeResponseJSON contains the JSON metadata for the struct
// [VaultObjectOrganizeResponse]
type vaultObjectOrganizeResponseJSON struct {
	FolderPaths apijson.Field
	Moves       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *VaultObjectOrganizeResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectOrganizeResponseJSON) RawJSON() string {
	return r.raw
}

type VaultObjectOrganizeResponseMove struct {
	ID           string                              `json:"id"`
	Path         string                              `json:"path"`
	PreviousPath string                              `json:"previousPath"`
	JSON         vaultObjectOrganizeResponseMoveJSON `json:"-"`
}

// vaultObjectOrganizeResponseMoveJSON contains the JSON metadata for the struct
// [VaultObjectOrganizeResponseMove]
type vaultObjectOrganizeResponseMoveJSON struct {
	ID           apijson.Field
	Path         apijson.Field
	PreviousPath apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *VaultObjectOrganizeResponseMove) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultObjectOrganizeResponseMoveJSON) RawJSON() string {
	return r.raw
}

type VaultObjectUpdateParams struct {
	// New filename for the document (affects display name and downloads)
	Filename param.Field[string] `json:"filename"`
	// Additional metadata to merge with existing metadata
	Metadata param.Field[interface{}] `json:"metadata"`
	// Folder path, excluding the filename, for hierarchy preservation (e.g.,
	// '/Discovery/Depositions'). Set to null or empty string to remove.
	Path param.Field[string] `json:"path"`
}

func (r VaultObjectUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type VaultObjectListParams struct {
	// Opaque continuation cursor from `pagination.next_cursor` of the previous page.
	// Must be replayed with the same API key scope and the same `query`, `file_origin`
	// and `includeUnconfirmed` values that produced it.
	Cursor param.Field[string] `query:"cursor"`
	// JSON-encoded provenance object used as a partial match. For example,
	// {"provider":"clio"} returns objects whose file_origin contains that value.
	FileOrigin param.Field[string] `query:"file_origin"`
	// When `true`, adds `totals` covering every object matching the filters, not just
	// this page. Request it once per filter change rather than on every page.
	IncludeTotals param.Field[bool] `query:"include_totals"`
	// Include placeholders for uploads that were never completed (awaiting_upload) or
	// were cancelled (aborted). Excluded by default.
	IncludeUnconfirmed param.Field[bool] `query:"includeUnconfirmed"`
	// Objects per page (1-200). Omit to receive every object. Supplying a cursor
	// without a limit uses 50.
	Limit param.Field[int64] `query:"limit"`
	// Case-insensitive substring match on the filename.
	Query param.Field[string] `query:"query"`
}

// URLQuery serializes [VaultObjectListParams]'s query parameters as `url.Values`.
func (r VaultObjectListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type VaultObjectDeleteParams struct {
	// Force delete a stuck document that is still in 'processing' state. Use this if a
	// document got stuck during ingestion (e.g., OCR timeout).
	Force param.Field[VaultObjectDeleteParamsForce] `query:"force"`
}

// URLQuery serializes [VaultObjectDeleteParams]'s query parameters as
// `url.Values`.
func (r VaultObjectDeleteParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Force delete a stuck document that is still in 'processing' state. Use this if a
// document got stuck during ingestion (e.g., OCR timeout).
type VaultObjectDeleteParamsForce string

const (
	VaultObjectDeleteParamsForceTrue VaultObjectDeleteParamsForce = "true"
)

func (r VaultObjectDeleteParamsForce) IsKnown() bool {
	switch r {
	case VaultObjectDeleteParamsForceTrue:
		return true
	}
	return false
}

type VaultObjectAppendParams struct {
	// Vault object IDs whose pages will be appended onto the target object, in order.
	// Must not include the target object itself. Sync mode accepts at most 20; async
	// mode accepts at most 1000.
	AppendObjectIDs param.Field[[]string] `json:"appendObjectIds" api:"required"`
	// Adds back links on appended pages
	BackLinks param.Field[bool] `json:"backLinks"`
	// Label text for the back link. Used only when backLinks is true and rendered
	// centered at the bottom of each appended page.
	BackLinksText param.Field[string] `json:"backLinksText"`
	// Optional Bates stamping for appended source PDFs. Numbering is deterministic
	// across appendObjectIds order and does not stamp the target report pages.
	Bates param.Field[VaultObjectAppendParamsBates] `json:"bates"`
	// Caller-provided correlation value returned in async responses and webhooks.
	ClientReference param.Field[string] `json:"clientReference"`
	// Use async to return immediately and receive completion through
	// vault.object.append webhooks.
	Mode param.Field[VaultObjectAppendParamsMode] `json:"mode"`
	// When true, rewrites links in the target object to internal PDF jumps when the
	// URL contains exactly one appended object ID as a standalone query parameter
	// value or decoded path segment.
	RewriteLinks   param.Field[bool]   `json:"rewriteLinks"`
	IdempotencyKey param.Field[string] `header:"Idempotency-Key"`
}

func (r VaultObjectAppendParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Optional Bates stamping for appended source PDFs. Numbering is deterministic
// across appendObjectIds order and does not stamp the target report pages.
type VaultObjectAppendParamsBates struct {
	Enabled param.Field[bool]   `json:"enabled"`
	PadTo   param.Field[int64]  `json:"padTo"`
	Prefix  param.Field[string] `json:"prefix"`
	Start   param.Field[int64]  `json:"start"`
	Suffix  param.Field[string] `json:"suffix"`
}

func (r VaultObjectAppendParamsBates) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Use async to return immediately and receive completion through
// vault.object.append webhooks.
type VaultObjectAppendParamsMode string

const (
	VaultObjectAppendParamsModeSync  VaultObjectAppendParamsMode = "sync"
	VaultObjectAppendParamsModeAsync VaultObjectAppendParamsMode = "async"
)

func (r VaultObjectAppendParamsMode) IsKnown() bool {
	switch r {
	case VaultObjectAppendParamsModeSync, VaultObjectAppendParamsModeAsync:
		return true
	}
	return false
}

type VaultObjectNewPresignedURLParams struct {
	// Content-Disposition the S3 response carries for GET (e.g.
	// `attachment; filename="report.pdf"`), so browsers save the file instead of
	// opening it. GET only.
	ContentDisposition param.Field[string] `json:"contentDisposition"`
	// Content type for PUT operations (optional, defaults to object's content type)
	ContentType param.Field[string] `json:"contentType"`
	// URL expiration time in seconds (1 minute to 7 days)
	ExpiresIn param.Field[int64] `json:"expiresIn"`
	// The S3 operation to generate URL for
	Operation param.Field[VaultObjectNewPresignedURLParamsOperation] `json:"operation"`
	// File size in bytes (optional, max 5GB for single PUT uploads). When provided for
	// PUT operations, enforces exact file size at S3 level.
	SizeBytes param.Field[int64] `json:"sizeBytes"`
	// Which file to sign for GET and HEAD. 'view' returns the PDF's fast-opening
	// viewing copy when it has one, and the original otherwise. Use it only to display
	// a PDF; downloads and exports should use the original.
	Variant param.Field[VaultObjectNewPresignedURLParamsVariant] `json:"variant"`
}

func (r VaultObjectNewPresignedURLParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The S3 operation to generate URL for
type VaultObjectNewPresignedURLParamsOperation string

const (
	VaultObjectNewPresignedURLParamsOperationGet    VaultObjectNewPresignedURLParamsOperation = "GET"
	VaultObjectNewPresignedURLParamsOperationPut    VaultObjectNewPresignedURLParamsOperation = "PUT"
	VaultObjectNewPresignedURLParamsOperationDelete VaultObjectNewPresignedURLParamsOperation = "DELETE"
	VaultObjectNewPresignedURLParamsOperationHead   VaultObjectNewPresignedURLParamsOperation = "HEAD"
)

func (r VaultObjectNewPresignedURLParamsOperation) IsKnown() bool {
	switch r {
	case VaultObjectNewPresignedURLParamsOperationGet, VaultObjectNewPresignedURLParamsOperationPut, VaultObjectNewPresignedURLParamsOperationDelete, VaultObjectNewPresignedURLParamsOperationHead:
		return true
	}
	return false
}

// Which file to sign for GET and HEAD. 'view' returns the PDF's fast-opening
// viewing copy when it has one, and the original otherwise. Use it only to display
// a PDF; downloads and exports should use the original.
type VaultObjectNewPresignedURLParamsVariant string

const (
	VaultObjectNewPresignedURLParamsVariantOriginal VaultObjectNewPresignedURLParamsVariant = "original"
	VaultObjectNewPresignedURLParamsVariantView     VaultObjectNewPresignedURLParamsVariant = "view"
)

func (r VaultObjectNewPresignedURLParamsVariant) IsKnown() bool {
	switch r {
	case VaultObjectNewPresignedURLParamsVariantOriginal, VaultObjectNewPresignedURLParamsVariantView:
		return true
	}
	return false
}

type VaultObjectDownloadParams struct {
	// original (default) returns the file as uploaded. pdf returns a spreadsheet's PDF
	// version, or a PDF as usual.
	Format param.Field[VaultObjectDownloadParamsFormat] `query:"format"`
}

// URLQuery serializes [VaultObjectDownloadParams]'s query parameters as
// `url.Values`.
func (r VaultObjectDownloadParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// original (default) returns the file as uploaded. pdf returns a spreadsheet's PDF
// version, or a PDF as usual.
type VaultObjectDownloadParamsFormat string

const (
	VaultObjectDownloadParamsFormatOriginal VaultObjectDownloadParamsFormat = "original"
	VaultObjectDownloadParamsFormatPdf      VaultObjectDownloadParamsFormat = "pdf"
)

func (r VaultObjectDownloadParamsFormat) IsKnown() bool {
	switch r {
	case VaultObjectDownloadParamsFormatOriginal, VaultObjectDownloadParamsFormatPdf:
		return true
	}
	return false
}

type VaultObjectGetChunksParams struct {
	// The last chunk index to return (inclusive). If omitted, only the `start` chunk
	// is returned. Ranges are limited to 10 chunks.
	End param.Field[int64] `query:"end"`
	// The first chunk index to return (0-based). Defaults to 0.
	Start param.Field[int64] `query:"start"`
}

// URLQuery serializes [VaultObjectGetChunksParams]'s query parameters as
// `url.Values`.
func (r VaultObjectGetChunksParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type VaultObjectGetOcrWordsParams struct {
	// Filter to a specific page number (1-indexed). If omitted, returns all pages.
	Page param.Field[int64] `query:"page"`
	// Filter to words ending at this index (inclusive). Useful for retrieving words
	// for a specific chunk.
	WordEnd param.Field[int64] `query:"wordEnd"`
	// Filter to words starting at this index (inclusive). Useful for retrieving words
	// for a specific chunk.
	WordStart param.Field[int64] `query:"wordStart"`
}

// URLQuery serializes [VaultObjectGetOcrWordsParams]'s query parameters as
// `url.Values`.
func (r VaultObjectGetOcrWordsParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type VaultObjectGetPagesParams struct {
	// Last page to return (inclusive, 1-indexed). If omitted, returns through the last
	// page with text.
	End param.Field[int64] `query:"end"`
	// First page to return (inclusive, 1-indexed). If omitted, starts at the first
	// page with text.
	Start param.Field[int64] `query:"start"`
}

// URLQuery serializes [VaultObjectGetPagesParams]'s query parameters as
// `url.Values`.
func (r VaultObjectGetPagesParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type VaultObjectMergeParams struct {
	// Output PDF filename
	Filename param.Field[string] `json:"filename" api:"required"`
	// Source object IDs in output order
	SourceObjectIDs param.Field[[]string]                              `json:"sourceObjectIds" api:"required"`
	SourceRendition param.Field[VaultObjectMergeParamsSourceRendition] `json:"sourceRendition" api:"required"`
	IdempotencyKey  param.Field[string]                                `header:"Idempotency-Key" api:"required"`
	Bates           param.Field[VaultObjectMergeParamsBates]           `json:"bates"`
	ClientReference param.Field[string]                                `json:"clientReference"`
}

func (r VaultObjectMergeParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type VaultObjectMergeParamsSourceRendition string

const (
	VaultObjectMergeParamsSourceRenditionOriginal      VaultObjectMergeParamsSourceRendition = "original"
	VaultObjectMergeParamsSourceRenditionSearchablePdf VaultObjectMergeParamsSourceRendition = "searchable_pdf"
)

func (r VaultObjectMergeParamsSourceRendition) IsKnown() bool {
	switch r {
	case VaultObjectMergeParamsSourceRenditionOriginal, VaultObjectMergeParamsSourceRenditionSearchablePdf:
		return true
	}
	return false
}

type VaultObjectMergeParamsBates struct {
	PadTo  param.Field[int64]  `json:"padTo"`
	Prefix param.Field[string] `json:"prefix"`
	Start  param.Field[int64]  `json:"start"`
	Suffix param.Field[string] `json:"suffix"`
}

func (r VaultObjectMergeParamsBates) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type VaultObjectMoveParams struct {
	DestinationVaultID param.Field[string]                    `json:"destinationVaultId" api:"required"`
	Mode               param.Field[VaultObjectMoveParamsMode] `json:"mode" api:"required"`
	ObjectIDs          param.Field[[]string]                  `json:"objectIds" api:"required"`
	IdempotencyKey     param.Field[string]                    `header:"Idempotency-Key" api:"required"`
	Path               param.Field[string]                    `json:"path"`
}

func (r VaultObjectMoveParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type VaultObjectMoveParamsMode string

const (
	VaultObjectMoveParamsModeMove VaultObjectMoveParamsMode = "move"
	VaultObjectMoveParamsModeCopy VaultObjectMoveParamsMode = "copy"
)

func (r VaultObjectMoveParamsMode) IsKnown() bool {
	switch r {
	case VaultObjectMoveParamsModeMove, VaultObjectMoveParamsModeCopy:
		return true
	}
	return false
}

type VaultObjectOrganizeParams struct {
	Body VaultObjectOrganizeParamsBodyUnion `json:"body" api:"required"`
}

func (r VaultObjectOrganizeParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r.Body)
}

type VaultObjectOrganizeParamsBody struct {
	ExpectedPaths param.Field[interface{}] `json:"expectedPaths"`
	Moves         param.Field[interface{}] `json:"moves"`
	ObjectIDs     param.Field[interface{}] `json:"objectIds"`
	Path          param.Field[string]      `json:"path"`
}

func (r VaultObjectOrganizeParamsBody) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r VaultObjectOrganizeParamsBody) implementsVaultObjectOrganizeParamsBodyUnion() {}

// Satisfied by [VaultObjectOrganizeParamsBodyObject],
// [VaultObjectOrganizeParamsBodyMoves], [VaultObjectOrganizeParamsBody].
type VaultObjectOrganizeParamsBodyUnion interface {
	implementsVaultObjectOrganizeParamsBodyUnion()
}

type VaultObjectOrganizeParamsBodyObject struct {
	ObjectIDs param.Field[[]string] `json:"objectIds" api:"required"`
	Path      param.Field[string]   `json:"path" api:"required"`
	// Optional current folder preconditions for the supplied object IDs only.
	// Automatically included transcription results do not require entries; supplied
	// result entries are checked.
	ExpectedPaths param.Field[map[string]string] `json:"expectedPaths"`
}

func (r VaultObjectOrganizeParamsBodyObject) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r VaultObjectOrganizeParamsBodyObject) implementsVaultObjectOrganizeParamsBodyUnion() {}

type VaultObjectOrganizeParamsBodyMoves struct {
	// Restore confirmed move receipts with optimistic concurrency checks. Include
	// every receipt for each media/transcription family. Cannot combine with objectIds
	// or path.
	Moves param.Field[[]VaultObjectOrganizeParamsBodyMovesMove] `json:"moves" api:"required"`
}

func (r VaultObjectOrganizeParamsBodyMoves) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r VaultObjectOrganizeParamsBodyMoves) implementsVaultObjectOrganizeParamsBodyUnion() {}

type VaultObjectOrganizeParamsBodyMovesMove struct {
	ID           param.Field[string] `json:"id" api:"required"`
	ExpectedPath param.Field[string] `json:"expectedPath" api:"required"`
	Path         param.Field[string] `json:"path" api:"required"`
}

func (r VaultObjectOrganizeParamsBodyMovesMove) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type VaultObjectToPdfParams struct {
	// Make the PDF version again even when one is ready
	Force param.Field[bool] `query:"force"`
}

// URLQuery serializes [VaultObjectToPdfParams]'s query parameters as `url.Values`.
func (r VaultObjectToPdfParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
