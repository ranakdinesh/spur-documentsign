package permissions

import templatemodule "github.com/ranakdinesh/spur-template/pkg/module"

const (
	ModuleCode        = "document_sign"
	ModuleName        = "Spur Document Sign"
	ModuleDescription = "Reusable document approval, signing, workflow, storage, and audit module."
)

const (
	StorageSettingsManage = "storage_settings.manage"
	ProvidersView         = "providers.view"
	ProvidersManage       = "providers.manage"
	ProvidersSync         = "providers.sync"
	TemplatesList         = "templates.list"
	TemplatesManage       = "templates.manage"
	WorkflowsList         = "workflows.list"
	WorkflowsManage       = "workflows.manage"
	RequestsList          = "requests.list"
	RequestsCreate        = "requests.create"
	RequestsView          = "requests.view"
	RequestsAct           = "requests.act"
	RequestsRecall        = "requests.recall"
	RequestsDownload      = "requests.download"
	RequestsAudit         = "requests.audit"
)

type Permission struct {
	Key         string
	Description string
}

var Catalog = []Permission{
	{StorageSettingsManage, "Configure tenant MinIO or S3-compatible document storage."},
	{ProvidersView, "View tenant e-sign provider settings and provider-backed request status."},
	{ProvidersManage, "Configure optional Digio, Leegality, DSC, Aadhaar, or custom e-sign providers and workflow step links."},
	{ProvidersSync, "Start provider-backed signing steps and sync webhook status."},
	{TemplatesList, "List document sign templates."},
	{TemplatesManage, "Create and update document sign templates."},
	{WorkflowsList, "List document sign workflows."},
	{WorkflowsManage, "Create and update workflow definitions and steps."},
	{RequestsList, "List document sign requests."},
	{RequestsCreate, "Create document sign requests."},
	{RequestsView, "View document sign request details."},
	{RequestsAct, "Approve, review, sign, reject, or comment on assigned request steps."},
	{RequestsRecall, "Recall in-flight document sign requests."},
	{RequestsDownload, "Download source and signed document artifacts."},
	{RequestsAudit, "View document sign audit events."},
}

func Keys() []string {
	keys := make([]string, 0, len(Catalog))
	for _, permission := range Catalog {
		keys = append(keys, permission.Key)
	}
	return keys
}

func Manifest() templatemodule.Manifest {
	perms := make([]templatemodule.ManifestPermission, 0, len(Catalog))
	for _, permission := range Catalog {
		perms = append(perms, templatemodule.ManifestPermission{Slug: permission.Key, Description: permission.Description})
	}
	return templatemodule.Manifest{
		Name:        ModuleName,
		Code:        ModuleCode,
		Description: ModuleDescription,
		Permissions: perms,
		RoleTemplates: []templatemodule.ManifestRoleTemplate{
			{Code: "DOCUMENT_SIGN_ADMIN", Name: "Document Sign Admin", Description: "Manage document sign storage, templates, workflows, requests, and audit.", Permissions: Keys()},
			{Code: "DOCUMENT_SIGN_USER", Name: "Document Sign User", Description: "Create, view, act on, and download document sign requests.", Permissions: []string{ProvidersView, ProvidersSync, TemplatesList, WorkflowsList, RequestsList, RequestsCreate, RequestsView, RequestsAct, RequestsDownload}},
			{Code: "DOCUMENT_SIGN_SIGNER", Name: "Document Sign Signer", Description: "View and act on assigned document sign requests.", Permissions: []string{RequestsView, RequestsAct, RequestsDownload}},
		},
	}
}
