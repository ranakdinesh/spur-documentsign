package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/ranakdinesh/spur-documentsign/adapters/postgres/sqlc"
	"github.com/ranakdinesh/spur-documentsign/core/domain"
)

func (s *Store) UpsertStorageProviderSettings(ctx context.Context, item *domain.StorageProviderSettings, actorID *uuid.UUID) (*domain.StorageProviderSettings, error) {
	row, err := s.getQueries(ctx).UpsertStorageProviderSettings(ctx, sqlc.UpsertStorageProviderSettingsParams{TenantID: item.TenantID, Provider: item.Provider, IsEnabled: item.IsEnabled, Bucket: item.Bucket, Region: textFromPtr(item.Region), Endpoint: textFromPtr(item.Endpoint), AccessKeyID: textFromPtr(item.AccessKeyID), SecretAccessKey: textFromPtr(item.SecretAccessKey), UseSsl: item.UseSSL, ForcePathStyle: item.ForcePathStyle, ObjectPrefix: textFromPtr(item.ObjectPrefix), PublicBaseUrl: textFromPtr(item.PublicBaseURL), MaxFileSizeBytes: item.MaxFileSizeBytes, AllowedContentTypes: item.AllowedContentTypes, CreatedBy: uuidFromPtr(actorID)})
	if err != nil {
		return nil, s.logDBError(ctx, "upsert storage provider settings", err, tenantIDField(item.TenantID), stringField("provider", item.Provider))
	}
	return mapStorage(row), nil
}

func (s *Store) GetStorageProviderSettings(ctx context.Context, tenantID uuid.UUID) (*domain.StorageProviderSettings, error) {
	row, err := s.getQueries(ctx).GetStorageProviderSettings(ctx, tenantID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrStorageProviderMissing
		}
		return nil, s.logDBError(ctx, "get storage provider settings", err, tenantIDField(tenantID))
	}
	return mapStorage(row), nil
}

func (s *Store) UpdateStorageProviderTestResult(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, status string, message *string, actorID *uuid.UUID) (*domain.StorageProviderSettings, error) {
	row, err := s.getQueries(ctx).UpdateStorageProviderTestResult(ctx, sqlc.UpdateStorageProviderTestResultParams{TenantID: tenantID, ID: id, LastTestStatus: textFromPtr(&status), LastTestMessage: textFromPtr(message), UpdatedBy: uuidFromPtr(actorID)})
	if err != nil {
		return nil, s.logDBError(ctx, "update storage provider test result", err, tenantIDField(tenantID), stringField("status", status))
	}
	return mapStorage(row), nil
}

func (s *Store) UpsertESignProviderSettings(ctx context.Context, item *domain.ESignProviderSettings, actorID *uuid.UUID) (*domain.ESignProviderSettings, error) {
	row, err := s.getQueries(ctx).UpsertESignProviderSettings(ctx, sqlc.UpsertESignProviderSettingsParams{TenantID: item.TenantID, Provider: item.Provider, DisplayName: item.DisplayName, IsEnabled: item.IsEnabled, Environment: item.Environment, BaseUrl: textFromPtr(item.BaseURL), ClientID: textFromPtr(item.ClientID), ApiKey: textFromPtr(item.APIKey), ApiSecret: textFromPtr(item.APISecret), WebhookSecret: textFromPtr(item.WebhookSecret), CallbackUrl: textFromPtr(item.CallbackURL), DefaultSignatureMode: item.DefaultSignatureMode, MaxRetryAttempts: item.MaxRetryAttempts, RetryBackoffSeconds: item.RetryBackoffSeconds, Metadata: jsonBytes(item.Metadata), CreatedBy: uuidFromPtr(actorID)})
	if err != nil {
		return nil, s.logDBError(ctx, "upsert e-sign provider settings", err, tenantIDField(item.TenantID), stringField("provider", item.Provider))
	}
	return mapESignProviderSettings(row), nil
}

func (s *Store) ListESignProviderSettings(ctx context.Context, tenantID uuid.UUID) ([]*domain.ESignProviderSettings, error) {
	rows, err := s.getQueries(ctx).ListESignProviderSettings(ctx, tenantID)
	if err != nil {
		return nil, s.logDBError(ctx, "list e-sign provider settings", err, tenantIDField(tenantID))
	}
	return mapESignProviderSettingsList(rows), nil
}

func (s *Store) GetESignProviderSettings(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*domain.ESignProviderSettings, error) {
	row, err := s.getQueries(ctx).GetESignProviderSettings(ctx, sqlc.GetESignProviderSettingsParams{TenantID: tenantID, ID: id})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrESignProviderMissing
		}
		return nil, s.logDBError(ctx, "get e-sign provider settings", err, tenantIDField(tenantID), stringField("provider_settings_id", id.String()))
	}
	return mapESignProviderSettings(row), nil
}

func (s *Store) GetESignProviderSettingsByProvider(ctx context.Context, tenantID uuid.UUID, provider string) (*domain.ESignProviderSettings, error) {
	row, err := s.getQueries(ctx).GetESignProviderSettingsByProvider(ctx, sqlc.GetESignProviderSettingsByProviderParams{TenantID: tenantID, Provider: provider})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrESignProviderMissing
		}
		return nil, s.logDBError(ctx, "get e-sign provider settings by provider", err, tenantIDField(tenantID), stringField("provider", provider))
	}
	return mapESignProviderSettings(row), nil
}

func (s *Store) UpdateESignProviderTestResult(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, status string, message *string, actorID *uuid.UUID) (*domain.ESignProviderSettings, error) {
	row, err := s.getQueries(ctx).UpdateESignProviderTestResult(ctx, sqlc.UpdateESignProviderTestResultParams{TenantID: tenantID, ID: id, LastTestStatus: textFromPtr(&status), LastTestMessage: textFromPtr(message), UpdatedBy: uuidFromPtr(actorID)})
	if err != nil {
		return nil, s.logDBError(ctx, "update e-sign provider test result", err, tenantIDField(tenantID), stringField("status", status))
	}
	return mapESignProviderSettings(row), nil
}

func (s *Store) UpsertESignProviderStepLink(ctx context.Context, item *domain.ProviderStepLink, actorID *uuid.UUID) (*domain.ProviderStepLink, error) {
	row, err := s.getQueries(ctx).UpsertESignProviderStepLink(ctx, sqlc.UpsertESignProviderStepLinkParams{TenantID: item.TenantID, WorkflowStepID: item.WorkflowStepID, ProviderSettingsID: item.ProviderSettingsID, ProviderStepType: item.ProviderStepType, SignatureMode: item.SignatureMode, RequireSignedDocument: item.RequireSignedDocument, RequireAuditCertificate: item.RequireAuditCertificate, Metadata: jsonBytes(item.Metadata), CreatedBy: uuidFromPtr(actorID)})
	if err != nil {
		return nil, s.logDBError(ctx, "upsert e-sign provider step link", err, tenantIDField(item.TenantID), stringField("workflow_step_id", item.WorkflowStepID.String()))
	}
	return mapProviderStepLink(row), nil
}

func (s *Store) ListESignProviderStepLinks(ctx context.Context, tenantID uuid.UUID, workflowStepID *uuid.UUID) ([]*domain.ProviderStepLink, error) {
	rows, err := s.getQueries(ctx).ListESignProviderStepLinks(ctx, sqlc.ListESignProviderStepLinksParams{TenantID: tenantID, WorkflowStepID: uuidFromPtr(workflowStepID)})
	if err != nil {
		return nil, s.logDBError(ctx, "list e-sign provider step links", err, tenantIDField(tenantID))
	}
	return mapProviderStepLinks(rows), nil
}

func (s *Store) GetESignProviderStepLinkByWorkflowStep(ctx context.Context, tenantID uuid.UUID, workflowStepID uuid.UUID) (*domain.ProviderStepLink, error) {
	row, err := s.getQueries(ctx).GetESignProviderStepLinkByWorkflowStep(ctx, sqlc.GetESignProviderStepLinkByWorkflowStepParams{TenantID: tenantID, WorkflowStepID: workflowStepID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrInvalidProviderStep
		}
		return nil, s.logDBError(ctx, "get e-sign provider step link", err, tenantIDField(tenantID), stringField("workflow_step_id", workflowStepID.String()))
	}
	return mapProviderStepLink(row), nil
}

func (s *Store) CreateESignProviderRequest(ctx context.Context, item *domain.ProviderRequest, actorID *uuid.UUID) (*domain.ProviderRequest, error) {
	row, err := s.getQueries(ctx).CreateESignProviderRequest(ctx, sqlc.CreateESignProviderRequestParams{TenantID: item.TenantID, RequestID: item.RequestID, RequestStepID: item.RequestStepID, ProviderSettingsID: item.ProviderSettingsID, Provider: item.Provider, ProviderReference: item.ProviderReference, ProviderSignerReference: textFromPtr(item.ProviderSignerReference), Status: item.Status, ProviderStatus: textFromPtr(item.ProviderStatus), RedirectUrl: textFromPtr(item.RedirectURL), LastError: textFromPtr(item.LastError), RetryCount: item.RetryCount, NextRetryAt: timestamptzFromPtr(item.NextRetryAt), Metadata: jsonBytes(item.Metadata), CreatedBy: uuidFromPtr(actorID)})
	if err != nil {
		return nil, s.logDBError(ctx, "create e-sign provider request", err, tenantIDField(item.TenantID), stringField("request_step_id", item.RequestStepID.String()))
	}
	return mapProviderRequest(row), nil
}

func (s *Store) ListESignProviderRequestsByRequest(ctx context.Context, tenantID uuid.UUID, requestID uuid.UUID) ([]*domain.ProviderRequest, error) {
	rows, err := s.getQueries(ctx).ListESignProviderRequestsByRequest(ctx, sqlc.ListESignProviderRequestsByRequestParams{TenantID: tenantID, RequestID: requestID})
	if err != nil {
		return nil, s.logDBError(ctx, "list e-sign provider requests", err, tenantIDField(tenantID), stringField("request_id", requestID.String()))
	}
	return mapProviderRequests(rows), nil
}

func (s *Store) GetESignProviderRequestByStep(ctx context.Context, tenantID uuid.UUID, requestStepID uuid.UUID) (*domain.ProviderRequest, error) {
	row, err := s.getQueries(ctx).GetESignProviderRequestByStep(ctx, sqlc.GetESignProviderRequestByStepParams{TenantID: tenantID, RequestStepID: requestStepID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrInvalidProviderRequest
		}
		return nil, s.logDBError(ctx, "get e-sign provider request by step", err, tenantIDField(tenantID), stringField("request_step_id", requestStepID.String()))
	}
	return mapProviderRequest(row), nil
}

func (s *Store) GetESignProviderRequestByReference(ctx context.Context, provider string, providerReference string) (*domain.ProviderRequest, error) {
	row, err := s.getQueries(ctx).GetESignProviderRequestByReference(ctx, sqlc.GetESignProviderRequestByReferenceParams{Provider: provider, ProviderReference: providerReference})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrInvalidProviderRequest
		}
		return nil, s.logDBError(ctx, "get e-sign provider request by reference", err, stringField("provider", provider), stringField("provider_reference", providerReference))
	}
	return mapProviderRequest(row), nil
}

func (s *Store) UpdateESignProviderRequestStatus(ctx context.Context, item *domain.ProviderRequest, actorID *uuid.UUID) (*domain.ProviderRequest, error) {
	row, err := s.getQueries(ctx).UpdateESignProviderRequestStatus(ctx, sqlc.UpdateESignProviderRequestStatusParams{TenantID: item.TenantID, ID: item.ID, RequestStepID: item.RequestStepID, Status: item.Status, ProviderStatus: textFromPtr(item.ProviderStatus), RedirectUrl: textFromPtr(item.RedirectURL), SignedArtifactID: uuidFromPtr(item.SignedArtifactID), AuditArtifactID: uuidFromPtr(item.AuditArtifactID), LastError: textFromPtr(item.LastError), RetryCount: item.RetryCount, NextRetryAt: timestamptzFromPtr(item.NextRetryAt), Metadata: jsonBytes(item.Metadata), UpdatedBy: uuidFromPtr(actorID)})
	if err != nil {
		return nil, s.logDBError(ctx, "update e-sign provider request status", err, tenantIDField(item.TenantID), stringField("provider_request_id", item.ID.String()), stringField("status", item.Status))
	}
	return mapProviderRequest(row), nil
}

func (s *Store) CreateESignProviderWebhookEvent(ctx context.Context, item *domain.ProviderWebhookEvent, actorID *uuid.UUID) (*domain.ProviderWebhookEvent, error) {
	row, err := s.getQueries(ctx).CreateESignProviderWebhookEvent(ctx, sqlc.CreateESignProviderWebhookEventParams{TenantID: item.TenantID, ProviderSettingsID: uuidFromPtr(item.ProviderSettingsID), ProviderRequestID: uuidFromPtr(item.ProviderRequestID), RequestID: uuidFromPtr(item.RequestID), RequestStepID: uuidFromPtr(item.RequestStepID), Provider: item.Provider, ProviderReference: textFromPtr(item.ProviderReference), EventType: item.EventType, SignatureValid: item.SignatureValid, ReceivedSignature: textFromPtr(item.ReceivedSignature), Payload: jsonBytes(item.Payload), ProcessedAt: timestamptzFromPtr(item.ProcessedAt), ProcessingError: textFromPtr(item.ProcessingError), CreatedBy: uuidFromPtr(actorID)})
	if err != nil {
		return nil, s.logDBError(ctx, "create e-sign provider webhook event", err, tenantIDField(item.TenantID), stringField("provider", item.Provider))
	}
	return mapProviderWebhookEvent(row), nil
}

func (s *Store) ListESignProviderWebhookEvents(ctx context.Context, tenantID uuid.UUID, requestID *uuid.UUID) ([]*domain.ProviderWebhookEvent, error) {
	rows, err := s.getQueries(ctx).ListESignProviderWebhookEvents(ctx, sqlc.ListESignProviderWebhookEventsParams{TenantID: tenantID, RequestID: uuidFromPtr(requestID)})
	if err != nil {
		return nil, s.logDBError(ctx, "list e-sign provider webhook events", err, tenantIDField(tenantID))
	}
	return mapProviderWebhookEvents(rows), nil
}

func (s *Store) CreateTemplate(ctx context.Context, item *domain.Template, actorID *uuid.UUID) (*domain.Template, error) {
	row, err := s.getQueries(ctx).CreateTemplate(ctx, sqlc.CreateTemplateParams{TenantID: item.TenantID, Code: item.Code, Name: item.Name, Description: textFromPtr(item.Description), DocumentType: item.DocumentType, Subject: textFromPtr(item.Subject), BodyHtml: textFromPtr(item.BodyHTML), DefaultWorkflowID: uuidFromPtr(item.DefaultWorkflowID), Metadata: jsonBytes(item.Metadata), IsActive: item.IsActive, CreatedBy: uuidFromPtr(actorID)})
	if err != nil {
		return nil, s.logDBError(ctx, "create template", err, tenantIDField(item.TenantID), stringField("code", item.Code))
	}
	return mapTemplate(row), nil
}

func (s *Store) ListTemplates(ctx context.Context, tenantID uuid.UUID, documentType *string, search *string) ([]*domain.Template, error) {
	rows, err := s.getQueries(ctx).ListTemplates(ctx, sqlc.ListTemplatesParams{TenantID: tenantID, DocumentType: textFromPtr(documentType), Search: textFromPtr(search)})
	if err != nil {
		return nil, s.logDBError(ctx, "list templates", err, tenantIDField(tenantID))
	}
	return mapTemplates(rows), nil
}

func (s *Store) GetTemplate(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*domain.Template, error) {
	row, err := s.getQueries(ctx).GetTemplate(ctx, sqlc.GetTemplateParams{TenantID: tenantID, ID: id})
	if err != nil {
		return nil, s.logDBError(ctx, "get template", err, tenantIDField(tenantID), stringField("template_id", id.String()))
	}
	return mapTemplate(row), nil
}

func (s *Store) UpdateTemplate(ctx context.Context, item *domain.Template, actorID *uuid.UUID) (*domain.Template, error) {
	row, err := s.getQueries(ctx).UpdateTemplate(ctx, sqlc.UpdateTemplateParams{TenantID: item.TenantID, ID: item.ID, Code: item.Code, Name: item.Name, Description: textFromPtr(item.Description), DocumentType: item.DocumentType, Subject: textFromPtr(item.Subject), BodyHtml: textFromPtr(item.BodyHTML), DefaultWorkflowID: uuidFromPtr(item.DefaultWorkflowID), Metadata: jsonBytes(item.Metadata), IsActive: item.IsActive, UpdatedBy: uuidFromPtr(actorID)})
	if err != nil {
		return nil, s.logDBError(ctx, "update template", err, tenantIDField(item.TenantID), stringField("template_id", item.ID.String()))
	}
	return mapTemplate(row), nil
}

func (s *Store) CreateWorkflow(ctx context.Context, item *domain.WorkflowDefinition, actorID *uuid.UUID) (*domain.WorkflowDefinition, error) {
	row, err := s.getQueries(ctx).CreateWorkflow(ctx, sqlc.CreateWorkflowParams{TenantID: item.TenantID, Code: item.Code, Name: item.Name, Description: textFromPtr(item.Description), DocumentType: textFromPtr(item.DocumentType), InitiatorKind: item.InitiatorKind, InitiatorValue: textFromPtr(item.InitiatorValue), IsDefault: item.IsDefault, IsActive: item.IsActive, Metadata: jsonBytes(item.Metadata), CreatedBy: uuidFromPtr(actorID)})
	if err != nil {
		return nil, s.logDBError(ctx, "create workflow", err, tenantIDField(item.TenantID), stringField("code", item.Code))
	}
	return mapWorkflow(row), nil
}

func (s *Store) ListWorkflows(ctx context.Context, tenantID uuid.UUID, documentType *string, search *string) ([]*domain.WorkflowDefinition, error) {
	rows, err := s.getQueries(ctx).ListWorkflows(ctx, sqlc.ListWorkflowsParams{TenantID: tenantID, DocumentType: textFromPtr(documentType), Search: textFromPtr(search)})
	if err != nil {
		return nil, s.logDBError(ctx, "list workflows", err, tenantIDField(tenantID))
	}
	return mapWorkflows(rows), nil
}

func (s *Store) GetWorkflow(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*domain.WorkflowDefinition, error) {
	row, err := s.getQueries(ctx).GetWorkflow(ctx, sqlc.GetWorkflowParams{TenantID: tenantID, ID: id})
	if err != nil {
		return nil, s.logDBError(ctx, "get workflow", err, tenantIDField(tenantID), stringField("workflow_id", id.String()))
	}
	item := mapWorkflow(row)
	steps, _ := s.ListWorkflowSteps(ctx, tenantID, id)
	item.Steps = steps
	return item, nil
}

func (s *Store) UpdateWorkflow(ctx context.Context, item *domain.WorkflowDefinition, actorID *uuid.UUID) (*domain.WorkflowDefinition, error) {
	row, err := s.getQueries(ctx).UpdateWorkflow(ctx, sqlc.UpdateWorkflowParams{TenantID: item.TenantID, ID: item.ID, Code: item.Code, Name: item.Name, Description: textFromPtr(item.Description), DocumentType: textFromPtr(item.DocumentType), InitiatorKind: item.InitiatorKind, InitiatorValue: textFromPtr(item.InitiatorValue), IsDefault: item.IsDefault, IsActive: item.IsActive, Metadata: jsonBytes(item.Metadata), UpdatedBy: uuidFromPtr(actorID)})
	if err != nil {
		return nil, s.logDBError(ctx, "update workflow", err, tenantIDField(item.TenantID), stringField("workflow_id", item.ID.String()))
	}
	return mapWorkflow(row), nil
}

func (s *Store) ReplaceWorkflowSteps(ctx context.Context, tenantID uuid.UUID, workflowID uuid.UUID, steps []*domain.WorkflowStep, actorID *uuid.UUID) ([]*domain.WorkflowStep, error) {
	if err := s.getQueries(ctx).DeleteWorkflowSteps(ctx, sqlc.DeleteWorkflowStepsParams{TenantID: tenantID, WorkflowID: workflowID, UpdatedBy: uuidFromPtr(actorID)}); err != nil {
		return nil, s.logDBError(ctx, "delete workflow steps", err, tenantIDField(tenantID), stringField("workflow_id", workflowID.String()))
	}
	out := make([]*domain.WorkflowStep, 0, len(steps))
	for _, item := range steps {
		row, err := s.getQueries(ctx).CreateWorkflowStep(ctx, sqlc.CreateWorkflowStepParams{TenantID: tenantID, WorkflowID: workflowID, StepOrder: item.StepOrder, StepKey: item.StepKey, Name: item.Name, StepType: item.StepType, RoutingMode: item.RoutingMode, ActorKind: item.ActorKind, ActorValue: textFromPtr(item.ActorValue), Required: item.Required, AllowDelegate: item.AllowDelegate, ReminderAfterHours: item.ReminderAfterHours, EscalationAfterHours: item.EscalationAfterHours, Metadata: jsonBytes(item.Metadata), CreatedBy: uuidFromPtr(actorID)})
		if err != nil {
			return nil, s.logDBError(ctx, "create workflow step", err, tenantIDField(tenantID), stringField("workflow_id", workflowID.String()))
		}
		out = append(out, mapWorkflowStep(row))
	}
	return out, nil
}

func (s *Store) ListWorkflowSteps(ctx context.Context, tenantID uuid.UUID, workflowID uuid.UUID) ([]*domain.WorkflowStep, error) {
	rows, err := s.getQueries(ctx).ListWorkflowSteps(ctx, sqlc.ListWorkflowStepsParams{TenantID: tenantID, WorkflowID: workflowID})
	if err != nil {
		return nil, s.logDBError(ctx, "list workflow steps", err, tenantIDField(tenantID), stringField("workflow_id", workflowID.String()))
	}
	return mapWorkflowSteps(rows), nil
}

func (s *Store) CreateRequest(ctx context.Context, item *domain.Request, actorID *uuid.UUID) (*domain.Request, error) {
	row, err := s.getQueries(ctx).CreateRequest(ctx, sqlc.CreateRequestParams{TenantID: item.TenantID, TemplateID: uuidFromPtr(item.TemplateID), WorkflowID: item.WorkflowID, Title: item.Title, Status: item.Status, CurrentStepOrder: int4FromPtr(item.CurrentStepOrder), SourceModule: textFromPtr(item.SourceModule), SourceEntityType: textFromPtr(item.SourceEntityType), SourceEntityID: uuidFromPtr(item.SourceEntityID), RequesterUserID: uuidFromPtr(item.RequesterUserID), RequesterEmail: textFromPtr(item.RequesterEmail), Metadata: jsonBytes(item.Metadata), CreatedBy: uuidFromPtr(actorID)})
	if err != nil {
		return nil, s.logDBError(ctx, "create request", err, tenantIDField(item.TenantID), stringField("workflow_id", item.WorkflowID.String()))
	}
	return mapRequest(row), nil
}

func (s *Store) ListRequests(ctx context.Context, filter domain.RequestFilter) ([]*domain.Request, error) {
	rows, err := s.getQueries(ctx).ListRequests(ctx, sqlc.ListRequestsParams{TenantID: filter.TenantID, Status: textFromPtr(filter.Status), SourceModule: textFromPtr(filter.SourceModule), SourceEntityType: textFromPtr(filter.SourceEntityType), SourceEntityID: uuidFromPtr(filter.SourceEntityID), Search: textFromPtr(filter.Search)})
	if err != nil {
		return nil, s.logDBError(ctx, "list requests", err, tenantIDField(filter.TenantID))
	}
	return mapRequests(rows), nil
}

func (s *Store) GetRequest(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*domain.Request, error) {
	row, err := s.getQueries(ctx).GetRequest(ctx, sqlc.GetRequestParams{TenantID: tenantID, ID: id})
	if err != nil {
		return nil, s.logDBError(ctx, "get request", err, tenantIDField(tenantID), stringField("request_id", id.String()))
	}
	return mapRequest(row), nil
}

func (s *Store) UpdateRequestStatus(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, status string, currentStepOrder *int32, actorID *uuid.UUID) (*domain.Request, error) {
	row, err := s.getQueries(ctx).UpdateRequestStatus(ctx, sqlc.UpdateRequestStatusParams{TenantID: tenantID, ID: id, Status: status, CurrentStepOrder: int4FromPtr(currentStepOrder), UpdatedBy: uuidFromPtr(actorID)})
	if err != nil {
		return nil, s.logDBError(ctx, "update request status", err, tenantIDField(tenantID), stringField("request_id", id.String()), stringField("status", status))
	}
	return mapRequest(row), nil
}

func (s *Store) UpdateRequestDocumentPath(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, path string, signed bool, actorID *uuid.UUID) (*domain.Request, error) {
	row, err := s.getQueries(ctx).UpdateRequestDocumentPath(ctx, sqlc.UpdateRequestDocumentPathParams{DocumentPath: path, Signed: signed, UpdatedBy: uuidFromPtr(actorID), TenantID: tenantID, ID: id})
	if err != nil {
		return nil, s.logDBError(ctx, "update request document path", err, tenantIDField(tenantID), stringField("request_id", id.String()))
	}
	return mapRequest(row), nil
}

func (s *Store) CreateRequestStep(ctx context.Context, item *domain.RequestStep, actorID *uuid.UUID) (*domain.RequestStep, error) {
	row, err := s.getQueries(ctx).CreateRequestStep(ctx, sqlc.CreateRequestStepParams{TenantID: item.TenantID, RequestID: item.RequestID, WorkflowStepID: uuidFromPtr(item.WorkflowStepID), StepOrder: item.StepOrder, StepKey: item.StepKey, Name: item.Name, StepType: item.StepType, RoutingMode: item.RoutingMode, ActorKind: item.ActorKind, ActorValue: textFromPtr(item.ActorValue), AssignedUserID: uuidFromPtr(item.AssignedUserID), AssignedEmail: textFromPtr(item.AssignedEmail), Status: item.Status, ActionToken: textFromPtr(item.ActionToken), Metadata: jsonBytes(item.Metadata), CreatedBy: uuidFromPtr(actorID)})
	if err != nil {
		return nil, s.logDBError(ctx, "create request step", err, tenantIDField(item.TenantID), stringField("request_id", item.RequestID.String()))
	}
	return mapRequestStep(row), nil
}

func (s *Store) ListRequestSteps(ctx context.Context, tenantID uuid.UUID, requestID uuid.UUID) ([]*domain.RequestStep, error) {
	rows, err := s.getQueries(ctx).ListRequestSteps(ctx, sqlc.ListRequestStepsParams{TenantID: tenantID, RequestID: requestID})
	if err != nil {
		return nil, s.logDBError(ctx, "list request steps", err, tenantIDField(tenantID), stringField("request_id", requestID.String()))
	}
	return mapRequestSteps(rows), nil
}

func (s *Store) GetRequestStep(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*domain.RequestStep, error) {
	row, err := s.getQueries(ctx).GetRequestStep(ctx, sqlc.GetRequestStepParams{TenantID: tenantID, ID: id})
	if err != nil {
		return nil, s.logDBError(ctx, "get request step", err, tenantIDField(tenantID), stringField("request_step_id", id.String()))
	}
	return mapRequestStep(row), nil
}

func (s *Store) GetRequestStepByToken(ctx context.Context, token string) (*domain.RequestStep, error) {
	row, err := s.getQueries(ctx).GetRequestStepByToken(ctx, textFromPtr(&token))
	if err != nil {
		return nil, s.logDBError(ctx, "get request step by token", err)
	}
	return mapRequestStep(row), nil
}

func (s *Store) UpdateRequestStepStatus(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, status string, actorID *uuid.UUID, actorEmail *string, signatureName *string, signatureMethod *string, signatureHash *string, comments *string) (*domain.RequestStep, error) {
	row, err := s.getQueries(ctx).UpdateRequestStepStatus(ctx, sqlc.UpdateRequestStepStatusParams{TenantID: tenantID, ID: id, Status: status, ActedByUserID: uuidFromPtr(actorID), ActedByEmail: textFromPtr(actorEmail), SignatureName: textFromPtr(signatureName), SignatureMethod: textFromPtr(signatureMethod), SignatureHash: textFromPtr(signatureHash), Comments: textFromPtr(comments)})
	if err != nil {
		return nil, s.logDBError(ctx, "update request step status", err, tenantIDField(tenantID), stringField("request_step_id", id.String()), stringField("status", status))
	}
	return mapRequestStep(row), nil
}

func (s *Store) ActivateRequestStepsByOrder(ctx context.Context, tenantID uuid.UUID, requestID uuid.UUID, stepOrder int32, actorID *uuid.UUID) error {
	if err := s.getQueries(ctx).ActivateRequestStepsByOrder(ctx, sqlc.ActivateRequestStepsByOrderParams{TenantID: tenantID, RequestID: requestID, StepOrder: stepOrder, UpdatedBy: uuidFromPtr(actorID)}); err != nil {
		return s.logDBError(ctx, "activate request steps by order", err, tenantIDField(tenantID), stringField("request_id", requestID.String()))
	}
	return nil
}

func (s *Store) CreateArtifact(ctx context.Context, item *domain.Artifact, actorID *uuid.UUID) (*domain.Artifact, error) {
	row, err := s.getQueries(ctx).CreateArtifact(ctx, sqlc.CreateArtifactParams{TenantID: item.TenantID, RequestID: item.RequestID, ArtifactType: item.ArtifactType, FileName: item.FileName, ContentType: item.ContentType, StoragePath: item.StoragePath, ChecksumSha256: textFromPtr(item.ChecksumSHA256), SizeBytes: item.SizeBytes, Metadata: jsonBytes(item.Metadata), CreatedBy: uuidFromPtr(actorID)})
	if err != nil {
		return nil, s.logDBError(ctx, "create artifact", err, tenantIDField(item.TenantID), stringField("request_id", item.RequestID.String()))
	}
	return mapArtifact(row), nil
}

func (s *Store) ListArtifacts(ctx context.Context, tenantID uuid.UUID, requestID uuid.UUID) ([]*domain.Artifact, error) {
	rows, err := s.getQueries(ctx).ListArtifacts(ctx, sqlc.ListArtifactsParams{TenantID: tenantID, RequestID: requestID})
	if err != nil {
		return nil, s.logDBError(ctx, "list artifacts", err, tenantIDField(tenantID), stringField("request_id", requestID.String()))
	}
	return mapArtifacts(rows), nil
}

func (s *Store) CreateEvent(ctx context.Context, item *domain.Event, actorID *uuid.UUID) (*domain.Event, error) {
	row, err := s.getQueries(ctx).CreateEvent(ctx, sqlc.CreateEventParams{TenantID: item.TenantID, RequestID: uuidFromPtr(item.RequestID), RequestStepID: uuidFromPtr(item.RequestStepID), Action: item.Action, FromStatus: textFromPtr(item.FromStatus), ToStatus: textFromPtr(item.ToStatus), ActorUserID: uuidFromPtr(item.ActorUserID), ActorEmail: textFromPtr(item.ActorEmail), IpAddress: addrFromPtr(item.IPAddress), UserAgent: textFromPtr(item.UserAgent), Comments: textFromPtr(item.Comments), Metadata: jsonBytes(item.Metadata), CreatedBy: uuidFromPtr(actorID)})
	if err != nil {
		return nil, s.logDBError(ctx, "create event", err, tenantIDField(item.TenantID), stringField("action", item.Action))
	}
	return mapEvent(row), nil
}

func (s *Store) ListEvents(ctx context.Context, tenantID uuid.UUID, requestID *uuid.UUID) ([]*domain.Event, error) {
	rows, err := s.getQueries(ctx).ListEvents(ctx, sqlc.ListEventsParams{TenantID: tenantID, RequestID: uuidFromPtr(requestID)})
	if err != nil {
		return nil, s.logDBError(ctx, "list events", err, tenantIDField(tenantID))
	}
	return mapEvents(rows), nil
}
