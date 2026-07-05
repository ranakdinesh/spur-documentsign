package postgres

import (
	"encoding/json"
	"net/netip"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/ranakdinesh/spur-documentsign/adapters/postgres/sqlc"
	"github.com/ranakdinesh/spur-documentsign/core/domain"
)

func textFromPtr(value *string) pgtype.Text {
	if value == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *value, Valid: true}
}

func ptrFromText(value pgtype.Text) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}

func uuidFromPtr(value *uuid.UUID) pgtype.UUID {
	if value == nil || *value == uuid.Nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *value, Valid: true}
}

func ptrFromUUID(value pgtype.UUID) *uuid.UUID {
	if !value.Valid {
		return nil
	}
	id := uuid.UUID(value.Bytes)
	return &id
}

func int4FromPtr(value *int32) pgtype.Int4 {
	if value == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: *value, Valid: true}
}

func ptrFromInt4(value pgtype.Int4) *int32 {
	if !value.Valid {
		return nil
	}
	v := value.Int32
	return &v
}

func ptrFromTimestamptz(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}
	return &value.Time
}

func timestamptzFromPtr(value *time.Time) pgtype.Timestamptz {
	if value == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *value, Valid: true}
}

func timeFromTimestamptz(value pgtype.Timestamptz) time.Time {
	if !value.Valid {
		return time.Time{}
	}
	return value.Time
}

func jsonBytes(value json.RawMessage) []byte {
	if len(value) == 0 {
		return []byte(`{}`)
	}
	return []byte(value)
}

func ptrFromAddr(value *netip.Addr) *string {
	if value == nil {
		return nil
	}
	text := value.String()
	return &text
}

func addrFromPtr(value *string) *netip.Addr {
	if value == nil || *value == "" {
		return nil
	}
	if parsed, err := netip.ParseAddr(*value); err == nil {
		return &parsed
	}
	return nil
}

func mapStorage(row sqlc.DocumentSignStorageProviderSetting) *domain.StorageProviderSettings {
	return &domain.StorageProviderSettings{
		ID: row.ID, TenantID: row.TenantID, Provider: row.Provider, IsEnabled: row.IsEnabled, Bucket: row.Bucket,
		Region: ptrFromText(row.Region), Endpoint: ptrFromText(row.Endpoint), AccessKeyID: ptrFromText(row.AccessKeyID), SecretAccessKey: ptrFromText(row.SecretAccessKey),
		UseSSL: row.UseSsl, ForcePathStyle: row.ForcePathStyle, ObjectPrefix: ptrFromText(row.ObjectPrefix), PublicBaseURL: ptrFromText(row.PublicBaseUrl),
		MaxFileSizeBytes: row.MaxFileSizeBytes, AllowedContentTypes: row.AllowedContentTypes,
		LastTestStatus: ptrFromText(row.LastTestStatus), LastTestMessage: ptrFromText(row.LastTestMessage), LastTestedAt: ptrFromTimestamptz(row.LastTestedAt),
		Inactive: row.Inactive, CreatedAt: timeFromTimestamptz(row.CreatedAt), CreatedBy: ptrFromUUID(row.CreatedBy), UpdatedAt: timeFromTimestamptz(row.UpdatedAt), UpdatedBy: ptrFromUUID(row.UpdatedBy),
	}
}

func mapESignProviderSettings(row sqlc.DocumentSignESignProviderSetting) *domain.ESignProviderSettings {
	return &domain.ESignProviderSettings{
		ID: row.ID, TenantID: row.TenantID, Provider: row.Provider, DisplayName: row.DisplayName, IsEnabled: row.IsEnabled, Environment: row.Environment,
		BaseURL: ptrFromText(row.BaseUrl), ClientID: ptrFromText(row.ClientID), APIKey: ptrFromText(row.ApiKey), APISecret: ptrFromText(row.ApiSecret), WebhookSecret: ptrFromText(row.WebhookSecret), CallbackURL: ptrFromText(row.CallbackUrl),
		DefaultSignatureMode: row.DefaultSignatureMode, MaxRetryAttempts: row.MaxRetryAttempts, RetryBackoffSeconds: row.RetryBackoffSeconds, Metadata: row.Metadata,
		LastTestStatus: ptrFromText(row.LastTestStatus), LastTestMessage: ptrFromText(row.LastTestMessage), LastTestedAt: ptrFromTimestamptz(row.LastTestedAt),
		Inactive: row.Inactive, CreatedAt: timeFromTimestamptz(row.CreatedAt), CreatedBy: ptrFromUUID(row.CreatedBy), UpdatedAt: timeFromTimestamptz(row.UpdatedAt), UpdatedBy: ptrFromUUID(row.UpdatedBy),
	}
}

func mapESignProviderSettingsList(rows []sqlc.DocumentSignESignProviderSetting) []*domain.ESignProviderSettings {
	out := make([]*domain.ESignProviderSettings, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapESignProviderSettings(row))
	}
	return out
}

func mapProviderStepLink(row sqlc.DocumentSignESignProviderStepLink) *domain.ProviderStepLink {
	return &domain.ProviderStepLink{
		ID: row.ID, TenantID: row.TenantID, WorkflowStepID: row.WorkflowStepID, ProviderSettingsID: row.ProviderSettingsID,
		ProviderStepType: row.ProviderStepType, SignatureMode: row.SignatureMode, RequireSignedDocument: row.RequireSignedDocument, RequireAuditCertificate: row.RequireAuditCertificate,
		Metadata: row.Metadata, Inactive: row.Inactive, CreatedAt: timeFromTimestamptz(row.CreatedAt), CreatedBy: ptrFromUUID(row.CreatedBy), UpdatedAt: timeFromTimestamptz(row.UpdatedAt), UpdatedBy: ptrFromUUID(row.UpdatedBy),
	}
}

func mapProviderStepLinks(rows []sqlc.DocumentSignESignProviderStepLink) []*domain.ProviderStepLink {
	out := make([]*domain.ProviderStepLink, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapProviderStepLink(row))
	}
	return out
}

func mapProviderRequest(row sqlc.DocumentSignESignProviderRequest) *domain.ProviderRequest {
	return &domain.ProviderRequest{
		ID: row.ID, TenantID: row.TenantID, RequestID: row.RequestID, RequestStepID: row.RequestStepID, ProviderSettingsID: row.ProviderSettingsID,
		Provider: row.Provider, ProviderReference: row.ProviderReference, ProviderSignerReference: ptrFromText(row.ProviderSignerReference),
		Status: row.Status, ProviderStatus: ptrFromText(row.ProviderStatus), RedirectURL: ptrFromText(row.RedirectUrl), SignedArtifactID: ptrFromUUID(row.SignedArtifactID), AuditArtifactID: ptrFromUUID(row.AuditArtifactID),
		LastError: ptrFromText(row.LastError), RetryCount: row.RetryCount, NextRetryAt: ptrFromTimestamptz(row.NextRetryAt), CompletedAt: ptrFromTimestamptz(row.CompletedAt),
		Metadata: row.Metadata, Inactive: row.Inactive, CreatedAt: timeFromTimestamptz(row.CreatedAt), CreatedBy: ptrFromUUID(row.CreatedBy), UpdatedAt: timeFromTimestamptz(row.UpdatedAt), UpdatedBy: ptrFromUUID(row.UpdatedBy),
	}
}

func mapProviderRequests(rows []sqlc.DocumentSignESignProviderRequest) []*domain.ProviderRequest {
	out := make([]*domain.ProviderRequest, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapProviderRequest(row))
	}
	return out
}

func mapProviderWebhookEvent(row sqlc.DocumentSignESignProviderWebhookEvent) *domain.ProviderWebhookEvent {
	return &domain.ProviderWebhookEvent{
		ID: row.ID, TenantID: row.TenantID, ProviderSettingsID: ptrFromUUID(row.ProviderSettingsID), ProviderRequestID: ptrFromUUID(row.ProviderRequestID), RequestID: ptrFromUUID(row.RequestID), RequestStepID: ptrFromUUID(row.RequestStepID),
		Provider: row.Provider, ProviderReference: ptrFromText(row.ProviderReference), EventType: row.EventType, SignatureValid: row.SignatureValid, ReceivedSignature: ptrFromText(row.ReceivedSignature),
		Payload: row.Payload, ProcessedAt: ptrFromTimestamptz(row.ProcessedAt), ProcessingError: ptrFromText(row.ProcessingError), Inactive: row.Inactive,
		CreatedAt: timeFromTimestamptz(row.CreatedAt), CreatedBy: ptrFromUUID(row.CreatedBy), UpdatedAt: timeFromTimestamptz(row.UpdatedAt), UpdatedBy: ptrFromUUID(row.UpdatedBy),
	}
}

func mapProviderWebhookEvents(rows []sqlc.DocumentSignESignProviderWebhookEvent) []*domain.ProviderWebhookEvent {
	out := make([]*domain.ProviderWebhookEvent, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapProviderWebhookEvent(row))
	}
	return out
}

func mapTemplate(row sqlc.DocumentSignTemplate) *domain.Template {
	return &domain.Template{ID: row.ID, TenantID: row.TenantID, Code: row.Code, Name: row.Name, Description: ptrFromText(row.Description), DocumentType: row.DocumentType, Subject: ptrFromText(row.Subject), BodyHTML: ptrFromText(row.BodyHtml), DefaultWorkflowID: ptrFromUUID(row.DefaultWorkflowID), Metadata: row.Metadata, IsActive: row.IsActive, Inactive: row.Inactive, CreatedAt: timeFromTimestamptz(row.CreatedAt), CreatedBy: ptrFromUUID(row.CreatedBy), UpdatedAt: timeFromTimestamptz(row.UpdatedAt), UpdatedBy: ptrFromUUID(row.UpdatedBy)}
}

func mapTemplates(rows []sqlc.DocumentSignTemplate) []*domain.Template {
	out := make([]*domain.Template, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapTemplate(row))
	}
	return out
}

func mapWorkflow(row sqlc.DocumentSignWorkflowDefinition) *domain.WorkflowDefinition {
	return &domain.WorkflowDefinition{ID: row.ID, TenantID: row.TenantID, Code: row.Code, Name: row.Name, Description: ptrFromText(row.Description), DocumentType: ptrFromText(row.DocumentType), InitiatorKind: row.InitiatorKind, InitiatorValue: ptrFromText(row.InitiatorValue), IsDefault: row.IsDefault, IsActive: row.IsActive, Metadata: row.Metadata, Inactive: row.Inactive, CreatedAt: timeFromTimestamptz(row.CreatedAt), CreatedBy: ptrFromUUID(row.CreatedBy), UpdatedAt: timeFromTimestamptz(row.UpdatedAt), UpdatedBy: ptrFromUUID(row.UpdatedBy)}
}

func mapWorkflows(rows []sqlc.DocumentSignWorkflowDefinition) []*domain.WorkflowDefinition {
	out := make([]*domain.WorkflowDefinition, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapWorkflow(row))
	}
	return out
}

func mapWorkflowStep(row sqlc.DocumentSignWorkflowStep) *domain.WorkflowStep {
	return &domain.WorkflowStep{ID: row.ID, TenantID: row.TenantID, WorkflowID: row.WorkflowID, StepOrder: row.StepOrder, StepKey: row.StepKey, Name: row.Name, StepType: row.StepType, RoutingMode: row.RoutingMode, ActorKind: row.ActorKind, ActorValue: ptrFromText(row.ActorValue), Required: row.Required, AllowDelegate: row.AllowDelegate, ReminderAfterHours: row.ReminderAfterHours, EscalationAfterHours: row.EscalationAfterHours, Metadata: row.Metadata, Inactive: row.Inactive, CreatedAt: timeFromTimestamptz(row.CreatedAt), CreatedBy: ptrFromUUID(row.CreatedBy), UpdatedAt: timeFromTimestamptz(row.UpdatedAt), UpdatedBy: ptrFromUUID(row.UpdatedBy)}
}

func mapWorkflowSteps(rows []sqlc.DocumentSignWorkflowStep) []*domain.WorkflowStep {
	out := make([]*domain.WorkflowStep, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapWorkflowStep(row))
	}
	return out
}

func mapRequest(row sqlc.DocumentSignRequest) *domain.Request {
	return &domain.Request{ID: row.ID, TenantID: row.TenantID, TemplateID: ptrFromUUID(row.TemplateID), WorkflowID: row.WorkflowID, Title: row.Title, Status: row.Status, CurrentStepOrder: ptrFromInt4(row.CurrentStepOrder), SourceModule: ptrFromText(row.SourceModule), SourceEntityType: ptrFromText(row.SourceEntityType), SourceEntityID: ptrFromUUID(row.SourceEntityID), RequesterUserID: ptrFromUUID(row.RequesterUserID), RequesterEmail: ptrFromText(row.RequesterEmail), DocumentPath: ptrFromText(row.DocumentPath), SignedDocumentPath: ptrFromText(row.SignedDocumentPath), CompletedAt: ptrFromTimestamptz(row.CompletedAt), RecalledAt: ptrFromTimestamptz(row.RecalledAt), RejectedAt: ptrFromTimestamptz(row.RejectedAt), Metadata: row.Metadata, Inactive: row.Inactive, CreatedAt: timeFromTimestamptz(row.CreatedAt), CreatedBy: ptrFromUUID(row.CreatedBy), UpdatedAt: timeFromTimestamptz(row.UpdatedAt), UpdatedBy: ptrFromUUID(row.UpdatedBy)}
}

func mapRequests(rows []sqlc.DocumentSignRequest) []*domain.Request {
	out := make([]*domain.Request, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapRequest(row))
	}
	return out
}

func mapRequestStep(row sqlc.DocumentSignRequestStep) *domain.RequestStep {
	return &domain.RequestStep{ID: row.ID, TenantID: row.TenantID, RequestID: row.RequestID, WorkflowStepID: ptrFromUUID(row.WorkflowStepID), StepOrder: row.StepOrder, StepKey: row.StepKey, Name: row.Name, StepType: row.StepType, RoutingMode: row.RoutingMode, ActorKind: row.ActorKind, ActorValue: ptrFromText(row.ActorValue), AssignedUserID: ptrFromUUID(row.AssignedUserID), AssignedEmail: ptrFromText(row.AssignedEmail), Status: row.Status, ActionToken: ptrFromText(row.ActionToken), ActedByUserID: ptrFromUUID(row.ActedByUserID), ActedByEmail: ptrFromText(row.ActedByEmail), ActedAt: ptrFromTimestamptz(row.ActedAt), SignatureName: ptrFromText(row.SignatureName), SignatureMethod: ptrFromText(row.SignatureMethod), SignatureHash: ptrFromText(row.SignatureHash), Comments: ptrFromText(row.Comments), Metadata: row.Metadata, Inactive: row.Inactive, CreatedAt: timeFromTimestamptz(row.CreatedAt), CreatedBy: ptrFromUUID(row.CreatedBy), UpdatedAt: timeFromTimestamptz(row.UpdatedAt), UpdatedBy: ptrFromUUID(row.UpdatedBy)}
}

func mapRequestSteps(rows []sqlc.DocumentSignRequestStep) []*domain.RequestStep {
	out := make([]*domain.RequestStep, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapRequestStep(row))
	}
	return out
}

func mapArtifact(row sqlc.DocumentSignArtifact) *domain.Artifact {
	return &domain.Artifact{ID: row.ID, TenantID: row.TenantID, RequestID: row.RequestID, ArtifactType: row.ArtifactType, FileName: row.FileName, ContentType: row.ContentType, StoragePath: row.StoragePath, ChecksumSHA256: ptrFromText(row.ChecksumSha256), SizeBytes: row.SizeBytes, Metadata: row.Metadata, Inactive: row.Inactive, CreatedAt: timeFromTimestamptz(row.CreatedAt), CreatedBy: ptrFromUUID(row.CreatedBy), UpdatedAt: timeFromTimestamptz(row.UpdatedAt), UpdatedBy: ptrFromUUID(row.UpdatedBy)}
}

func mapArtifacts(rows []sqlc.DocumentSignArtifact) []*domain.Artifact {
	out := make([]*domain.Artifact, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapArtifact(row))
	}
	return out
}

func mapEvent(row sqlc.DocumentSignEvent) *domain.Event {
	return &domain.Event{ID: row.ID, TenantID: row.TenantID, RequestID: ptrFromUUID(row.RequestID), RequestStepID: ptrFromUUID(row.RequestStepID), Action: row.Action, FromStatus: ptrFromText(row.FromStatus), ToStatus: ptrFromText(row.ToStatus), ActorUserID: ptrFromUUID(row.ActorUserID), ActorEmail: ptrFromText(row.ActorEmail), IPAddress: ptrFromAddr(row.IpAddress), UserAgent: ptrFromText(row.UserAgent), Comments: ptrFromText(row.Comments), Metadata: row.Metadata, Inactive: row.Inactive, CreatedAt: timeFromTimestamptz(row.CreatedAt), CreatedBy: ptrFromUUID(row.CreatedBy), UpdatedAt: timeFromTimestamptz(row.UpdatedAt), UpdatedBy: ptrFromUUID(row.UpdatedBy)}
}

func mapEvents(rows []sqlc.DocumentSignEvent) []*domain.Event {
	out := make([]*domain.Event, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapEvent(row))
	}
	return out
}
