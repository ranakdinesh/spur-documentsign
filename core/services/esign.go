package services

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ranakdinesh/spur-documentsign/core/domain"
	"github.com/ranakdinesh/spur-documentsign/core/ports"
)

func (s *DocumentSignService) UpsertESignProviderSettings(ctx context.Context, cmd ports.ESignProviderSettingsCommand) (*domain.ESignProviderSettings, error) {
	item, err := esignProviderSettingsFromCommand(cmd)
	if err != nil {
		return nil, s.fail("validate e-sign provider settings", err, cmd.TenantID)
	}
	return s.repo.UpsertESignProviderSettings(ctx, item, cmd.ActorID)
}

func (s *DocumentSignService) ListESignProviderSettings(ctx context.Context, tenantID uuid.UUID) ([]*domain.ESignProviderSettings, error) {
	if tenantID == uuid.Nil {
		return nil, s.fail("validate tenant", domain.ErrInvalidTenantID, tenantID)
	}
	return s.repo.ListESignProviderSettings(ctx, tenantID)
}

func (s *DocumentSignService) TestESignProviderSettings(ctx context.Context, tenantID uuid.UUID, provider string, actorID *uuid.UUID) (*domain.ESignProviderSettings, error) {
	cleanProvider, err := domain.ValidateESignProvider(provider)
	if err != nil {
		return nil, s.fail("validate e-sign provider", err, tenantID)
	}
	settings, err := s.repo.GetESignProviderSettingsByProvider(ctx, tenantID, cleanProvider)
	if err != nil {
		return nil, err
	}
	status := "ok"
	var message *string
	if adapter := s.providerAdapter(cleanProvider); adapter == nil {
		status = "failed"
		msg := domain.ErrESignProviderMissing.Error()
		message = &msg
	} else if err := adapter.Test(ctx, settings); err != nil {
		status = "failed"
		msg := err.Error()
		message = &msg
	}
	updated, err := s.repo.UpdateESignProviderTestResult(ctx, tenantID, settings.ID, status, message, actorID)
	if err != nil {
		return nil, err
	}
	if status != "ok" {
		return updated, errors.New(*message)
	}
	return updated, nil
}

func (s *DocumentSignService) UpsertESignProviderStepLink(ctx context.Context, cmd ports.ProviderStepLinkCommand) (*domain.ProviderStepLink, error) {
	link, err := providerStepLinkFromCommand(cmd)
	if err != nil {
		return nil, s.fail("validate e-sign provider step link", err, cmd.TenantID)
	}
	if _, err := s.repo.GetESignProviderSettings(ctx, cmd.TenantID, cmd.ProviderSettingsID); err != nil {
		return nil, err
	}
	return s.repo.UpsertESignProviderStepLink(ctx, link, cmd.ActorID)
}

func (s *DocumentSignService) ListESignProviderStepLinks(ctx context.Context, tenantID uuid.UUID, workflowStepID *uuid.UUID) ([]*domain.ProviderStepLink, error) {
	if tenantID == uuid.Nil {
		return nil, s.fail("validate tenant", domain.ErrInvalidTenantID, tenantID)
	}
	return s.repo.ListESignProviderStepLinks(ctx, tenantID, workflowStepID)
}

func (s *DocumentSignService) StartESignProviderStep(ctx context.Context, cmd ports.ProviderStepStartCommand) (*domain.ProviderRequest, error) {
	request, err := s.repo.GetRequest(ctx, cmd.TenantID, cmd.RequestID)
	if err != nil {
		return nil, err
	}
	if domain.TerminalRequest(request.Status) {
		return nil, s.fail("validate provider step start", domain.ErrRequestTerminal, cmd.TenantID)
	}
	step, err := s.repo.GetRequestStep(ctx, cmd.TenantID, cmd.StepID)
	if err != nil {
		return nil, err
	}
	if step.RequestID != cmd.RequestID || step.Status != domain.StepStatusPending || step.StepType != domain.StepTypeSignature || step.WorkflowStepID == nil {
		return nil, s.fail("validate provider step start", domain.ErrStepNotActionable, cmd.TenantID)
	}
	link, err := s.repo.GetESignProviderStepLinkByWorkflowStep(ctx, cmd.TenantID, *step.WorkflowStepID)
	if err != nil {
		return nil, err
	}
	settings, err := s.repo.GetESignProviderSettings(ctx, cmd.TenantID, link.ProviderSettingsID)
	if err != nil {
		return nil, err
	}
	if !settings.IsEnabled {
		return nil, s.fail("validate provider step start", domain.ErrESignProviderDisabled, cmd.TenantID)
	}
	adapter := s.providerAdapter(settings.Provider)
	if adapter == nil {
		return nil, s.fail("provider adapter lookup", domain.ErrESignProviderMissing, cmd.TenantID)
	}
	result, err := adapter.Start(ctx, settings, request, step, link)
	if err != nil {
		return nil, s.fail("start e-sign provider step", err, cmd.TenantID)
	}
	status, err := domain.ValidateProviderStatus(result.Status)
	if err != nil {
		return nil, s.fail("validate provider start result", err, cmd.TenantID)
	}
	metadata, err := domain.NormalizeMetadata(result.Metadata)
	if err != nil {
		return nil, s.fail("validate provider start metadata", err, cmd.TenantID)
	}
	item, err := s.repo.CreateESignProviderRequest(ctx, &domain.ProviderRequest{
		TenantID:                cmd.TenantID,
		RequestID:               cmd.RequestID,
		RequestStepID:           cmd.StepID,
		ProviderSettingsID:      settings.ID,
		Provider:                settings.Provider,
		ProviderReference:       strings.TrimSpace(result.ProviderReference),
		ProviderSignerReference: domain.CleanString(result.ProviderSignerReference),
		Status:                  status,
		ProviderStatus:          domain.CleanString(result.ProviderStatus),
		RedirectURL:             domain.CleanString(result.RedirectURL),
		Metadata:                metadata,
	}, cmd.ActorID)
	if err != nil {
		return nil, err
	}
	_ = s.createEvent(ctx, cmd.TenantID, &cmd.RequestID, &cmd.StepID, "provider.started", nil, &status, cmd.ActorID, nil, nil, nil, nil)
	return item, nil
}

func (s *DocumentSignService) SyncESignProviderWebhook(ctx context.Context, cmd ports.ProviderWebhookCommand) (*domain.ProviderWebhookEvent, error) {
	provider, err := domain.ValidateESignProvider(cmd.Provider)
	if err != nil {
		return nil, s.fail("validate provider webhook", err, uuid.Nil)
	}
	adapter := s.providerAdapter(provider)
	if adapter == nil {
		return nil, s.fail("provider adapter lookup", domain.ErrESignProviderMissing, uuid.Nil)
	}
	parsed, err := adapter.ParseWebhook(ctx, &domain.ESignProviderSettings{Provider: provider}, cmd.Payload)
	if err != nil || strings.TrimSpace(parsed.ProviderReference) == "" {
		return nil, s.fail("parse provider webhook", domain.ErrInvalidProviderWebhook, uuid.Nil)
	}
	var out *domain.ProviderWebhookEvent
	runErr := s.repo.RunAsSystem(ctx, func(txCtx context.Context) error {
		providerRequest, err := s.repo.GetESignProviderRequestByReference(txCtx, provider, strings.TrimSpace(parsed.ProviderReference))
		if err != nil {
			return err
		}
		settings, err := s.repo.GetESignProviderSettings(txCtx, providerRequest.TenantID, providerRequest.ProviderSettingsID)
		if err != nil {
			return err
		}
		signatureValid := true
		var processingError *string
		if err := adapter.VerifyWebhook(txCtx, settings, cmd.Payload, cmd.Signature); err != nil {
			signatureValid = false
			msg := err.Error()
			processingError = &msg
		}
		now := time.Now().UTC()
		event, err := s.repo.CreateESignProviderWebhookEvent(txCtx, &domain.ProviderWebhookEvent{
			TenantID:           providerRequest.TenantID,
			ProviderSettingsID: &settings.ID,
			ProviderRequestID:  &providerRequest.ID,
			RequestID:          &providerRequest.RequestID,
			RequestStepID:      &providerRequest.RequestStepID,
			Provider:           provider,
			ProviderReference:  &providerRequest.ProviderReference,
			EventType:          parsed.EventType,
			SignatureValid:     signatureValid,
			ReceivedSignature:  domain.CleanString(&cmd.Signature),
			Payload:            json.RawMessage(cmd.Payload),
			ProcessedAt:        &now,
			ProcessingError:    processingError,
		}, cmd.ActorID)
		if err != nil {
			return err
		}
		out = event
		if !signatureValid {
			return domain.ErrProviderSignatureInvalid
		}
		status, err := domain.ValidateProviderStatus(parsed.Status)
		if err != nil {
			return err
		}
		providerRequest.ProviderSignerReference = domain.CleanString(parsed.ProviderSignerReference)
		providerRequest.Status = status
		providerRequest.ProviderStatus = domain.CleanString(parsed.ProviderStatus)
		providerRequest.RedirectURL = domain.CleanString(parsed.RedirectURL)
		providerRequest.LastError = domain.CleanString(parsed.LastError)
		providerRequest.Metadata = mergeProviderMetadata(providerRequest.Metadata, parsed)
		if status == domain.ProviderStatusFailed && providerRequest.RetryCount < settings.MaxRetryAttempts {
			providerRequest.RetryCount++
			next := now.Add(time.Duration(settings.RetryBackoffSeconds) * time.Second)
			providerRequest.NextRetryAt = &next
		}
		if _, err := s.repo.UpdateESignProviderRequestStatus(txCtx, providerRequest, cmd.ActorID); err != nil {
			return err
		}
		_ = s.createEvent(txCtx, providerRequest.TenantID, &providerRequest.RequestID, &providerRequest.RequestStepID, "provider."+status, nil, &status, cmd.ActorID, nil, cmd.IPAddress, cmd.UserAgent, parsed.LastError)
		if status == domain.ProviderStatusCompleted {
			step, err := s.repo.GetRequestStep(txCtx, providerRequest.TenantID, providerRequest.RequestStepID)
			if err != nil {
				return err
			}
			if step.Status == domain.StepStatusPending {
				signatureName := fmt.Sprintf("%s verified signer", strings.TrimSpace(settings.DisplayName))
				signatureMethod := "provider:" + provider
				_, err = s.ActOnStep(txCtx, ports.StepActionCommand{TenantID: providerRequest.TenantID, RequestID: providerRequest.RequestID, StepID: providerRequest.RequestStepID, Action: domain.ActionSign, ActorID: cmd.ActorID, ActorEmail: nil, SignatureName: &signatureName, SignatureMethod: &signatureMethod, IPAddress: cmd.IPAddress, UserAgent: cmd.UserAgent})
				return err
			}
		}
		return nil
	})
	if runErr != nil {
		if out != nil {
			return out, runErr
		}
		return nil, runErr
	}
	return out, nil
}

func esignProviderSettingsFromCommand(cmd ports.ESignProviderSettingsCommand) (*domain.ESignProviderSettings, error) {
	provider, err := domain.ValidateESignProvider(cmd.Provider)
	if err != nil {
		return nil, err
	}
	environment, err := domain.ValidateESignEnvironment(cmd.Environment)
	if err != nil {
		return nil, err
	}
	signatureMode, err := domain.ValidateSignatureMode(cmd.DefaultSignatureMode)
	if err != nil {
		return nil, err
	}
	metadata, err := domain.NormalizeMetadata(cmd.Metadata)
	if err != nil {
		return nil, err
	}
	displayName := strings.TrimSpace(cmd.DisplayName)
	if cmd.TenantID == uuid.Nil || displayName == "" {
		return nil, domain.ErrInvalidESignProvider
	}
	maxRetries := cmd.MaxRetryAttempts
	if maxRetries <= 0 {
		maxRetries = 5
	}
	backoff := cmd.RetryBackoffSeconds
	if backoff <= 0 {
		backoff = 300
	}
	return &domain.ESignProviderSettings{TenantID: cmd.TenantID, Provider: provider, DisplayName: displayName, IsEnabled: cmd.IsEnabled, Environment: environment, BaseURL: domain.CleanString(cmd.BaseURL), ClientID: domain.CleanString(cmd.ClientID), APIKey: domain.CleanString(cmd.APIKey), APISecret: domain.CleanString(cmd.APISecret), WebhookSecret: domain.CleanString(cmd.WebhookSecret), CallbackURL: domain.CleanString(cmd.CallbackURL), DefaultSignatureMode: signatureMode, MaxRetryAttempts: maxRetries, RetryBackoffSeconds: backoff, Metadata: metadata}, nil
}

func providerStepLinkFromCommand(cmd ports.ProviderStepLinkCommand) (*domain.ProviderStepLink, error) {
	stepType, err := domain.ValidateProviderStepType(cmd.ProviderStepType)
	if err != nil {
		return nil, err
	}
	signatureMode, err := domain.ValidateSignatureMode(cmd.SignatureMode)
	if err != nil {
		return nil, err
	}
	metadata, err := domain.NormalizeMetadata(cmd.Metadata)
	if err != nil {
		return nil, err
	}
	if cmd.TenantID == uuid.Nil || cmd.WorkflowStepID == uuid.Nil || cmd.ProviderSettingsID == uuid.Nil {
		return nil, domain.ErrInvalidProviderStep
	}
	return &domain.ProviderStepLink{TenantID: cmd.TenantID, WorkflowStepID: cmd.WorkflowStepID, ProviderSettingsID: cmd.ProviderSettingsID, ProviderStepType: stepType, SignatureMode: signatureMode, RequireSignedDocument: cmd.RequireSignedDocument, RequireAuditCertificate: cmd.RequireAuditCertificate, Metadata: metadata}, nil
}

func (s *DocumentSignService) providerAdapter(provider string) ports.ESignProviderAdapter {
	if s == nil || s.esignAdapters == nil {
		return nil
	}
	return s.esignAdapters[strings.ToLower(strings.TrimSpace(provider))]
}

func defaultESignAdapters() map[string]ports.ESignProviderAdapter {
	out := map[string]ports.ESignProviderAdapter{}
	for _, provider := range []string{domain.ESignProviderDigio, domain.ESignProviderLeegality, domain.ESignProviderDSC, domain.ESignProviderAadhaar, domain.ESignProviderCustom} {
		out[provider] = genericESignAdapter{provider: provider}
	}
	return out
}

type genericESignAdapter struct {
	provider string
}

func (a genericESignAdapter) Provider() string {
	return a.provider
}

func (a genericESignAdapter) Test(_ context.Context, settings *domain.ESignProviderSettings) error {
	if settings == nil || settings.Provider == "" {
		return domain.ErrInvalidESignProvider
	}
	return nil
}

func (a genericESignAdapter) Start(_ context.Context, settings *domain.ESignProviderSettings, request *domain.Request, step *domain.RequestStep, link *domain.ProviderStepLink) (*ports.ProviderStartResult, error) {
	if settings == nil || request == nil || step == nil || link == nil {
		return nil, domain.ErrInvalidProviderRequest
	}
	reference := fmt.Sprintf("setika-%s", step.ID.String())
	metadata := map[string]any{
		"provider":                  settings.Provider,
		"environment":               settings.Environment,
		"request_id":                request.ID.String(),
		"request_step_id":           step.ID.String(),
		"signature_mode":            link.SignatureMode,
		"require_signed_document":   link.RequireSignedDocument,
		"require_audit_certificate": link.RequireAuditCertificate,
	}
	if settings.CallbackURL != nil {
		metadata["callback_url"] = *settings.CallbackURL
	}
	data, _ := json.Marshal(metadata)
	return &ports.ProviderStartResult{ProviderReference: reference, Status: domain.ProviderStatusSent, ProviderStatus: stringPtr("initiated"), RedirectURL: settings.CallbackURL, Metadata: data}, nil
}

func (a genericESignAdapter) VerifyWebhook(_ context.Context, settings *domain.ESignProviderSettings, payload []byte, signature string) error {
	if settings == nil || settings.WebhookSecret == nil || strings.TrimSpace(*settings.WebhookSecret) == "" {
		return nil
	}
	cleanSignature := strings.TrimSpace(signature)
	if cleanSignature == "" {
		return domain.ErrProviderSignatureInvalid
	}
	if strings.HasPrefix(cleanSignature, "sha256=") {
		cleanSignature = strings.TrimPrefix(cleanSignature, "sha256=")
	}
	mac := hmac.New(sha256.New, []byte(strings.TrimSpace(*settings.WebhookSecret)))
	mac.Write(payload)
	expected := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(strings.ToLower(cleanSignature)), []byte(expected)) {
		return domain.ErrProviderSignatureInvalid
	}
	return nil
}

func (a genericESignAdapter) ParseWebhook(_ context.Context, _ *domain.ESignProviderSettings, payload []byte) (*ports.ProviderWebhookResult, error) {
	var raw map[string]any
	if err := json.Unmarshal(payload, &raw); err != nil {
		return nil, err
	}
	reference := firstString(raw, "provider_reference", "reference", "document_id", "agreement_id", "request_id")
	status := normalizeProviderStatus(firstString(raw, "status", "provider_status", "event"))
	eventType := firstString(raw, "event_type", "event", "type")
	if eventType == "" {
		eventType = status
	}
	metadata, _ := json.Marshal(raw)
	return &ports.ProviderWebhookResult{
		ProviderReference:       reference,
		ProviderSignerReference: cleanPtr(firstString(raw, "provider_signer_reference", "signer_reference", "signer_id")),
		Status:                  status,
		ProviderStatus:          cleanPtr(firstString(raw, "provider_status", "raw_status")),
		EventType:               eventType,
		RedirectURL:             cleanPtr(firstString(raw, "redirect_url", "signing_url")),
		SignedDocumentURL:       cleanPtr(firstString(raw, "signed_document_url", "signed_file_url", "signed_url")),
		AuditCertificateURL:     cleanPtr(firstString(raw, "audit_certificate_url", "audit_trail_url", "certificate_url")),
		LastError:               cleanPtr(firstString(raw, "last_error", "error", "error_message")),
		Metadata:                metadata,
	}, nil
}

func mergeProviderMetadata(existing json.RawMessage, result *ports.ProviderWebhookResult) json.RawMessage {
	out := map[string]any{}
	_ = json.Unmarshal(existing, &out)
	if result == nil {
		data, _ := json.Marshal(out)
		return data
	}
	if result.SignedDocumentURL != nil {
		out["signed_document_url"] = *result.SignedDocumentURL
	}
	if result.AuditCertificateURL != nil {
		out["audit_certificate_url"] = *result.AuditCertificateURL
	}
	if len(result.Metadata) > 0 {
		var raw map[string]any
		if json.Unmarshal(result.Metadata, &raw) == nil {
			out["last_webhook_payload"] = raw
		}
	}
	data, _ := json.Marshal(out)
	return data
}

func normalizeProviderStatus(value string) string {
	clean := strings.ToLower(strings.TrimSpace(value))
	switch clean {
	case "complete", "completed", "signed", "success", "successful", "done":
		return domain.ProviderStatusCompleted
	case "fail", "failed", "failure", "error", "declined":
		return domain.ProviderStatusFailed
	case "cancelled", "canceled":
		return domain.ProviderStatusCancelled
	case "expired", "timeout":
		return domain.ProviderStatusExpired
	case "delivered":
		return domain.ProviderStatusDelivered
	case "viewed", "opened":
		return domain.ProviderStatusViewed
	case "sent", "initiated", "created":
		if clean == "created" {
			return domain.ProviderStatusCreated
		}
		return domain.ProviderStatusSent
	default:
		return domain.ProviderStatusSent
	}
}

func firstString(raw map[string]any, keys ...string) string {
	for _, key := range keys {
		value, ok := raw[key]
		if !ok || value == nil {
			continue
		}
		switch typed := value.(type) {
		case string:
			if clean := strings.TrimSpace(typed); clean != "" {
				return clean
			}
		case float64:
			return fmt.Sprintf("%.0f", typed)
		}
	}
	return ""
}

func cleanPtr(value string) *string {
	clean := strings.TrimSpace(value)
	if clean == "" {
		return nil
	}
	return &clean
}

func stringPtr(value string) *string {
	return &value
}
