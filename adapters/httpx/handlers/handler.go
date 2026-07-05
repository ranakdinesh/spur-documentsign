package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/ranakdinesh/spur-documentsign/core/domain"
	"github.com/ranakdinesh/spur-documentsign/core/ports"
	"github.com/ranakdinesh/spur-documentsign/internal/logging"
	"github.com/rs/zerolog"
)

type Handler struct {
	svc                 ports.Service
	tenantIDFromContext func(context.Context) string
	userIDFromContext   func(context.Context) uuid.UUID
	isSuperAdmin        func(context.Context) bool
	log                 *zerolog.Logger
}

func New(svc ports.Service, tenantIDFromContext func(context.Context) string, userIDFromContext func(context.Context) uuid.UUID, isSuperAdmin func(context.Context) bool, log *zerolog.Logger) *Handler {
	return &Handler{svc: svc, tenantIDFromContext: tenantIDFromContext, userIDFromContext: userIDFromContext, isSuperAdmin: isSuperAdmin, log: logging.Component(log, "document_sign_http")}
}

func (h *Handler) GetStorageProviderSettings(w http.ResponseWriter, r *http.Request) {
	tenantID, err := h.tenantIDFromRequest(r)
	if err != nil {
		h.respondError(w, r, http.StatusUnauthorized, "get storage provider settings", err, "tenant context is required")
		return
	}
	item, err := h.svc.GetStorageProviderSettings(r.Context(), tenantID)
	if err != nil {
		h.respondError(w, r, http.StatusNotFound, "get storage provider settings", err, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, item)
}

func (h *Handler) UpsertStorageProviderSettings(w http.ResponseWriter, r *http.Request) {
	tenantID, err := h.tenantIDFromRequest(r)
	if err != nil {
		h.respondError(w, r, http.StatusUnauthorized, "upsert storage provider settings", err, "tenant context is required")
		return
	}
	var cmd ports.StorageProviderSettingsCommand
	if !h.decode(w, r, "upsert storage provider settings", &cmd) {
		return
	}
	cmd.TenantID = tenantID
	cmd.ActorID = h.actorIDFromRequest(r)
	item, err := h.svc.UpsertStorageProviderSettings(r.Context(), cmd)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "upsert storage provider settings", err, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, item)
}

func (h *Handler) TestStorageProviderSettings(w http.ResponseWriter, r *http.Request) {
	tenantID, err := h.tenantIDFromRequest(r)
	if err != nil {
		h.respondError(w, r, http.StatusUnauthorized, "test storage provider settings", err, "tenant context is required")
		return
	}
	item, err := h.svc.TestStorageProviderSettings(r.Context(), tenantID, h.actorIDFromRequest(r))
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "test storage provider settings", err, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, item)
}

func (h *Handler) ListESignProviderSettings(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.tenantID(w, r, "list e-sign provider settings")
	if !ok {
		return
	}
	items, err := h.svc.ListESignProviderSettings(r.Context(), tenantID)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "list e-sign provider settings", err, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, items)
}

func (h *Handler) UpsertESignProviderSettings(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.tenantID(w, r, "upsert e-sign provider settings")
	if !ok {
		return
	}
	var cmd ports.ESignProviderSettingsCommand
	if !h.decode(w, r, "upsert e-sign provider settings", &cmd) {
		return
	}
	cmd.TenantID = tenantID
	cmd.ActorID = h.actorIDFromRequest(r)
	item, err := h.svc.UpsertESignProviderSettings(r.Context(), cmd)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "upsert e-sign provider settings", err, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, item)
}

func (h *Handler) TestESignProviderSettings(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.tenantID(w, r, "test e-sign provider settings")
	if !ok {
		return
	}
	item, err := h.svc.TestESignProviderSettings(r.Context(), tenantID, chi.URLParam(r, "provider"), h.actorIDFromRequest(r))
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "test e-sign provider settings", err, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, item)
}

func (h *Handler) ListESignProviderStepLinks(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.tenantID(w, r, "list e-sign provider step links")
	if !ok {
		return
	}
	var workflowStepID *uuid.UUID
	if raw := queryPtr(r, "workflow_step_id"); raw != nil {
		if id, err := uuid.Parse(*raw); err == nil && id != uuid.Nil {
			workflowStepID = &id
		}
	}
	items, err := h.svc.ListESignProviderStepLinks(r.Context(), tenantID, workflowStepID)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "list e-sign provider step links", err, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, items)
}

func (h *Handler) UpsertESignProviderStepLink(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.tenantID(w, r, "upsert e-sign provider step link")
	if !ok {
		return
	}
	workflowID, err := uuid.Parse(chi.URLParam(r, "workflowID"))
	if err != nil || workflowID == uuid.Nil {
		h.respondError(w, r, http.StatusBadRequest, "upsert e-sign provider step link", err, "invalid workflow id")
		return
	}
	_ = workflowID
	stepID, err := uuid.Parse(chi.URLParam(r, "stepID"))
	if err != nil || stepID == uuid.Nil {
		h.respondError(w, r, http.StatusBadRequest, "upsert e-sign provider step link", err, "invalid step id")
		return
	}
	var cmd ports.ProviderStepLinkCommand
	if !h.decode(w, r, "upsert e-sign provider step link", &cmd) {
		return
	}
	cmd.TenantID = tenantID
	cmd.WorkflowStepID = stepID
	cmd.ActorID = h.actorIDFromRequest(r)
	item, err := h.svc.UpsertESignProviderStepLink(r.Context(), cmd)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "upsert e-sign provider step link", err, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, item)
}

func (h *Handler) ListTemplates(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.tenantID(w, r, "list templates")
	if !ok {
		return
	}
	items, err := h.svc.ListTemplates(r.Context(), tenantID, queryPtr(r, "document_type"), queryPtr(r, "search"))
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "list templates", err, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, items)
}

func (h *Handler) CreateTemplate(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.tenantID(w, r, "create template")
	if !ok {
		return
	}
	var cmd ports.TemplateCommand
	if !h.decode(w, r, "create template", &cmd) {
		return
	}
	cmd.TenantID = tenantID
	cmd.ActorID = h.actorIDFromRequest(r)
	item, err := h.svc.CreateTemplate(r.Context(), cmd)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "create template", err, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, item)
}

func (h *Handler) UpdateTemplate(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := h.tenantAndID(w, r, "templateID", "update template")
	if !ok {
		return
	}
	var cmd ports.TemplateCommand
	if !h.decode(w, r, "update template", &cmd) {
		return
	}
	cmd.ID = id
	cmd.TenantID = tenantID
	cmd.ActorID = h.actorIDFromRequest(r)
	item, err := h.svc.UpdateTemplate(r.Context(), cmd)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "update template", err, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, item)
}

func (h *Handler) ListWorkflows(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.tenantID(w, r, "list workflows")
	if !ok {
		return
	}
	items, err := h.svc.ListWorkflows(r.Context(), tenantID, queryPtr(r, "document_type"), queryPtr(r, "search"))
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "list workflows", err, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, items)
}

func (h *Handler) CreateWorkflow(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.tenantID(w, r, "create workflow")
	if !ok {
		return
	}
	var cmd ports.WorkflowCommand
	if !h.decode(w, r, "create workflow", &cmd) {
		return
	}
	cmd.TenantID = tenantID
	cmd.ActorID = h.actorIDFromRequest(r)
	item, err := h.svc.CreateWorkflow(r.Context(), cmd)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "create workflow", err, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, item)
}

func (h *Handler) GetWorkflow(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := h.tenantAndID(w, r, "workflowID", "get workflow")
	if !ok {
		return
	}
	item, err := h.svc.GetWorkflow(r.Context(), tenantID, id)
	if err != nil {
		h.respondError(w, r, http.StatusNotFound, "get workflow", err, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, item)
}

func (h *Handler) UpdateWorkflow(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := h.tenantAndID(w, r, "workflowID", "update workflow")
	if !ok {
		return
	}
	var cmd ports.WorkflowCommand
	if !h.decode(w, r, "update workflow", &cmd) {
		return
	}
	cmd.ID = id
	cmd.TenantID = tenantID
	cmd.ActorID = h.actorIDFromRequest(r)
	item, err := h.svc.UpdateWorkflow(r.Context(), cmd)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "update workflow", err, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, item)
}

func (h *Handler) ListRequests(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.tenantID(w, r, "list requests")
	if !ok {
		return
	}
	filter := domain.RequestFilter{TenantID: tenantID, Status: queryPtr(r, "status"), SourceModule: queryPtr(r, "source_module"), SourceEntityType: queryPtr(r, "source_entity_type"), Search: queryPtr(r, "search")}
	if sourceEntityID := queryPtr(r, "source_entity_id"); sourceEntityID != nil {
		if id, err := uuid.Parse(*sourceEntityID); err == nil {
			filter.SourceEntityID = &id
		}
	}
	items, err := h.svc.ListRequests(r.Context(), filter)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "list requests", err, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, items)
}

func (h *Handler) CreateRequest(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.tenantID(w, r, "create request")
	if !ok {
		return
	}
	var cmd ports.RequestCommand
	if !h.decode(w, r, "create request", &cmd) {
		return
	}
	cmd.TenantID = tenantID
	cmd.ActorID = h.actorIDFromRequest(r)
	item, err := h.svc.CreateRequest(r.Context(), cmd)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "create request", err, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, item)
}

func (h *Handler) GetRequest(w http.ResponseWriter, r *http.Request) {
	tenantID, id, ok := h.tenantAndID(w, r, "requestID", "get request")
	if !ok {
		return
	}
	item, err := h.svc.GetRequest(r.Context(), tenantID, id)
	if err != nil {
		h.respondError(w, r, http.StatusNotFound, "get request", err, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, item)
}

func (h *Handler) ActOnStep(w http.ResponseWriter, r *http.Request) {
	tenantID, requestID, ok := h.tenantAndID(w, r, "requestID", "act on step")
	if !ok {
		return
	}
	var cmd ports.StepActionCommand
	if !h.decode(w, r, "act on step", &cmd) {
		return
	}
	cmd.TenantID = tenantID
	cmd.RequestID = requestID
	cmd.ActorID = h.actorIDFromRequest(r)
	cmd.IPAddress = remoteIP(r)
	cmd.UserAgent = strPtr(r.UserAgent())
	item, err := h.svc.ActOnStep(r.Context(), cmd)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "act on step", err, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, item)
}

func (h *Handler) StartESignProviderStep(w http.ResponseWriter, r *http.Request) {
	tenantID, requestID, ok := h.tenantAndID(w, r, "requestID", "start e-sign provider step")
	if !ok {
		return
	}
	stepID, err := uuid.Parse(chi.URLParam(r, "stepID"))
	if err != nil || stepID == uuid.Nil {
		h.respondError(w, r, http.StatusBadRequest, "start e-sign provider step", err, "invalid step id")
		return
	}
	item, err := h.svc.StartESignProviderStep(r.Context(), ports.ProviderStepStartCommand{TenantID: tenantID, RequestID: requestID, StepID: stepID, ActorID: h.actorIDFromRequest(r)})
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "start e-sign provider step", err, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, item)
}

func (h *Handler) RecallRequest(w http.ResponseWriter, r *http.Request) {
	tenantID, requestID, ok := h.tenantAndID(w, r, "requestID", "recall request")
	if !ok {
		return
	}
	var cmd ports.RecallRequestCommand
	if !h.decode(w, r, "recall request", &cmd) {
		return
	}
	cmd.TenantID = tenantID
	cmd.RequestID = requestID
	cmd.ActorID = h.actorIDFromRequest(r)
	item, err := h.svc.RecallRequest(r.Context(), cmd)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "recall request", err, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, item)
}

func (h *Handler) StoreArtifact(w http.ResponseWriter, r *http.Request) {
	tenantID, requestID, ok := h.tenantAndID(w, r, "requestID", "store artifact")
	if !ok {
		return
	}
	var cmd ports.StoreArtifactCommand
	if !h.decode(w, r, "store artifact", &cmd) {
		return
	}
	cmd.TenantID = tenantID
	cmd.RequestID = requestID
	cmd.ActorID = h.actorIDFromRequest(r)
	item, err := h.svc.StoreRequestArtifact(r.Context(), cmd)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "store artifact", err, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, item)
}

func (h *Handler) ListEvents(w http.ResponseWriter, r *http.Request) {
	tenantID, requestID, ok := h.tenantAndID(w, r, "requestID", "list events")
	if !ok {
		return
	}
	items, err := h.svc.ListEvents(r.Context(), tenantID, &requestID)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "list events", err, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, items)
}

func (h *Handler) SyncESignProviderWebhook(w http.ResponseWriter, r *http.Request) {
	payload, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1048576))
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "sync e-sign provider webhook", err, "invalid webhook payload")
		return
	}
	item, err := h.svc.SyncESignProviderWebhook(r.Context(), ports.ProviderWebhookCommand{Provider: chi.URLParam(r, "provider"), Signature: webhookSignature(r), Payload: payload, IPAddress: remoteIP(r), UserAgent: strPtr(r.UserAgent())})
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "sync e-sign provider webhook", err, err.Error())
		return
	}
	respondJSON(w, http.StatusAccepted, item)
}

func (h *Handler) tenantID(w http.ResponseWriter, r *http.Request, operation string) (uuid.UUID, bool) {
	tenantID, err := h.tenantIDFromRequest(r)
	if err != nil {
		h.respondError(w, r, http.StatusUnauthorized, operation, err, "tenant context is required")
		return uuid.Nil, false
	}
	return tenantID, true
}

func (h *Handler) tenantAndID(w http.ResponseWriter, r *http.Request, key string, operation string) (uuid.UUID, uuid.UUID, bool) {
	tenantID, ok := h.tenantID(w, r, operation)
	if !ok {
		return uuid.Nil, uuid.Nil, false
	}
	id, err := uuid.Parse(chi.URLParam(r, key))
	if err != nil || id == uuid.Nil {
		h.respondError(w, r, http.StatusBadRequest, operation, err, "invalid id")
		return uuid.Nil, uuid.Nil, false
	}
	return tenantID, id, true
}

func (h *Handler) tenantIDFromRequest(r *http.Request) (uuid.UUID, error) {
	if r == nil {
		return uuid.Nil, errors.New("request is nil")
	}
	if h == nil || h.tenantIDFromContext == nil {
		return uuid.Nil, errors.New("tenant resolver is not configured")
	}
	return uuid.Parse(h.tenantIDFromContext(r.Context()))
}

func (h *Handler) actorIDFromRequest(r *http.Request) *uuid.UUID {
	if h == nil || h.userIDFromContext == nil || r == nil {
		return nil
	}
	userID := h.userIDFromContext(r.Context())
	if userID == uuid.Nil {
		return nil
	}
	return &userID
}

func (h *Handler) decode(w http.ResponseWriter, r *http.Request, operation string, out any) bool {
	if err := json.NewDecoder(r.Body).Decode(out); err != nil {
		h.respondError(w, r, http.StatusBadRequest, operation, err, "invalid request body")
		return false
	}
	return true
}

func (h *Handler) respondError(w http.ResponseWriter, r *http.Request, status int, operation string, err error, msg string) {
	if h != nil && h.log != nil {
		event := h.log.Warn()
		if status >= http.StatusInternalServerError {
			event = h.log.Error()
		}
		if err != nil {
			event.Err(err)
		}
		event.Int("status", status).Str("operation", operation)
		if r != nil {
			event.Str("method", r.Method).Str("path", r.URL.Path)
		}
		event.Msg("document-sign request failed")
	}
	respondError(w, status, msg)
}

func respondJSON(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func queryPtr(r *http.Request, key string) *string {
	value := r.URL.Query().Get(key)
	if value == "" {
		return nil
	}
	return &value
}

func strPtr(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func remoteIP(r *http.Request) *string {
	if r == nil {
		return nil
	}
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		return &forwarded
	}
	return strPtr(r.RemoteAddr)
}

func webhookSignature(r *http.Request) string {
	for _, key := range []string{"X-Setika-Signature", "X-Hub-Signature-256", "X-Digio-Signature", "X-Leegality-Signature", "X-Signature"} {
		if value := r.Header.Get(key); value != "" {
			return value
		}
	}
	return ""
}
