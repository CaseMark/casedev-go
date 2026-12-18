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
	"github.com/CaseMark/casedev-go/internal/requestconfig"
	"github.com/CaseMark/casedev-go/option"
)

// Language detection and translation for multilingual legal workflows
//
// TranslateV1JobService contains methods and other services that help with
// interacting with the casedev API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewTranslateV1JobService] method instead.
type TranslateV1JobService struct {
	Options []option.RequestOption
}

// NewTranslateV1JobService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewTranslateV1JobService(opts ...option.RequestOption) (r *TranslateV1JobService) {
	r = &TranslateV1JobService{}
	r.Options = opts
	return
}

// Status and result of a translation job created by POST /translate/v1/translate
// or POST /translate/v1/document. Text jobs carry the translation in `result`;
// document jobs link the translated file in `document.downloadUrl`.
func (r *TranslateV1JobService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *TranslateV1JobGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("translate/v1/jobs/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Redirects (302) to a short-lived URL for a completed document job's translated
// file, in the source format.
func (r *TranslateV1JobService) Download(ctx context.Context, id string, opts ...option.RequestOption) (res *http.Response, err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "application/octet-stream")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("translate/v1/jobs/%s/download", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

type TranslateV1JobGetResponse struct {
	// Translation job ID
	ID             string                            `json:"id" api:"required"`
	CreatedAt      time.Time                         `json:"createdAt" api:"required" format:"date-time"`
	Currency       TranslateV1JobGetResponseCurrency `json:"currency" api:"required"`
	Engine         TranslateV1JobGetResponseEngine   `json:"engine" api:"required"`
	Kind           TranslateV1JobGetResponseKind     `json:"kind" api:"required"`
	Status         TranslateV1JobGetResponseStatus   `json:"status" api:"required"`
	TargetLanguage string                            `json:"targetLanguage" api:"required"`
	CompletedAt    time.Time                         `json:"completedAt" api:"nullable" format:"date-time"`
	// Translation charge once completed. OCR is billed separately.
	Cost                   float64 `json:"cost" api:"nullable"`
	DetectedSourceLanguage string  `json:"detectedSourceLanguage" api:"nullable"`
	// Document jobs only
	Document TranslateV1JobGetResponseDocument `json:"document"`
	Error    string                            `json:"error" api:"nullable"`
	// Text jobs only. Contains translations in input order once completed, otherwise
	// null.
	Result         TranslateV1JobGetResponseResult `json:"result" api:"nullable"`
	SourceLanguage string                          `json:"sourceLanguage" api:"nullable"`
	StartedAt      time.Time                       `json:"startedAt" api:"nullable" format:"date-time"`
	Usage          TranslateV1JobGetResponseUsage  `json:"usage" api:"nullable"`
	JSON           translateV1JobGetResponseJSON   `json:"-"`
}

// translateV1JobGetResponseJSON contains the JSON metadata for the struct
// [TranslateV1JobGetResponse]
type translateV1JobGetResponseJSON struct {
	ID                     apijson.Field
	CreatedAt              apijson.Field
	Currency               apijson.Field
	Engine                 apijson.Field
	Kind                   apijson.Field
	Status                 apijson.Field
	TargetLanguage         apijson.Field
	CompletedAt            apijson.Field
	Cost                   apijson.Field
	DetectedSourceLanguage apijson.Field
	Document               apijson.Field
	Error                  apijson.Field
	Result                 apijson.Field
	SourceLanguage         apijson.Field
	StartedAt              apijson.Field
	Usage                  apijson.Field
	raw                    string
	ExtraFields            map[string]apijson.Field
}

func (r *TranslateV1JobGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r translateV1JobGetResponseJSON) RawJSON() string {
	return r.raw
}

type TranslateV1JobGetResponseCurrency string

const (
	TranslateV1JobGetResponseCurrencyUsd TranslateV1JobGetResponseCurrency = "USD"
)

func (r TranslateV1JobGetResponseCurrency) IsKnown() bool {
	switch r {
	case TranslateV1JobGetResponseCurrencyUsd:
		return true
	}
	return false
}

type TranslateV1JobGetResponseEngine string

const (
	TranslateV1JobGetResponseEngineInterpres TranslateV1JobGetResponseEngine = "interpres"
)

func (r TranslateV1JobGetResponseEngine) IsKnown() bool {
	switch r {
	case TranslateV1JobGetResponseEngineInterpres:
		return true
	}
	return false
}

type TranslateV1JobGetResponseKind string

const (
	TranslateV1JobGetResponseKindText     TranslateV1JobGetResponseKind = "text"
	TranslateV1JobGetResponseKindDocument TranslateV1JobGetResponseKind = "document"
)

func (r TranslateV1JobGetResponseKind) IsKnown() bool {
	switch r {
	case TranslateV1JobGetResponseKindText, TranslateV1JobGetResponseKindDocument:
		return true
	}
	return false
}

type TranslateV1JobGetResponseStatus string

const (
	TranslateV1JobGetResponseStatusQueued     TranslateV1JobGetResponseStatus = "queued"
	TranslateV1JobGetResponseStatusProcessing TranslateV1JobGetResponseStatus = "processing"
	TranslateV1JobGetResponseStatusCompleted  TranslateV1JobGetResponseStatus = "completed"
	TranslateV1JobGetResponseStatusFailed     TranslateV1JobGetResponseStatus = "failed"
)

func (r TranslateV1JobGetResponseStatus) IsKnown() bool {
	switch r {
	case TranslateV1JobGetResponseStatusQueued, TranslateV1JobGetResponseStatusProcessing, TranslateV1JobGetResponseStatusCompleted, TranslateV1JobGetResponseStatusFailed:
		return true
	}
	return false
}

// Document jobs only
type TranslateV1JobGetResponseDocument struct {
	// GET this URL for the translated file once the job completes
	DownloadURL     string                                `json:"downloadUrl" api:"nullable"`
	Filename        string                                `json:"filename" api:"nullable"`
	MimeType        string                                `json:"mimeType" api:"nullable"`
	OutputFilename  string                                `json:"outputFilename" api:"nullable"`
	OutputMimeType  string                                `json:"outputMimeType" api:"nullable"`
	OutputSizeBytes int64                                 `json:"outputSizeBytes" api:"nullable"`
	JSON            translateV1JobGetResponseDocumentJSON `json:"-"`
}

// translateV1JobGetResponseDocumentJSON contains the JSON metadata for the struct
// [TranslateV1JobGetResponseDocument]
type translateV1JobGetResponseDocumentJSON struct {
	DownloadURL     apijson.Field
	Filename        apijson.Field
	MimeType        apijson.Field
	OutputFilename  apijson.Field
	OutputMimeType  apijson.Field
	OutputSizeBytes apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *TranslateV1JobGetResponseDocument) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r translateV1JobGetResponseDocumentJSON) RawJSON() string {
	return r.raw
}

// Text jobs only. Contains translations in input order once completed, otherwise
// null.
type TranslateV1JobGetResponseResult struct {
	Translations []TranslateV1JobGetResponseResultTranslation `json:"translations"`
	JSON         translateV1JobGetResponseResultJSON          `json:"-"`
}

// translateV1JobGetResponseResultJSON contains the JSON metadata for the struct
// [TranslateV1JobGetResponseResult]
type translateV1JobGetResponseResultJSON struct {
	Translations apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *TranslateV1JobGetResponseResult) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r translateV1JobGetResponseResultJSON) RawJSON() string {
	return r.raw
}

type TranslateV1JobGetResponseResultTranslation struct {
	DetectedSourceLanguage string                                         `json:"detectedSourceLanguage"`
	Model                  string                                         `json:"model"`
	TranslatedText         string                                         `json:"translatedText"`
	JSON                   translateV1JobGetResponseResultTranslationJSON `json:"-"`
}

// translateV1JobGetResponseResultTranslationJSON contains the JSON metadata for
// the struct [TranslateV1JobGetResponseResultTranslation]
type translateV1JobGetResponseResultTranslationJSON struct {
	DetectedSourceLanguage apijson.Field
	Model                  apijson.Field
	TranslatedText         apijson.Field
	raw                    string
	ExtraFields            map[string]apijson.Field
}

func (r *TranslateV1JobGetResponseResultTranslation) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r translateV1JobGetResponseResultTranslationJSON) RawJSON() string {
	return r.raw
}

type TranslateV1JobGetResponseUsage struct {
	CompletionTokens int64                              `json:"completionTokens"`
	GoogleCharacters int64                              `json:"googleCharacters"`
	PromptTokens     int64                              `json:"promptTokens"`
	TotalTokens      int64                              `json:"totalTokens"`
	JSON             translateV1JobGetResponseUsageJSON `json:"-"`
}

// translateV1JobGetResponseUsageJSON contains the JSON metadata for the struct
// [TranslateV1JobGetResponseUsage]
type translateV1JobGetResponseUsageJSON struct {
	CompletionTokens apijson.Field
	GoogleCharacters apijson.Field
	PromptTokens     apijson.Field
	TotalTokens      apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *TranslateV1JobGetResponseUsage) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r translateV1JobGetResponseUsageJSON) RawJSON() string {
	return r.raw
}
