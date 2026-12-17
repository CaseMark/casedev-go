// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package githubcomcasemarkcasedevgo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/CaseMark/casedev-go/internal/apijson"
	"github.com/CaseMark/casedev-go/internal/param"
	"github.com/CaseMark/casedev-go/internal/requestconfig"
	"github.com/CaseMark/casedev-go/option"
)

// Vault object management, content access, and document operations
//
// VaultZipService contains methods and other services that help with interacting
// with the casedev API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewVaultZipService] method instead.
type VaultZipService struct {
	Options []option.RequestOption
}

// NewVaultZipService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewVaultZipService(opts ...option.RequestOption) (r *VaultZipService) {
	r = &VaultZipService{}
	r.Options = opts
	return
}

// Starts an asynchronous zip of vault objects at the paths you choose, for
// downloading many files at once. Files are stored without compression; zips over
// 4 GB use ZIP64. Completion is reported through vault.zip webhooks. When
// completed, GET /vault/{id}/zips/{zipId} returns a download URL until the zip
// expires, 7 days after it was made. A zip is never a vault object and is not
// indexed.
func (r *VaultZipService) New(ctx context.Context, id string, params VaultZipNewParams, opts ...option.RequestOption) (res *VaultZipNewResponse, err error) {
	if params.IdempotencyKey.Present {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey)))
	}
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("vault/%s/zips", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Returns the status of a zip. A completed zip includes its size, SHA-256 and a
// download URL that saves the file under its name. The URL is valid for 15
// minutes; call again for a fresh one. After expiresAt the zip is deleted and its
// status is expired.
func (r *VaultZipService) Get(ctx context.Context, id string, zipID string, opts ...option.RequestOption) (res *VaultZipGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if zipID == "" {
		err = errors.New("missing required zipId parameter")
		return nil, err
	}
	path := fmt.Sprintf("vault/%s/zips/%s", id, zipID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

type VaultZipNewResponse struct {
	ID              string                    `json:"id"`
	ClientReference string                    `json:"clientReference"`
	EntryCount      int64                     `json:"entryCount"`
	Status          VaultZipNewResponseStatus `json:"status"`
	JSON            vaultZipNewResponseJSON   `json:"-"`
}

// vaultZipNewResponseJSON contains the JSON metadata for the struct
// [VaultZipNewResponse]
type vaultZipNewResponseJSON struct {
	ID              apijson.Field
	ClientReference apijson.Field
	EntryCount      apijson.Field
	Status          apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *VaultZipNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultZipNewResponseJSON) RawJSON() string {
	return r.raw
}

type VaultZipNewResponseStatus string

const (
	VaultZipNewResponseStatusQueued     VaultZipNewResponseStatus = "queued"
	VaultZipNewResponseStatusProcessing VaultZipNewResponseStatus = "processing"
	VaultZipNewResponseStatusCompleted  VaultZipNewResponseStatus = "completed"
	VaultZipNewResponseStatusFailed     VaultZipNewResponseStatus = "failed"
	VaultZipNewResponseStatusExpired    VaultZipNewResponseStatus = "expired"
)

func (r VaultZipNewResponseStatus) IsKnown() bool {
	switch r {
	case VaultZipNewResponseStatusQueued, VaultZipNewResponseStatusProcessing, VaultZipNewResponseStatusCompleted, VaultZipNewResponseStatusFailed, VaultZipNewResponseStatusExpired:
		return true
	}
	return false
}

type VaultZipGetResponse struct {
	ID              string                    `json:"id"`
	ClientReference string                    `json:"clientReference"`
	DownloadURL     string                    `json:"downloadUrl" format:"uri"`
	EntryCount      int64                     `json:"entryCount"`
	Error           VaultZipGetResponseError  `json:"error"`
	ExpiresAt       time.Time                 `json:"expiresAt" format:"date-time"`
	Filename        string                    `json:"filename"`
	Sha256          string                    `json:"sha256"`
	SizeBytes       int64                     `json:"sizeBytes"`
	SourceBytes     int64                     `json:"sourceBytes"`
	Status          VaultZipGetResponseStatus `json:"status"`
	VaultID         string                    `json:"vaultId"`
	JSON            vaultZipGetResponseJSON   `json:"-"`
}

// vaultZipGetResponseJSON contains the JSON metadata for the struct
// [VaultZipGetResponse]
type vaultZipGetResponseJSON struct {
	ID              apijson.Field
	ClientReference apijson.Field
	DownloadURL     apijson.Field
	EntryCount      apijson.Field
	Error           apijson.Field
	ExpiresAt       apijson.Field
	Filename        apijson.Field
	Sha256          apijson.Field
	SizeBytes       apijson.Field
	SourceBytes     apijson.Field
	Status          apijson.Field
	VaultID         apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *VaultZipGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultZipGetResponseJSON) RawJSON() string {
	return r.raw
}

type VaultZipGetResponseError struct {
	Code       string                       `json:"code"`
	EntryIndex int64                        `json:"entryIndex"`
	Message    string                       `json:"message"`
	Retryable  bool                         `json:"retryable"`
	JSON       vaultZipGetResponseErrorJSON `json:"-"`
}

// vaultZipGetResponseErrorJSON contains the JSON metadata for the struct
// [VaultZipGetResponseError]
type vaultZipGetResponseErrorJSON struct {
	Code        apijson.Field
	EntryIndex  apijson.Field
	Message     apijson.Field
	Retryable   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *VaultZipGetResponseError) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r vaultZipGetResponseErrorJSON) RawJSON() string {
	return r.raw
}

type VaultZipGetResponseStatus string

const (
	VaultZipGetResponseStatusQueued     VaultZipGetResponseStatus = "queued"
	VaultZipGetResponseStatusProcessing VaultZipGetResponseStatus = "processing"
	VaultZipGetResponseStatusCompleted  VaultZipGetResponseStatus = "completed"
	VaultZipGetResponseStatusFailed     VaultZipGetResponseStatus = "failed"
	VaultZipGetResponseStatusExpired    VaultZipGetResponseStatus = "expired"
)

func (r VaultZipGetResponseStatus) IsKnown() bool {
	switch r {
	case VaultZipGetResponseStatusQueued, VaultZipGetResponseStatusProcessing, VaultZipGetResponseStatusCompleted, VaultZipGetResponseStatusFailed, VaultZipGetResponseStatusExpired:
		return true
	}
	return false
}

type VaultZipNewParams struct {
	// Objects to include, in zip order. At most 100 GiB in total.
	Entries param.Field[[]VaultZipNewParamsEntry] `json:"entries" api:"required"`
	// Download name for the zip. ".zip" is added if missing.
	Filename       param.Field[string] `json:"filename" api:"required"`
	IdempotencyKey param.Field[string] `header:"Idempotency-Key" api:"required"`
	// Your own reference, echoed in responses and webhooks.
	ClientReference param.Field[string] `json:"clientReference"`
}

func (r VaultZipNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type VaultZipNewParamsEntry struct {
	ObjectID param.Field[string] `json:"objectId" api:"required"`
	// Path inside the zip, such as "Exhibits/Exhibit 1.pdf". Relative, unique ignoring
	// case, without "." or ".." segments.
	Path param.Field[string] `json:"path" api:"required"`
	// Vault holding the object, when it is another vault of your organization.
	// Defaults to this vault. The zip is stored, signed and reported under this vault.
	VaultID param.Field[string] `json:"vaultId"`
}

func (r VaultZipNewParamsEntry) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}
