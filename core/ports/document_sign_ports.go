package ports

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/ranakdinesh/spur-documentsign/core/domain"
)

type Repository interface {
	UpsertStorageProviderSettings(ctx context.Context, item *domain.StorageProviderSettings, actorID *uuid.UUID) (*domain.StorageProviderSettings, error)
	GetStorageProviderSettings(ctx context.Context, tenantID uuid.UUID) (*domain.StorageProviderSettings, error)
	UpdateStorageProviderTestResult(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, status string, message *string, actorID *uuid.UUID) (*domain.StorageProviderSettings, error)

	UpsertESignProviderSettings(ctx context.Context, item *domain.ESignProviderSettings, actorID *uuid.UUID) (*domain.ESignProviderSettings, error)
	ListESignProviderSettings(ctx context.Context, tenantID uuid.UUID) ([]*domain.ESignProviderSettings, error)
	GetESignProviderSettings(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*domain.ESignProviderSettings, error)
	GetESignProviderSettingsByProvider(ctx context.Context, tenantID uuid.UUID, provider string) (*domain.ESignProviderSettings, error)
	UpdateESignProviderTestResult(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, status string, message *string, actorID *uuid.UUID) (*domain.ESignProviderSettings, error)
	UpsertESignProviderStepLink(ctx context.Context, item *domain.ProviderStepLink, actorID *uuid.UUID) (*domain.ProviderStepLink, error)
	ListESignProviderStepLinks(ctx context.Context, tenantID uuid.UUID, workflowStepID *uuid.UUID) ([]*domain.ProviderStepLink, error)
	GetESignProviderStepLinkByWorkflowStep(ctx context.Context, tenantID uuid.UUID, workflowStepID uuid.UUID) (*domain.ProviderStepLink, error)
	CreateESignProviderRequest(ctx context.Context, item *domain.ProviderRequest, actorID *uuid.UUID) (*domain.ProviderRequest, error)
	ListESignProviderRequestsByRequest(ctx context.Context, tenantID uuid.UUID, requestID uuid.UUID) ([]*domain.ProviderRequest, error)
	GetESignProviderRequestByStep(ctx context.Context, tenantID uuid.UUID, requestStepID uuid.UUID) (*domain.ProviderRequest, error)
	GetESignProviderRequestByReference(ctx context.Context, provider string, providerReference string) (*domain.ProviderRequest, error)
	UpdateESignProviderRequestStatus(ctx context.Context, item *domain.ProviderRequest, actorID *uuid.UUID) (*domain.ProviderRequest, error)
	CreateESignProviderWebhookEvent(ctx context.Context, item *domain.ProviderWebhookEvent, actorID *uuid.UUID) (*domain.ProviderWebhookEvent, error)
	ListESignProviderWebhookEvents(ctx context.Context, tenantID uuid.UUID, requestID *uuid.UUID) ([]*domain.ProviderWebhookEvent, error)

	CreateTemplate(ctx context.Context, item *domain.Template, actorID *uuid.UUID) (*domain.Template, error)
	ListTemplates(ctx context.Context, tenantID uuid.UUID, documentType *string, search *string) ([]*domain.Template, error)
	GetTemplate(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*domain.Template, error)
	UpdateTemplate(ctx context.Context, item *domain.Template, actorID *uuid.UUID) (*domain.Template, error)

	CreateWorkflow(ctx context.Context, item *domain.WorkflowDefinition, actorID *uuid.UUID) (*domain.WorkflowDefinition, error)
	ListWorkflows(ctx context.Context, tenantID uuid.UUID, documentType *string, search *string) ([]*domain.WorkflowDefinition, error)
	GetWorkflow(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*domain.WorkflowDefinition, error)
	UpdateWorkflow(ctx context.Context, item *domain.WorkflowDefinition, actorID *uuid.UUID) (*domain.WorkflowDefinition, error)
	ReplaceWorkflowSteps(ctx context.Context, tenantID uuid.UUID, workflowID uuid.UUID, steps []*domain.WorkflowStep, actorID *uuid.UUID) ([]*domain.WorkflowStep, error)
	ListWorkflowSteps(ctx context.Context, tenantID uuid.UUID, workflowID uuid.UUID) ([]*domain.WorkflowStep, error)

	CreateRequest(ctx context.Context, item *domain.Request, actorID *uuid.UUID) (*domain.Request, error)
	ListRequests(ctx context.Context, filter domain.RequestFilter) ([]*domain.Request, error)
	GetRequest(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*domain.Request, error)
	UpdateRequestStatus(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, status string, currentStepOrder *int32, actorID *uuid.UUID) (*domain.Request, error)
	UpdateRequestDocumentPath(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, path string, signed bool, actorID *uuid.UUID) (*domain.Request, error)
	CreateRequestStep(ctx context.Context, item *domain.RequestStep, actorID *uuid.UUID) (*domain.RequestStep, error)
	ListRequestSteps(ctx context.Context, tenantID uuid.UUID, requestID uuid.UUID) ([]*domain.RequestStep, error)
	GetRequestStep(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*domain.RequestStep, error)
	GetRequestStepByToken(ctx context.Context, token string) (*domain.RequestStep, error)
	UpdateRequestStepStatus(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, status string, actorID *uuid.UUID, actorEmail *string, signatureName *string, signatureMethod *string, signatureHash *string, comments *string) (*domain.RequestStep, error)
	ActivateRequestStepsByOrder(ctx context.Context, tenantID uuid.UUID, requestID uuid.UUID, stepOrder int32, actorID *uuid.UUID) error

	CreateArtifact(ctx context.Context, item *domain.Artifact, actorID *uuid.UUID) (*domain.Artifact, error)
	ListArtifacts(ctx context.Context, tenantID uuid.UUID, requestID uuid.UUID) ([]*domain.Artifact, error)
	CreateEvent(ctx context.Context, item *domain.Event, actorID *uuid.UUID) (*domain.Event, error)
	ListEvents(ctx context.Context, tenantID uuid.UUID, requestID *uuid.UUID) ([]*domain.Event, error)

	RunAsSystem(ctx context.Context, fn func(context.Context) error) error
}

type ObjectStorage interface {
	PutObject(ctx context.Context, settings *domain.StorageProviderSettings, input StoreObjectInput) (string, error)
	TestStorage(ctx context.Context, settings *domain.StorageProviderSettings) error
}

type DocumentStorage interface {
	StoreDocument(ctx context.Context, input StoreDocumentInput) (string, error)
}

type ESignProviderAdapter interface {
	Provider() string
	Test(ctx context.Context, settings *domain.ESignProviderSettings) error
	Start(ctx context.Context, settings *domain.ESignProviderSettings, request *domain.Request, step *domain.RequestStep, link *domain.ProviderStepLink) (*ProviderStartResult, error)
	VerifyWebhook(ctx context.Context, settings *domain.ESignProviderSettings, payload []byte, signature string) error
	ParseWebhook(ctx context.Context, settings *domain.ESignProviderSettings, payload []byte) (*ProviderWebhookResult, error)
}

type StoreObjectInput struct {
	TenantID     uuid.UUID
	Category     string
	RequestID    uuid.UUID
	ArtifactType string
	FileName     string
	ContentType  string
	Content      []byte
}

type StoreDocumentInput struct {
	TenantID     uuid.UUID
	RequestID    uuid.UUID
	ArtifactType string
	FileName     string
	ContentType  string
	Content      []byte
}

type ProviderStartResult struct {
	ProviderReference       string          `json:"provider_reference"`
	ProviderSignerReference *string         `json:"provider_signer_reference,omitempty"`
	Status                  string          `json:"status"`
	ProviderStatus          *string         `json:"provider_status,omitempty"`
	RedirectURL             *string         `json:"redirect_url,omitempty"`
	Metadata                json.RawMessage `json:"metadata,omitempty"`
}

type ProviderWebhookResult struct {
	ProviderReference       string          `json:"provider_reference"`
	ProviderSignerReference *string         `json:"provider_signer_reference,omitempty"`
	Status                  string          `json:"status"`
	ProviderStatus          *string         `json:"provider_status,omitempty"`
	EventType               string          `json:"event_type"`
	RedirectURL             *string         `json:"redirect_url,omitempty"`
	SignedDocumentURL       *string         `json:"signed_document_url,omitempty"`
	AuditCertificateURL     *string         `json:"audit_certificate_url,omitempty"`
	LastError               *string         `json:"last_error,omitempty"`
	Metadata                json.RawMessage `json:"metadata,omitempty"`
}

type Service interface {
	UpsertStorageProviderSettings(ctx context.Context, cmd StorageProviderSettingsCommand) (*domain.StorageProviderSettings, error)
	GetStorageProviderSettings(ctx context.Context, tenantID uuid.UUID) (*domain.StorageProviderSettings, error)
	TestStorageProviderSettings(ctx context.Context, tenantID uuid.UUID, actorID *uuid.UUID) (*domain.StorageProviderSettings, error)
	UpsertESignProviderSettings(ctx context.Context, cmd ESignProviderSettingsCommand) (*domain.ESignProviderSettings, error)
	ListESignProviderSettings(ctx context.Context, tenantID uuid.UUID) ([]*domain.ESignProviderSettings, error)
	TestESignProviderSettings(ctx context.Context, tenantID uuid.UUID, provider string, actorID *uuid.UUID) (*domain.ESignProviderSettings, error)
	UpsertESignProviderStepLink(ctx context.Context, cmd ProviderStepLinkCommand) (*domain.ProviderStepLink, error)
	ListESignProviderStepLinks(ctx context.Context, tenantID uuid.UUID, workflowStepID *uuid.UUID) ([]*domain.ProviderStepLink, error)
	StartESignProviderStep(ctx context.Context, cmd ProviderStepStartCommand) (*domain.ProviderRequest, error)
	SyncESignProviderWebhook(ctx context.Context, cmd ProviderWebhookCommand) (*domain.ProviderWebhookEvent, error)
	CreateTemplate(ctx context.Context, cmd TemplateCommand) (*domain.Template, error)
	ListTemplates(ctx context.Context, tenantID uuid.UUID, documentType *string, search *string) ([]*domain.Template, error)
	UpdateTemplate(ctx context.Context, cmd TemplateCommand) (*domain.Template, error)
	CreateWorkflow(ctx context.Context, cmd WorkflowCommand) (*domain.WorkflowDefinition, error)
	ListWorkflows(ctx context.Context, tenantID uuid.UUID, documentType *string, search *string) ([]*domain.WorkflowDefinition, error)
	UpdateWorkflow(ctx context.Context, cmd WorkflowCommand) (*domain.WorkflowDefinition, error)
	GetWorkflow(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*domain.WorkflowDefinition, error)
	CreateRequest(ctx context.Context, cmd RequestCommand) (*domain.Request, error)
	ListRequests(ctx context.Context, filter domain.RequestFilter) ([]*domain.Request, error)
	GetRequest(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*domain.Request, error)
	ActOnStep(ctx context.Context, cmd StepActionCommand) (*domain.Request, error)
	RecallRequest(ctx context.Context, cmd RecallRequestCommand) (*domain.Request, error)
	StoreRequestArtifact(ctx context.Context, cmd StoreArtifactCommand) (*domain.Artifact, error)
	ListEvents(ctx context.Context, tenantID uuid.UUID, requestID *uuid.UUID) ([]*domain.Event, error)
}

type StorageProviderSettingsCommand struct {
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
	ActorID             *uuid.UUID `json:"-"`
}

type ESignProviderSettingsCommand struct {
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
	ActorID              *uuid.UUID      `json:"-"`
}

type ProviderStepLinkCommand struct {
	TenantID                uuid.UUID       `json:"tenant_id"`
	WorkflowStepID          uuid.UUID       `json:"workflow_step_id"`
	ProviderSettingsID      uuid.UUID       `json:"provider_settings_id"`
	ProviderStepType        string          `json:"provider_step_type"`
	SignatureMode           string          `json:"signature_mode"`
	RequireSignedDocument   bool            `json:"require_signed_document"`
	RequireAuditCertificate bool            `json:"require_audit_certificate"`
	Metadata                json.RawMessage `json:"metadata,omitempty"`
	ActorID                 *uuid.UUID      `json:"-"`
}

type ProviderStepStartCommand struct {
	TenantID  uuid.UUID  `json:"tenant_id"`
	RequestID uuid.UUID  `json:"request_id"`
	StepID    uuid.UUID  `json:"step_id"`
	ActorID   *uuid.UUID `json:"-"`
}

type ProviderWebhookCommand struct {
	Provider  string
	Signature string
	Payload   []byte
	IPAddress *string
	UserAgent *string
	ActorID   *uuid.UUID
}

type TemplateCommand struct {
	ID                uuid.UUID       `json:"id,omitempty"`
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
	ActorID           *uuid.UUID      `json:"-"`
}

type WorkflowCommand struct {
	ID             uuid.UUID             `json:"id,omitempty"`
	TenantID       uuid.UUID             `json:"tenant_id"`
	Code           string                `json:"code"`
	Name           string                `json:"name"`
	Description    *string               `json:"description,omitempty"`
	DocumentType   *string               `json:"document_type,omitempty"`
	InitiatorKind  string                `json:"initiator_kind"`
	InitiatorValue *string               `json:"initiator_value,omitempty"`
	IsDefault      bool                  `json:"is_default"`
	IsActive       bool                  `json:"is_active"`
	Metadata       json.RawMessage       `json:"metadata,omitempty"`
	Steps          []WorkflowStepCommand `json:"steps"`
	ActorID        *uuid.UUID            `json:"-"`
}

type WorkflowStepCommand struct {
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
}

type RequestCommand struct {
	TenantID         uuid.UUID       `json:"tenant_id"`
	TemplateID       *uuid.UUID      `json:"template_id,omitempty"`
	WorkflowID       uuid.UUID       `json:"workflow_id"`
	Title            string          `json:"title"`
	SourceModule     *string         `json:"source_module,omitempty"`
	SourceEntityType *string         `json:"source_entity_type,omitempty"`
	SourceEntityID   *uuid.UUID      `json:"source_entity_id,omitempty"`
	RequesterUserID  *uuid.UUID      `json:"requester_user_id,omitempty"`
	RequesterEmail   *string         `json:"requester_email,omitempty"`
	Metadata         json.RawMessage `json:"metadata,omitempty"`
	ActorID          *uuid.UUID      `json:"-"`
}

type StepActionCommand struct {
	TenantID        uuid.UUID  `json:"tenant_id"`
	RequestID       uuid.UUID  `json:"request_id"`
	StepID          uuid.UUID  `json:"step_id"`
	Action          string     `json:"action"`
	Comments        *string    `json:"comments,omitempty"`
	ActorID         *uuid.UUID `json:"-"`
	ActorEmail      *string    `json:"actor_email,omitempty"`
	SignatureName   *string    `json:"signature_name,omitempty"`
	SignatureMethod *string    `json:"signature_method,omitempty"`
	IPAddress       *string    `json:"-"`
	UserAgent       *string    `json:"-"`
}

type RecallRequestCommand struct {
	TenantID   uuid.UUID  `json:"tenant_id"`
	RequestID  uuid.UUID  `json:"request_id"`
	Comments   *string    `json:"comments,omitempty"`
	ActorID    *uuid.UUID `json:"-"`
	ActorEmail *string    `json:"actor_email,omitempty"`
}

type StoreArtifactCommand struct {
	TenantID      uuid.UUID       `json:"tenant_id"`
	RequestID     uuid.UUID       `json:"request_id"`
	ArtifactType  string          `json:"artifact_type"`
	FileName      string          `json:"file_name"`
	ContentType   string          `json:"content_type"`
	ContentBase64 string          `json:"content_base64"`
	Metadata      json.RawMessage `json:"metadata,omitempty"`
	ActorID       *uuid.UUID      `json:"-"`
}
