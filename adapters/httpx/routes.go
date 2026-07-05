package httpx

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/ranakdinesh/spur-documentsign/adapters/httpx/handlers"
)

func RegisterRoutes(r chi.Router, h *handlers.Handler, protected ...func(http.Handler) http.Handler) {
	r.Route("/document-sign", func(r chi.Router) {
		r.Post("/webhooks/{provider}", h.SyncESignProviderWebhook)

		r.Group(func(r chi.Router) {
			for _, middleware := range protected {
				if middleware != nil {
					r.Use(middleware)
				}
			}
			r.Get("/storage-provider-settings", h.GetStorageProviderSettings)
			r.Put("/storage-provider-settings", h.UpsertStorageProviderSettings)
			r.Post("/storage-provider-settings/test", h.TestStorageProviderSettings)

			r.Get("/esign/providers", h.ListESignProviderSettings)
			r.Put("/esign/providers", h.UpsertESignProviderSettings)
			r.Post("/esign/providers/{provider}/test", h.TestESignProviderSettings)
			r.Get("/esign/provider-step-links", h.ListESignProviderStepLinks)

			r.Get("/templates", h.ListTemplates)
			r.Post("/templates", h.CreateTemplate)
			r.Put("/templates/{templateID}", h.UpdateTemplate)

			r.Get("/workflows", h.ListWorkflows)
			r.Post("/workflows", h.CreateWorkflow)
			r.Get("/workflows/{workflowID}", h.GetWorkflow)
			r.Put("/workflows/{workflowID}", h.UpdateWorkflow)
			r.Put("/workflows/{workflowID}/steps/{stepID}/provider", h.UpsertESignProviderStepLink)

			r.Get("/requests", h.ListRequests)
			r.Post("/requests", h.CreateRequest)
			r.Get("/requests/{requestID}", h.GetRequest)
			r.Post("/requests/{requestID}/actions", h.ActOnStep)
			r.Post("/requests/{requestID}/steps/{stepID}/provider/start", h.StartESignProviderStep)
			r.Post("/requests/{requestID}/recall", h.RecallRequest)
			r.Post("/requests/{requestID}/artifacts", h.StoreArtifact)
			r.Get("/requests/{requestID}/events", h.ListEvents)
		})
	})
}
