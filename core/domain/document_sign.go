package domain

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	StorageProviderMinIO = "minio"
	StorageProviderS3    = "s3"

	ESignProviderDigio      = "digio"
	ESignProviderLeegality  = "leegality"
	ESignProviderDSC        = "dsc"
	ESignProviderAadhaar    = "aadhaar_esign"
	ESignProviderCustom     = "custom"
	ESignEnvironmentSandbox = "sandbox"
	ESignEnvironmentProd    = "production"
	SignatureModeElectronic = "electronic"
	SignatureModeAadhaar    = "aadhaar"
	SignatureModeDSC        = "dsc"
	SignatureModeOTP        = "otp"
	SignatureModeCustom     = "custom"
	ProviderStepTypeESign   = "esign"
	ProviderStepTypeDSC     = "dsc"
	ProviderStepTypeAadhaar = "aadhaar"
	ProviderStepTypeReview  = "provider_review"
	ProviderStatusCreated   = "created"
	ProviderStatusSent      = "sent"
	ProviderStatusDelivered = "delivered"
	ProviderStatusViewed    = "viewed"
	ProviderStatusCompleted = "completed"
	ProviderStatusFailed    = "failed"
	ProviderStatusCancelled = "cancelled"
	ProviderStatusExpired   = "expired"

	RequestStatusDraft     = "draft"
	RequestStatusPending   = "pending"
	RequestStatusCompleted = "completed"
	RequestStatusRejected  = "rejected"
	RequestStatusRecalled  = "recalled"
	RequestStatusCancelled = "cancelled"

	StepStatusWaiting  = "waiting"
	StepStatusPending  = "pending"
	StepStatusApproved = "approved"
	StepStatusReviewed = "reviewed"
	StepStatusSigned   = "signed"
	StepStatusRejected = "rejected"
	StepStatusSkipped  = "skipped"

	StepTypeApproval  = "approval"
	StepTypeReview    = "review"
	StepTypeSignature = "signature"
	StepTypeCC        = "cc"

	RoutingSequential = "sequential"
	RoutingParallel   = "parallel"

	ActorKindRole          = "role"
	ActorKindUser          = "user"
	ActorKindRequester     = "requester"
	ActorKindManager       = "manager"
	ActorKindExternalEmail = "external_email"

	ActionApprove = "approve"
	ActionReview  = "review"
	ActionSign    = "sign"
	ActionReject  = "reject"
	ActionRecall  = "recall"
	ActionComment = "comment"

	ArtifactSource     = "source"
	ArtifactSigned     = "signed"
	ArtifactAudit      = "audit"
	ArtifactAttachment = "attachment"
)

var (
	ErrInvalidTenantID          = errors.New("tenant_id is required")
	ErrInvalidStorageSettings   = errors.New("storage provider settings are invalid")
	ErrStorageProviderMissing   = errors.New("tenant document storage provider is not configured")
	ErrStorageProviderDisabled  = errors.New("tenant document storage provider is disabled")
	ErrInvalidESignProvider     = errors.New("e-sign provider settings are invalid")
	ErrESignProviderMissing     = errors.New("tenant e-sign provider is not configured")
	ErrESignProviderDisabled    = errors.New("tenant e-sign provider is disabled")
	ErrInvalidProviderStep      = errors.New("provider workflow step link is invalid")
	ErrInvalidProviderRequest   = errors.New("provider signing request is invalid")
	ErrInvalidProviderWebhook   = errors.New("provider webhook payload is invalid")
	ErrProviderSignatureInvalid = errors.New("provider webhook signature is invalid")
	ErrStorageFileTooLarge      = errors.New("document file exceeds tenant storage limit")
	ErrStorageContentTypeDenied = errors.New("document content type is not allowed")
	ErrInvalidTemplate          = errors.New("document template is invalid")
	ErrInvalidWorkflow          = errors.New("workflow definition is invalid")
	ErrInvalidWorkflowStep      = errors.New("workflow step is invalid")
	ErrInvalidRequest           = errors.New("document sign request is invalid")
	ErrInvalidRequestStep       = errors.New("document sign request step is invalid")
	ErrInvalidAction            = errors.New("document sign action is invalid")
	ErrWorkflowHasNoSteps       = errors.New("workflow must contain at least one step")
	ErrRequestTerminal          = errors.New("document sign request is already terminal")
	ErrStepNotActionable        = errors.New("document sign step is not actionable")
	ErrInvalidMetadata          = errors.New("metadata must be a JSON object")
)

type StorageProviderSettings struct {
	ID                  uuid.UUID  `json:"id"`
	TenantID            uuid.UUID  `json:"tenant_id"`
	Provider            string     `json:"provider"`
	IsEnabled           bool       `json:"is_enabled"`
	Bucket              string     `json:"bucket"`
	Region              *string    `json:"region,omitempty"`
	Endpoint            *string    `json:"endpoint,omitempty"`
	AccessKeyID         *string    `json:"access_key_id,omitempty"`
	SecretAccessKey     *string    `json:"secret_access_key,omitempty"`
	UseSSL              bool       `json:"use_ssl"`
	ForcePathStyle      bool       `json:"force_path_style"`
	ObjectPrefix        *string    `json:"object_prefix,omitempty"`
	PublicBaseURL       *string    `json:"public_base_url,omitempty"`
	MaxFileSizeBytes    int64      `json:"max_file_size_bytes"`
	AllowedContentTypes string     `json:"allowed_content_types"`
	LastTestStatus      *string    `json:"last_test_status,omitempty"`
	LastTestMessage     *string    `json:"last_test_message,omitempty"`
	LastTestedAt        *time.Time `json:"last_tested_at,omitempty"`
	Inactive            bool       `json:"inactive"`
	CreatedAt           time.Time  `json:"created_at"`
	CreatedBy           *uuid.UUID `json:"created_by,omitempty"`
	UpdatedAt           time.Time  `json:"updated_at"`
	UpdatedBy           *uuid.UUID `json:"updated_by,omitempty"`
}

type Template struct {
	ID                uuid.UUID       `json:"id"`
	TenantID          uuid.UUID       `json:"tenant_id"`
	Code              string          `json:"code"`
	Name              string          `json:"name"`
	Description       *string         `json:"description,omitempty"`
	DocumentType      string          `json:"document_type"`
	Subject           *string         `json:"subject,omitempty"`
	BodyHTML          *string         `json:"body_html,omitempty"`
	DefaultWorkflowID *uuid.UUID      `json:"default_workflow_id,omitempty"`
	Metadata          json.RawMessage `json:"metadata,omitempty"`
	IsActive          bool            `json:"is_active"`
	Inactive          bool            `json:"inactive"`
	CreatedAt         time.Time       `json:"created_at"`
	CreatedBy         *uuid.UUID      `json:"created_by,omitempty"`
	UpdatedAt         time.Time       `json:"updated_at"`
	UpdatedBy         *uuid.UUID      `json:"updated_by,omitempty"`
}

type WorkflowDefinition struct {
	ID             uuid.UUID       `json:"id"`
	TenantID       uuid.UUID       `json:"tenant_id"`
	Code           string          `json:"code"`
	Name           string          `json:"name"`
	Description    *string         `json:"description,omitempty"`
	DocumentType   *string         `json:"document_type,omitempty"`
	InitiatorKind  string          `json:"initiator_kind"`
	InitiatorValue *string         `json:"initiator_value,omitempty"`
	IsDefault      bool            `json:"is_default"`
	IsActive       bool            `json:"is_active"`
	Metadata       json.RawMessage `json:"metadata,omitempty"`
	Inactive       bool            `json:"inactive"`
	CreatedAt      time.Time       `json:"created_at"`
	CreatedBy      *uuid.UUID      `json:"created_by,omitempty"`
	UpdatedAt      time.Time       `json:"updated_at"`
	UpdatedBy      *uuid.UUID      `json:"updated_by,omitempty"`
	Steps          []*WorkflowStep `json:"steps,omitempty"`
}

type WorkflowStep struct {
	ID                   uuid.UUID       `json:"id"`
	TenantID             uuid.UUID       `json:"tenant_id"`
	WorkflowID           uuid.UUID       `json:"workflow_id"`
	StepOrder            int32           `json:"step_order"`
	StepKey              string          `json:"step_key"`
	Name                 string          `json:"name"`
	StepType             string          `json:"step_type"`
	RoutingMode          string          `json:"routing_mode"`
	ActorKind            string          `json:"actor_kind"`
	ActorValue           *string         `json:"actor_value,omitempty"`
	Required             bool            `json:"required"`
	AllowDelegate        bool            `json:"allow_delegate"`
	ReminderAfterHours   int32           `json:"reminder_after_hours"`
	EscalationAfterHours int32           `json:"escalation_after_hours"`
	Metadata             json.RawMessage `json:"metadata,omitempty"`
	Inactive             bool            `json:"inactive"`
	CreatedAt            time.Time       `json:"created_at"`
	CreatedBy            *uuid.UUID      `json:"created_by,omitempty"`
	UpdatedAt            time.Time       `json:"updated_at"`
	UpdatedBy            *uuid.UUID      `json:"updated_by,omitempty"`
}

type Request struct {
	ID                 uuid.UUID          `json:"id"`
	TenantID           uuid.UUID          `json:"tenant_id"`
	TemplateID         *uuid.UUID         `json:"template_id,omitempty"`
	WorkflowID         uuid.UUID          `json:"workflow_id"`
	Title              string             `json:"title"`
	Status             string             `json:"status"`
	CurrentStepOrder   *int32             `json:"current_step_order,omitempty"`
	SourceModule       *string            `json:"source_module,omitempty"`
	SourceEntityType   *string            `json:"source_entity_type,omitempty"`
	SourceEntityID     *uuid.UUID         `json:"source_entity_id,omitempty"`
	RequesterUserID    *uuid.UUID         `json:"requester_user_id,omitempty"`
	RequesterEmail     *string            `json:"requester_email,omitempty"`
	DocumentPath       *string            `json:"document_path,omitempty"`
	SignedDocumentPath *string            `json:"signed_document_path,omitempty"`
	CompletedAt        *time.Time         `json:"completed_at,omitempty"`
	RecalledAt         *time.Time         `json:"recalled_at,omitempty"`
	RejectedAt         *time.Time         `json:"rejected_at,omitempty"`
	Metadata           json.RawMessage    `json:"metadata,omitempty"`
	Inactive           bool               `json:"inactive"`
	CreatedAt          time.Time          `json:"created_at"`
	CreatedBy          *uuid.UUID         `json:"created_by,omitempty"`
	UpdatedAt          time.Time          `json:"updated_at"`
	UpdatedBy          *uuid.UUID         `json:"updated_by,omitempty"`
	Steps              []*RequestStep     `json:"steps,omitempty"`
	Artifacts          []*Artifact        `json:"artifacts,omitempty"`
	Events             []*Event           `json:"events,omitempty"`
	ProviderRequests   []*ProviderRequest `json:"provider_requests,omitempty"`
}

type RequestStep struct {
	ID              uuid.UUID       `json:"id"`
	TenantID        uuid.UUID       `json:"tenant_id"`
	RequestID       uuid.UUID       `json:"request_id"`
	WorkflowStepID  *uuid.UUID      `json:"workflow_step_id,omitempty"`
	StepOrder       int32           `json:"step_order"`
	StepKey         string          `json:"step_key"`
	Name            string          `json:"name"`
	StepType        string          `json:"step_type"`
	RoutingMode     string          `json:"routing_mode"`
	ActorKind       string          `json:"actor_kind"`
	ActorValue      *string         `json:"actor_value,omitempty"`
	AssignedUserID  *uuid.UUID      `json:"assigned_user_id,omitempty"`
	AssignedEmail   *string         `json:"assigned_email,omitempty"`
	Status          string          `json:"status"`
	ActionToken     *string         `json:"action_token,omitempty"`
	ActedByUserID   *uuid.UUID      `json:"acted_by_user_id,omitempty"`
	ActedByEmail    *string         `json:"acted_by_email,omitempty"`
	ActedAt         *time.Time      `json:"acted_at,omitempty"`
	SignatureName   *string         `json:"signature_name,omitempty"`
	SignatureMethod *string         `json:"signature_method,omitempty"`
	SignatureHash   *string         `json:"signature_hash,omitempty"`
	Comments        *string         `json:"comments,omitempty"`
	Metadata        json.RawMessage `json:"metadata,omitempty"`
	Inactive        bool            `json:"inactive"`
	CreatedAt       time.Time       `json:"created_at"`
	CreatedBy       *uuid.UUID      `json:"created_by,omitempty"`
	UpdatedAt       time.Time       `json:"updated_at"`
	UpdatedBy       *uuid.UUID      `json:"updated_by,omitempty"`
}

type Artifact struct {
	ID             uuid.UUID       `json:"id"`
	TenantID       uuid.UUID       `json:"tenant_id"`
	RequestID      uuid.UUID       `json:"request_id"`
	ArtifactType   string          `json:"artifact_type"`
	FileName       string          `json:"file_name"`
	ContentType    string          `json:"content_type"`
	StoragePath    string          `json:"storage_path"`
	ChecksumSHA256 *string         `json:"checksum_sha256,omitempty"`
	SizeBytes      int64           `json:"size_bytes"`
	Metadata       json.RawMessage `json:"metadata,omitempty"`
	Inactive       bool            `json:"inactive"`
	CreatedAt      time.Time       `json:"created_at"`
	CreatedBy      *uuid.UUID      `json:"created_by,omitempty"`
	UpdatedAt      time.Time       `json:"updated_at"`
	UpdatedBy      *uuid.UUID      `json:"updated_by,omitempty"`
}

type Event struct {
	ID            uuid.UUID       `json:"id"`
	TenantID      uuid.UUID       `json:"tenant_id"`
	RequestID     *uuid.UUID      `json:"request_id,omitempty"`
	RequestStepID *uuid.UUID      `json:"request_step_id,omitempty"`
	Action        string          `json:"action"`
	FromStatus    *string         `json:"from_status,omitempty"`
	ToStatus      *string         `json:"to_status,omitempty"`
	ActorUserID   *uuid.UUID      `json:"actor_user_id,omitempty"`
	ActorEmail    *string         `json:"actor_email,omitempty"`
	IPAddress     *string         `json:"ip_address,omitempty"`
	UserAgent     *string         `json:"user_agent,omitempty"`
	Comments      *string         `json:"comments,omitempty"`
	Metadata      json.RawMessage `json:"metadata,omitempty"`
	Inactive      bool            `json:"inactive"`
	CreatedAt     time.Time       `json:"created_at"`
	CreatedBy     *uuid.UUID      `json:"created_by,omitempty"`
	UpdatedAt     time.Time       `json:"updated_at"`
	UpdatedBy     *uuid.UUID      `json:"updated_by,omitempty"`
}

type ESignProviderSettings struct {
	ID                   uuid.UUID       `json:"id"`
	TenantID             uuid.UUID       `json:"tenant_id"`
	Provider             string          `json:"provider"`
	DisplayName          string          `json:"display_name"`
	IsEnabled            bool            `json:"is_enabled"`
	Environment          string          `json:"environment"`
	BaseURL              *string         `json:"base_url,omitempty"`
	ClientID             *string         `json:"client_id,omitempty"`
	APIKey               *string         `json:"api_key,omitempty"`
	APISecret            *string         `json:"api_secret,omitempty"`
	WebhookSecret        *string         `json:"webhook_secret,omitempty"`
	CallbackURL          *string         `json:"callback_url,omitempty"`
	DefaultSignatureMode string          `json:"default_signature_mode"`
	MaxRetryAttempts     int32           `json:"max_retry_attempts"`
	RetryBackoffSeconds  int32           `json:"retry_backoff_seconds"`
	Metadata             json.RawMessage `json:"metadata,omitempty"`
	LastTestStatus       *string         `json:"last_test_status,omitempty"`
	LastTestMessage      *string         `json:"last_test_message,omitempty"`
	LastTestedAt         *time.Time      `json:"last_tested_at,omitempty"`
	Inactive             bool            `json:"inactive"`
	CreatedAt            time.Time       `json:"created_at"`
	CreatedBy            *uuid.UUID      `json:"created_by,omitempty"`
	UpdatedAt            time.Time       `json:"updated_at"`
	UpdatedBy            *uuid.UUID      `json:"updated_by,omitempty"`
}

type ProviderStepLink struct {
	ID                      uuid.UUID       `json:"id"`
	TenantID                uuid.UUID       `json:"tenant_id"`
	WorkflowStepID          uuid.UUID       `json:"workflow_step_id"`
	ProviderSettingsID      uuid.UUID       `json:"provider_settings_id"`
	ProviderStepType        string          `json:"provider_step_type"`
	SignatureMode           string          `json:"signature_mode"`
	RequireSignedDocument   bool            `json:"require_signed_document"`
	RequireAuditCertificate bool            `json:"require_audit_certificate"`
	Metadata                json.RawMessage `json:"metadata,omitempty"`
	Inactive                bool            `json:"inactive"`
	CreatedAt               time.Time       `json:"created_at"`
	CreatedBy               *uuid.UUID      `json:"created_by,omitempty"`
	UpdatedAt               time.Time       `json:"updated_at"`
	UpdatedBy               *uuid.UUID      `json:"updated_by,omitempty"`
}

type ProviderRequest struct {
	ID                      uuid.UUID       `json:"id"`
	TenantID                uuid.UUID       `json:"tenant_id"`
	RequestID               uuid.UUID       `json:"request_id"`
	RequestStepID           uuid.UUID       `json:"request_step_id"`
	ProviderSettingsID      uuid.UUID       `json:"provider_settings_id"`
	Provider                string          `json:"provider"`
	ProviderReference       string          `json:"provider_reference"`
	ProviderSignerReference *string         `json:"provider_signer_reference,omitempty"`
	Status                  string          `json:"status"`
	ProviderStatus          *string         `json:"provider_status,omitempty"`
	RedirectURL             *string         `json:"redirect_url,omitempty"`
	SignedArtifactID        *uuid.UUID      `json:"signed_artifact_id,omitempty"`
	AuditArtifactID         *uuid.UUID      `json:"audit_artifact_id,omitempty"`
	LastError               *string         `json:"last_error,omitempty"`
	RetryCount              int32           `json:"retry_count"`
	NextRetryAt             *time.Time      `json:"next_retry_at,omitempty"`
	CompletedAt             *time.Time      `json:"completed_at,omitempty"`
	Metadata                json.RawMessage `json:"metadata,omitempty"`
	Inactive                bool            `json:"inactive"`
	CreatedAt               time.Time       `json:"created_at"`
	CreatedBy               *uuid.UUID      `json:"created_by,omitempty"`
	UpdatedAt               time.Time       `json:"updated_at"`
	UpdatedBy               *uuid.UUID      `json:"updated_by,omitempty"`
}

type ProviderWebhookEvent struct {
	ID                 uuid.UUID       `json:"id"`
	TenantID           uuid.UUID       `json:"tenant_id"`
	ProviderSettingsID *uuid.UUID      `json:"provider_settings_id,omitempty"`
	ProviderRequestID  *uuid.UUID      `json:"provider_request_id,omitempty"`
	RequestID          *uuid.UUID      `json:"request_id,omitempty"`
	RequestStepID      *uuid.UUID      `json:"request_step_id,omitempty"`
	Provider           string          `json:"provider"`
	ProviderReference  *string         `json:"provider_reference,omitempty"`
	EventType          string          `json:"event_type"`
	SignatureValid     bool            `json:"signature_valid"`
	ReceivedSignature  *string         `json:"received_signature,omitempty"`
	Payload            json.RawMessage `json:"payload,omitempty"`
	ProcessedAt        *time.Time      `json:"processed_at,omitempty"`
	ProcessingError    *string         `json:"processing_error,omitempty"`
	Inactive           bool            `json:"inactive"`
	CreatedAt          time.Time       `json:"created_at"`
	CreatedBy          *uuid.UUID      `json:"created_by,omitempty"`
	UpdatedAt          time.Time       `json:"updated_at"`
	UpdatedBy          *uuid.UUID      `json:"updated_by,omitempty"`
}

type RequestFilter struct {
	TenantID         uuid.UUID
	Status           *string
	SourceModule     *string
	SourceEntityType *string
	SourceEntityID   *uuid.UUID
	Search           *string
}

func CleanString(value *string) *string {
	if value == nil {
		return nil
	}
	clean := strings.TrimSpace(*value)
	if clean == "" {
		return nil
	}
	return &clean
}

func NormalizeMetadata(value json.RawMessage) (json.RawMessage, error) {
	if len(value) == 0 {
		return json.RawMessage(`{}`), nil
	}
	if !json.Valid(value) {
		return nil, ErrInvalidMetadata
	}
	var parsed any
	if err := json.Unmarshal(value, &parsed); err != nil {
		return nil, ErrInvalidMetadata
	}
	if _, ok := parsed.(map[string]any); !ok {
		return nil, ErrInvalidMetadata
	}
	return value, nil
}

func NewActionToken() (string, error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw[:]), nil
}

func ValidateStorageProvider(value string) (string, error) {
	clean := strings.ToLower(strings.TrimSpace(value))
	if clean == "" {
		clean = StorageProviderMinIO
	}
	switch clean {
	case StorageProviderMinIO, StorageProviderS3:
		return clean, nil
	default:
		return "", ErrInvalidStorageSettings
	}
}

func ValidateESignProvider(value string) (string, error) {
	clean := strings.ToLower(strings.TrimSpace(value))
	switch clean {
	case ESignProviderDigio, ESignProviderLeegality, ESignProviderDSC, ESignProviderAadhaar, ESignProviderCustom:
		return clean, nil
	default:
		return "", ErrInvalidESignProvider
	}
}

func ValidateESignEnvironment(value string) (string, error) {
	clean := strings.ToLower(strings.TrimSpace(value))
	if clean == "" {
		clean = ESignEnvironmentSandbox
	}
	switch clean {
	case ESignEnvironmentSandbox, ESignEnvironmentProd:
		return clean, nil
	default:
		return "", ErrInvalidESignProvider
	}
}

func ValidateSignatureMode(value string) (string, error) {
	clean := strings.ToLower(strings.TrimSpace(value))
	if clean == "" {
		clean = SignatureModeElectronic
	}
	switch clean {
	case SignatureModeElectronic, SignatureModeAadhaar, SignatureModeDSC, SignatureModeOTP, SignatureModeCustom:
		return clean, nil
	default:
		return "", ErrInvalidESignProvider
	}
}

func ValidateProviderStepType(value string) (string, error) {
	clean := strings.ToLower(strings.TrimSpace(value))
	if clean == "" {
		clean = ProviderStepTypeESign
	}
	switch clean {
	case ProviderStepTypeESign, ProviderStepTypeDSC, ProviderStepTypeAadhaar, ProviderStepTypeReview:
		return clean, nil
	default:
		return "", ErrInvalidProviderStep
	}
}

func ValidateProviderStatus(value string) (string, error) {
	clean := strings.ToLower(strings.TrimSpace(value))
	if clean == "" {
		clean = ProviderStatusCreated
	}
	switch clean {
	case ProviderStatusCreated, ProviderStatusSent, ProviderStatusDelivered, ProviderStatusViewed, ProviderStatusCompleted, ProviderStatusFailed, ProviderStatusCancelled, ProviderStatusExpired:
		return clean, nil
	default:
		return "", ErrInvalidProviderRequest
	}
}

func ValidateRequestStatus(value string) (string, error) {
	clean := strings.ToLower(strings.TrimSpace(value))
	switch clean {
	case RequestStatusDraft, RequestStatusPending, RequestStatusCompleted, RequestStatusRejected, RequestStatusRecalled, RequestStatusCancelled:
		return clean, nil
	default:
		return "", ErrInvalidRequest
	}
}

func ValidateStepStatus(value string) (string, error) {
	clean := strings.ToLower(strings.TrimSpace(value))
	switch clean {
	case StepStatusWaiting, StepStatusPending, StepStatusApproved, StepStatusReviewed, StepStatusSigned, StepStatusRejected, StepStatusSkipped:
		return clean, nil
	default:
		return "", ErrInvalidRequestStep
	}
}

func ValidateStepType(value string) (string, error) {
	clean := strings.ToLower(strings.TrimSpace(value))
	switch clean {
	case StepTypeApproval, StepTypeReview, StepTypeSignature, StepTypeCC:
		return clean, nil
	default:
		return "", ErrInvalidWorkflowStep
	}
}

func ValidateRoutingMode(value string) (string, error) {
	clean := strings.ToLower(strings.TrimSpace(value))
	if clean == "" {
		clean = RoutingSequential
	}
	switch clean {
	case RoutingSequential, RoutingParallel:
		return clean, nil
	default:
		return "", ErrInvalidWorkflowStep
	}
}

func ValidateActorKind(value string) (string, error) {
	clean := strings.ToLower(strings.TrimSpace(value))
	switch clean {
	case ActorKindRole, ActorKindUser, ActorKindRequester, ActorKindManager, ActorKindExternalEmail:
		return clean, nil
	default:
		return "", ErrInvalidWorkflowStep
	}
}

func TerminalRequest(status string) bool {
	return status == RequestStatusCompleted || status == RequestStatusRejected || status == RequestStatusRecalled || status == RequestStatusCancelled
}
