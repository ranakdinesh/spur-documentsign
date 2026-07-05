package services

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ranakdinesh/spur-documentsign/core/domain"
	"github.com/ranakdinesh/spur-documentsign/core/ports"
	"github.com/ranakdinesh/spur-documentsign/internal/logging"
	"github.com/rs/zerolog"
)

type DocumentSignService struct {
	repo          ports.Repository
	storage       ports.DocumentStorage
	objects       ports.ObjectStorage
	esignAdapters map[string]ports.ESignProviderAdapter
	log           *zerolog.Logger
}

type Option func(*DocumentSignService)

func WithDocumentStorage(storage ports.DocumentStorage) Option {
	return func(s *DocumentSignService) {
		s.storage = storage
	}
}

func WithObjectStorage(storage ports.ObjectStorage) Option {
	return func(s *DocumentSignService) {
		s.objects = storage
	}
}

func WithESignProviderAdapter(adapter ports.ESignProviderAdapter) Option {
	return func(s *DocumentSignService) {
		if adapter == nil {
			return
		}
		provider := strings.ToLower(strings.TrimSpace(adapter.Provider()))
		if provider == "" {
			return
		}
		if s.esignAdapters == nil {
			s.esignAdapters = map[string]ports.ESignProviderAdapter{}
		}
		s.esignAdapters[provider] = adapter
	}
}

func NewDocumentSignService(repo ports.Repository, log *zerolog.Logger, opts ...Option) *DocumentSignService {
	svc := &DocumentSignService{repo: repo, esignAdapters: defaultESignAdapters(), log: logging.Component(log, "document_sign_service")}
	for _, opt := range opts {
		if opt != nil {
			opt(svc)
		}
	}
	return svc
}

func (s *DocumentSignService) UpsertStorageProviderSettings(ctx context.Context, cmd ports.StorageProviderSettingsCommand) (*domain.StorageProviderSettings, error) {
	provider, err := domain.ValidateStorageProvider(cmd.Provider)
	if err != nil {
		return nil, s.fail("validate storage provider settings", err, cmd.TenantID)
	}
	if cmd.TenantID == uuid.Nil || strings.TrimSpace(cmd.Bucket) == "" {
		return nil, s.fail("validate storage provider settings", domain.ErrInvalidStorageSettings, cmd.TenantID)
	}
	item := &domain.StorageProviderSettings{
		TenantID:            cmd.TenantID,
		Provider:            provider,
		IsEnabled:           cmd.IsEnabled,
		Bucket:              strings.TrimSpace(cmd.Bucket),
		Region:              domain.CleanString(cmd.Region),
		Endpoint:            domain.CleanString(cmd.Endpoint),
		AccessKeyID:         domain.CleanString(cmd.AccessKeyID),
		SecretAccessKey:     domain.CleanString(cmd.SecretAccessKey),
		UseSSL:              cmd.UseSSL,
		ForcePathStyle:      cmd.ForcePathStyle,
		ObjectPrefix:        domain.CleanString(cmd.ObjectPrefix),
		PublicBaseURL:       domain.CleanString(cmd.PublicBaseURL),
		MaxFileSizeBytes:    cmd.MaxFileSizeBytes,
		AllowedContentTypes: strings.TrimSpace(cmd.AllowedContentTypes),
	}
	if item.MaxFileSizeBytes <= 0 {
		item.MaxFileSizeBytes = 26214400
	}
	if item.AllowedContentTypes == "" {
		item.AllowedContentTypes = "application/pdf,image/png,image/jpeg,application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	}
	return s.repo.UpsertStorageProviderSettings(ctx, item, cmd.ActorID)
}

func (s *DocumentSignService) GetStorageProviderSettings(ctx context.Context, tenantID uuid.UUID) (*domain.StorageProviderSettings, error) {
	if tenantID == uuid.Nil {
		return nil, s.fail("validate tenant", domain.ErrInvalidTenantID, tenantID)
	}
	return s.repo.GetStorageProviderSettings(ctx, tenantID)
}

func (s *DocumentSignService) TestStorageProviderSettings(ctx context.Context, tenantID uuid.UUID, actorID *uuid.UUID) (*domain.StorageProviderSettings, error) {
	settings, err := s.GetStorageProviderSettings(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	if s.objects == nil {
		return nil, s.fail("test storage provider settings", domain.ErrStorageProviderMissing, tenantID)
	}
	status := "ok"
	var message *string
	if err := s.objects.TestStorage(ctx, settings); err != nil {
		status = "failed"
		msg := err.Error()
		message = &msg
	}
	updated, err := s.repo.UpdateStorageProviderTestResult(ctx, tenantID, settings.ID, status, message, actorID)
	if err != nil {
		return nil, err
	}
	if status != "ok" {
		return updated, errors.New(*message)
	}
	return updated, nil
}

func (s *DocumentSignService) CreateTemplate(ctx context.Context, cmd ports.TemplateCommand) (*domain.Template, error) {
	item, err := templateFromCommand(cmd)
	if err != nil {
		return nil, s.fail("validate template", err, cmd.TenantID)
	}
	return s.repo.CreateTemplate(ctx, item, cmd.ActorID)
}

func (s *DocumentSignService) ListTemplates(ctx context.Context, tenantID uuid.UUID, documentType *string, search *string) ([]*domain.Template, error) {
	if tenantID == uuid.Nil {
		return nil, s.fail("validate tenant", domain.ErrInvalidTenantID, tenantID)
	}
	return s.repo.ListTemplates(ctx, tenantID, domain.CleanString(documentType), domain.CleanString(search))
}

func (s *DocumentSignService) UpdateTemplate(ctx context.Context, cmd ports.TemplateCommand) (*domain.Template, error) {
	item, err := templateFromCommand(cmd)
	if err != nil || cmd.ID == uuid.Nil {
		return nil, s.fail("validate template", domain.ErrInvalidTemplate, cmd.TenantID)
	}
	item.ID = cmd.ID
	return s.repo.UpdateTemplate(ctx, item, cmd.ActorID)
}

func (s *DocumentSignService) CreateWorkflow(ctx context.Context, cmd ports.WorkflowCommand) (*domain.WorkflowDefinition, error) {
	item, steps, err := workflowFromCommand(cmd)
	if err != nil {
		return nil, s.fail("validate workflow", err, cmd.TenantID)
	}
	created, err := s.repo.CreateWorkflow(ctx, item, cmd.ActorID)
	if err != nil {
		return nil, err
	}
	created.Steps, err = s.repo.ReplaceWorkflowSteps(ctx, created.TenantID, created.ID, stepsForWorkflow(created, steps), cmd.ActorID)
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (s *DocumentSignService) ListWorkflows(ctx context.Context, tenantID uuid.UUID, documentType *string, search *string) ([]*domain.WorkflowDefinition, error) {
	if tenantID == uuid.Nil {
		return nil, s.fail("validate tenant", domain.ErrInvalidTenantID, tenantID)
	}
	return s.repo.ListWorkflows(ctx, tenantID, domain.CleanString(documentType), domain.CleanString(search))
}

func (s *DocumentSignService) GetWorkflow(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*domain.WorkflowDefinition, error) {
	if tenantID == uuid.Nil || id == uuid.Nil {
		return nil, s.fail("validate workflow lookup", domain.ErrInvalidWorkflow, tenantID)
	}
	return s.repo.GetWorkflow(ctx, tenantID, id)
}

func (s *DocumentSignService) UpdateWorkflow(ctx context.Context, cmd ports.WorkflowCommand) (*domain.WorkflowDefinition, error) {
	item, steps, err := workflowFromCommand(cmd)
	if err != nil || cmd.ID == uuid.Nil {
		return nil, s.fail("validate workflow", domain.ErrInvalidWorkflow, cmd.TenantID)
	}
	item.ID = cmd.ID
	updated, err := s.repo.UpdateWorkflow(ctx, item, cmd.ActorID)
	if err != nil {
		return nil, err
	}
	updated.Steps, err = s.repo.ReplaceWorkflowSteps(ctx, updated.TenantID, updated.ID, stepsForWorkflow(updated, steps), cmd.ActorID)
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *DocumentSignService) CreateRequest(ctx context.Context, cmd ports.RequestCommand) (*domain.Request, error) {
	if cmd.TenantID == uuid.Nil || cmd.WorkflowID == uuid.Nil || strings.TrimSpace(cmd.Title) == "" {
		return nil, s.fail("validate request", domain.ErrInvalidRequest, cmd.TenantID)
	}
	metadata, err := domain.NormalizeMetadata(cmd.Metadata)
	if err != nil {
		return nil, s.fail("validate request metadata", err, cmd.TenantID)
	}
	workflow, err := s.repo.GetWorkflow(ctx, cmd.TenantID, cmd.WorkflowID)
	if err != nil {
		return nil, err
	}
	if len(workflow.Steps) == 0 {
		return nil, s.fail("validate workflow steps", domain.ErrWorkflowHasNoSteps, cmd.TenantID)
	}
	firstOrder := minStepOrder(workflow.Steps)
	request, err := s.repo.CreateRequest(ctx, &domain.Request{
		TenantID:         cmd.TenantID,
		TemplateID:       cmd.TemplateID,
		WorkflowID:       cmd.WorkflowID,
		Title:            strings.TrimSpace(cmd.Title),
		Status:           domain.RequestStatusPending,
		CurrentStepOrder: &firstOrder,
		SourceModule:     domain.CleanString(cmd.SourceModule),
		SourceEntityType: domain.CleanString(cmd.SourceEntityType),
		SourceEntityID:   cmd.SourceEntityID,
		RequesterUserID:  cmd.RequesterUserID,
		RequesterEmail:   domain.CleanString(cmd.RequesterEmail),
		Metadata:         metadata,
	}, cmd.ActorID)
	if err != nil {
		return nil, err
	}
	for _, workflowStep := range workflow.Steps {
		step := requestStepFromWorkflow(request, workflowStep, firstOrder, cmd.ActorID)
		if _, err := s.repo.CreateRequestStep(ctx, step, cmd.ActorID); err != nil {
			return nil, err
		}
	}
	_ = s.createEvent(ctx, cmd.TenantID, &request.ID, nil, "created", nil, &request.Status, cmd.ActorID, cmd.RequesterEmail, nil, nil, nil)
	return s.GetRequest(ctx, cmd.TenantID, request.ID)
}

func (s *DocumentSignService) ListRequests(ctx context.Context, filter domain.RequestFilter) ([]*domain.Request, error) {
	if filter.TenantID == uuid.Nil {
		return nil, s.fail("validate tenant", domain.ErrInvalidTenantID, filter.TenantID)
	}
	filter.Status = domain.CleanString(filter.Status)
	filter.SourceModule = domain.CleanString(filter.SourceModule)
	filter.SourceEntityType = domain.CleanString(filter.SourceEntityType)
	filter.Search = domain.CleanString(filter.Search)
	return s.repo.ListRequests(ctx, filter)
}

func (s *DocumentSignService) GetRequest(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*domain.Request, error) {
	if tenantID == uuid.Nil || id == uuid.Nil {
		return nil, s.fail("validate request lookup", domain.ErrInvalidRequest, tenantID)
	}
	request, err := s.repo.GetRequest(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	request.Steps, _ = s.repo.ListRequestSteps(ctx, tenantID, id)
	request.Artifacts, _ = s.repo.ListArtifacts(ctx, tenantID, id)
	request.Events, _ = s.repo.ListEvents(ctx, tenantID, &id)
	request.ProviderRequests, _ = s.repo.ListESignProviderRequestsByRequest(ctx, tenantID, id)
	return request, nil
}

func (s *DocumentSignService) ActOnStep(ctx context.Context, cmd ports.StepActionCommand) (*domain.Request, error) {
	request, err := s.repo.GetRequest(ctx, cmd.TenantID, cmd.RequestID)
	if err != nil {
		return nil, err
	}
	if domain.TerminalRequest(request.Status) {
		return nil, s.fail("validate request action", domain.ErrRequestTerminal, cmd.TenantID)
	}
	step, err := s.repo.GetRequestStep(ctx, cmd.TenantID, cmd.StepID)
	if err != nil {
		return nil, err
	}
	if step.RequestID != cmd.RequestID || step.Status != domain.StepStatusPending {
		return nil, s.fail("validate step action", domain.ErrStepNotActionable, cmd.TenantID)
	}
	if cmd.Action == domain.ActionComment {
		_ = s.createEvent(ctx, cmd.TenantID, &cmd.RequestID, &cmd.StepID, domain.ActionComment, &step.Status, &step.Status, cmd.ActorID, cmd.ActorEmail, cmd.IPAddress, cmd.UserAgent, cmd.Comments)
		return s.GetRequest(ctx, cmd.TenantID, cmd.RequestID)
	}
	nextStatus, err := statusForAction(step.StepType, cmd.Action)
	if err != nil {
		return nil, s.fail("validate step action", err, cmd.TenantID)
	}
	signatureHash := signatureHashFor(cmd, step)
	updatedStep, err := s.repo.UpdateRequestStepStatus(ctx, cmd.TenantID, cmd.StepID, nextStatus, cmd.ActorID, cmd.ActorEmail, domain.CleanString(cmd.SignatureName), domain.CleanString(cmd.SignatureMethod), signatureHash, domain.CleanString(cmd.Comments))
	if err != nil {
		return nil, err
	}
	_ = s.createEvent(ctx, cmd.TenantID, &cmd.RequestID, &cmd.StepID, cmd.Action, &step.Status, &nextStatus, cmd.ActorID, cmd.ActorEmail, cmd.IPAddress, cmd.UserAgent, cmd.Comments)
	if nextStatus == domain.StepStatusRejected {
		status := domain.RequestStatusRejected
		if _, err := s.repo.UpdateRequestStatus(ctx, cmd.TenantID, cmd.RequestID, status, request.CurrentStepOrder, cmd.ActorID); err != nil {
			return nil, err
		}
		_ = s.createEvent(ctx, cmd.TenantID, &cmd.RequestID, nil, domain.ActionReject, &request.Status, &status, cmd.ActorID, cmd.ActorEmail, cmd.IPAddress, cmd.UserAgent, cmd.Comments)
		return s.GetRequest(ctx, cmd.TenantID, cmd.RequestID)
	}
	if err := s.advanceRequest(ctx, request, updatedStep, cmd.ActorID); err != nil {
		return nil, err
	}
	return s.GetRequest(ctx, cmd.TenantID, cmd.RequestID)
}

func (s *DocumentSignService) RecallRequest(ctx context.Context, cmd ports.RecallRequestCommand) (*domain.Request, error) {
	request, err := s.repo.GetRequest(ctx, cmd.TenantID, cmd.RequestID)
	if err != nil {
		return nil, err
	}
	if domain.TerminalRequest(request.Status) {
		return nil, s.fail("validate request recall", domain.ErrRequestTerminal, cmd.TenantID)
	}
	status := domain.RequestStatusRecalled
	updated, err := s.repo.UpdateRequestStatus(ctx, cmd.TenantID, cmd.RequestID, status, request.CurrentStepOrder, cmd.ActorID)
	if err != nil {
		return nil, err
	}
	_ = s.createEvent(ctx, cmd.TenantID, &cmd.RequestID, nil, domain.ActionRecall, &request.Status, &status, cmd.ActorID, cmd.ActorEmail, nil, nil, cmd.Comments)
	return updated, nil
}

func (s *DocumentSignService) StoreRequestArtifact(ctx context.Context, cmd ports.StoreArtifactCommand) (*domain.Artifact, error) {
	if s.storage == nil {
		return nil, s.fail("store request artifact", domain.ErrStorageProviderMissing, cmd.TenantID)
	}
	artifactType, err := validateArtifactType(cmd.ArtifactType)
	if err != nil {
		return nil, s.fail("validate artifact", err, cmd.TenantID)
	}
	content, err := base64.StdEncoding.DecodeString(strings.TrimSpace(cmd.ContentBase64))
	if err != nil {
		return nil, s.fail("decode artifact content", domain.ErrInvalidRequest, cmd.TenantID)
	}
	metadata, err := domain.NormalizeMetadata(cmd.Metadata)
	if err != nil {
		return nil, s.fail("validate artifact metadata", err, cmd.TenantID)
	}
	if _, err := s.repo.GetRequest(ctx, cmd.TenantID, cmd.RequestID); err != nil {
		return nil, err
	}
	storagePath, err := s.storage.StoreDocument(ctx, ports.StoreDocumentInput{TenantID: cmd.TenantID, RequestID: cmd.RequestID, ArtifactType: artifactType, FileName: strings.TrimSpace(cmd.FileName), ContentType: strings.TrimSpace(cmd.ContentType), Content: content})
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(content)
	checksum := hex.EncodeToString(sum[:])
	artifact, err := s.repo.CreateArtifact(ctx, &domain.Artifact{TenantID: cmd.TenantID, RequestID: cmd.RequestID, ArtifactType: artifactType, FileName: strings.TrimSpace(cmd.FileName), ContentType: strings.TrimSpace(cmd.ContentType), StoragePath: storagePath, ChecksumSHA256: &checksum, SizeBytes: int64(len(content)), Metadata: metadata}, cmd.ActorID)
	if err != nil {
		return nil, err
	}
	if artifactType == domain.ArtifactSource || artifactType == domain.ArtifactSigned {
		if _, err := s.repo.UpdateRequestDocumentPath(ctx, cmd.TenantID, cmd.RequestID, storagePath, artifactType == domain.ArtifactSigned, cmd.ActorID); err != nil {
			return nil, err
		}
	}
	action := "artifact." + artifactType
	_ = s.createEvent(ctx, cmd.TenantID, &cmd.RequestID, nil, action, nil, nil, cmd.ActorID, nil, nil, nil, nil)
	return artifact, nil
}

func (s *DocumentSignService) ListEvents(ctx context.Context, tenantID uuid.UUID, requestID *uuid.UUID) ([]*domain.Event, error) {
	if tenantID == uuid.Nil {
		return nil, s.fail("validate tenant", domain.ErrInvalidTenantID, tenantID)
	}
	return s.repo.ListEvents(ctx, tenantID, requestID)
}

func (s *DocumentSignService) advanceRequest(ctx context.Context, request *domain.Request, actedStep *domain.RequestStep, actorID *uuid.UUID) error {
	steps, err := s.repo.ListRequestSteps(ctx, request.TenantID, request.ID)
	if err != nil {
		return err
	}
	allDone := true
	for _, step := range steps {
		if !stepComplete(step.Status) {
			allDone = false
			break
		}
	}
	if allDone {
		completed := domain.RequestStatusCompleted
		_, err := s.repo.UpdateRequestStatus(ctx, request.TenantID, request.ID, completed, nil, actorID)
		if err == nil {
			_ = s.createEvent(ctx, request.TenantID, &request.ID, nil, "completed", &request.Status, &completed, actorID, nil, nil, nil, nil)
		}
		return err
	}
	currentDone := true
	nextOrder := int32(0)
	for _, step := range steps {
		if step.StepOrder == actedStep.StepOrder && !stepComplete(step.Status) {
			currentDone = false
		}
		if step.StepOrder > actedStep.StepOrder && (nextOrder == 0 || step.StepOrder < nextOrder) {
			nextOrder = step.StepOrder
		}
	}
	if currentDone && nextOrder > 0 {
		if err := s.repo.ActivateRequestStepsByOrder(ctx, request.TenantID, request.ID, nextOrder, actorID); err != nil {
			return err
		}
		_, err := s.repo.UpdateRequestStatus(ctx, request.TenantID, request.ID, domain.RequestStatusPending, &nextOrder, actorID)
		return err
	}
	return nil
}

func (s *DocumentSignService) createEvent(ctx context.Context, tenantID uuid.UUID, requestID *uuid.UUID, stepID *uuid.UUID, action string, fromStatus *string, toStatus *string, actorID *uuid.UUID, actorEmail *string, ipAddress *string, userAgent *string, comments *string) error {
	_, err := s.repo.CreateEvent(ctx, &domain.Event{TenantID: tenantID, RequestID: requestID, RequestStepID: stepID, Action: action, FromStatus: fromStatus, ToStatus: toStatus, ActorUserID: actorID, ActorEmail: domain.CleanString(actorEmail), IPAddress: domain.CleanString(ipAddress), UserAgent: domain.CleanString(userAgent), Comments: domain.CleanString(comments)}, actorID)
	return err
}

func (s *DocumentSignService) fail(operation string, err error, tenantID uuid.UUID) error {
	if s != nil && s.log != nil && err != nil {
		event := s.log.Warn().Err(err).Str("operation", operation)
		if tenantID != uuid.Nil {
			event.Str("tenant_id", tenantID.String())
		}
		event.Msg("document-sign validation failed")
	}
	return err
}

func templateFromCommand(cmd ports.TemplateCommand) (*domain.Template, error) {
	if cmd.TenantID == uuid.Nil || strings.TrimSpace(cmd.Code) == "" || strings.TrimSpace(cmd.Name) == "" || strings.TrimSpace(cmd.DocumentType) == "" {
		return nil, domain.ErrInvalidTemplate
	}
	metadata, err := domain.NormalizeMetadata(cmd.Metadata)
	if err != nil {
		return nil, err
	}
	return &domain.Template{TenantID: cmd.TenantID, Code: strings.TrimSpace(cmd.Code), Name: strings.TrimSpace(cmd.Name), Description: domain.CleanString(cmd.Description), DocumentType: strings.TrimSpace(cmd.DocumentType), Subject: domain.CleanString(cmd.Subject), BodyHTML: domain.CleanString(cmd.BodyHTML), DefaultWorkflowID: cmd.DefaultWorkflowID, Metadata: metadata, IsActive: cmd.IsActive}, nil
}

func workflowFromCommand(cmd ports.WorkflowCommand) (*domain.WorkflowDefinition, []*domain.WorkflowStep, error) {
	if cmd.TenantID == uuid.Nil || strings.TrimSpace(cmd.Code) == "" || strings.TrimSpace(cmd.Name) == "" || len(cmd.Steps) == 0 {
		return nil, nil, domain.ErrInvalidWorkflow
	}
	initiatorKind := strings.ToLower(strings.TrimSpace(cmd.InitiatorKind))
	if initiatorKind == "" {
		initiatorKind = "permission"
	}
	if initiatorKind != "permission" && initiatorKind != "role" && initiatorKind != "user" && initiatorKind != "any_authenticated" {
		return nil, nil, domain.ErrInvalidWorkflow
	}
	metadata, err := domain.NormalizeMetadata(cmd.Metadata)
	if err != nil {
		return nil, nil, err
	}
	workflow := &domain.WorkflowDefinition{TenantID: cmd.TenantID, Code: strings.TrimSpace(cmd.Code), Name: strings.TrimSpace(cmd.Name), Description: domain.CleanString(cmd.Description), DocumentType: domain.CleanString(cmd.DocumentType), InitiatorKind: initiatorKind, InitiatorValue: domain.CleanString(cmd.InitiatorValue), IsDefault: cmd.IsDefault, IsActive: cmd.IsActive, Metadata: metadata}
	steps := make([]*domain.WorkflowStep, 0, len(cmd.Steps))
	for _, stepCmd := range cmd.Steps {
		stepType, err := domain.ValidateStepType(stepCmd.StepType)
		if err != nil {
			return nil, nil, err
		}
		routing, err := domain.ValidateRoutingMode(stepCmd.RoutingMode)
		if err != nil {
			return nil, nil, err
		}
		actorKind, err := domain.ValidateActorKind(stepCmd.ActorKind)
		if err != nil {
			return nil, nil, err
		}
		stepMetadata, err := domain.NormalizeMetadata(stepCmd.Metadata)
		if err != nil {
			return nil, nil, err
		}
		if stepCmd.StepOrder <= 0 || strings.TrimSpace(stepCmd.StepKey) == "" || strings.TrimSpace(stepCmd.Name) == "" {
			return nil, nil, domain.ErrInvalidWorkflowStep
		}
		steps = append(steps, &domain.WorkflowStep{TenantID: cmd.TenantID, StepOrder: stepCmd.StepOrder, StepKey: strings.TrimSpace(stepCmd.StepKey), Name: strings.TrimSpace(stepCmd.Name), StepType: stepType, RoutingMode: routing, ActorKind: actorKind, ActorValue: domain.CleanString(stepCmd.ActorValue), Required: stepCmd.Required, AllowDelegate: stepCmd.AllowDelegate, ReminderAfterHours: stepCmd.ReminderAfterHours, EscalationAfterHours: stepCmd.EscalationAfterHours, Metadata: stepMetadata})
	}
	return workflow, steps, nil
}

func stepsForWorkflow(workflow *domain.WorkflowDefinition, steps []*domain.WorkflowStep) []*domain.WorkflowStep {
	for _, step := range steps {
		step.TenantID = workflow.TenantID
		step.WorkflowID = workflow.ID
	}
	return steps
}

func requestStepFromWorkflow(request *domain.Request, step *domain.WorkflowStep, firstOrder int32, actorID *uuid.UUID) *domain.RequestStep {
	status := domain.StepStatusWaiting
	if step.StepOrder == firstOrder {
		status = domain.StepStatusPending
	}
	token, _ := domain.NewActionToken()
	out := &domain.RequestStep{TenantID: request.TenantID, RequestID: request.ID, WorkflowStepID: &step.ID, StepOrder: step.StepOrder, StepKey: step.StepKey, Name: step.Name, StepType: step.StepType, RoutingMode: step.RoutingMode, ActorKind: step.ActorKind, ActorValue: step.ActorValue, Status: status, ActionToken: &token, Metadata: step.Metadata}
	switch step.ActorKind {
	case domain.ActorKindUser:
		if step.ActorValue != nil {
			if id, err := uuid.Parse(*step.ActorValue); err == nil {
				out.AssignedUserID = &id
			}
		}
	case domain.ActorKindExternalEmail:
		out.AssignedEmail = domain.CleanString(step.ActorValue)
	case domain.ActorKindRequester:
		out.AssignedUserID = request.RequesterUserID
		out.AssignedEmail = request.RequesterEmail
	}
	if out.AssignedUserID == nil {
		out.AssignedUserID = actorID
	}
	return out
}

func minStepOrder(steps []*domain.WorkflowStep) int32 {
	min := steps[0].StepOrder
	for _, step := range steps[1:] {
		if step.StepOrder < min {
			min = step.StepOrder
		}
	}
	return min
}

func statusForAction(stepType string, action string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case domain.ActionReject:
		return domain.StepStatusRejected, nil
	case domain.ActionApprove:
		if stepType == domain.StepTypeApproval {
			return domain.StepStatusApproved, nil
		}
	case domain.ActionReview:
		if stepType == domain.StepTypeReview || stepType == domain.StepTypeCC {
			return domain.StepStatusReviewed, nil
		}
	case domain.ActionSign:
		if stepType == domain.StepTypeSignature {
			return domain.StepStatusSigned, nil
		}
	}
	return "", domain.ErrInvalidAction
}

func signatureHashFor(cmd ports.StepActionCommand, step *domain.RequestStep) *string {
	if cmd.Action != domain.ActionSign {
		return nil
	}
	source := fmt.Sprintf("%s:%s:%s:%s:%s", cmd.RequestID, step.ID, valueOf(cmd.SignatureName), valueOf(cmd.ActorEmail), time.Now().UTC().Format(time.RFC3339Nano))
	sum := sha256.Sum256([]byte(source))
	hash := hex.EncodeToString(sum[:])
	return &hash
}

func stepComplete(status string) bool {
	return status == domain.StepStatusApproved || status == domain.StepStatusReviewed || status == domain.StepStatusSigned || status == domain.StepStatusSkipped
}

func validateArtifactType(value string) (string, error) {
	clean := strings.ToLower(strings.TrimSpace(value))
	switch clean {
	case domain.ArtifactSource, domain.ArtifactSigned, domain.ArtifactAudit, domain.ArtifactAttachment:
		return clean, nil
	default:
		return "", domain.ErrInvalidRequest
	}
}

func valueOf(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}
