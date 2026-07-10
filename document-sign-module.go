// Package documentsign provides the reusable Spur Document Sign module.
package documentsign

import (
	"context"
	"fmt"
	"io/fs"
	"net/http"
	"sort"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ranakdinesh/spur-documentsign/adapters/httpx"
	"github.com/ranakdinesh/spur-documentsign/adapters/httpx/handlers"
	"github.com/ranakdinesh/spur-documentsign/adapters/postgres"
	storageadapter "github.com/ranakdinesh/spur-documentsign/adapters/storage"
	"github.com/ranakdinesh/spur-documentsign/core/domain"
	"github.com/ranakdinesh/spur-documentsign/core/ports"
	"github.com/ranakdinesh/spur-documentsign/core/services"
	"github.com/ranakdinesh/spur-documentsign/internal/logging"
	"github.com/ranakdinesh/spur-documentsign/pkg/permissions"
	"github.com/ranakdinesh/spur-documentsign/sql/migrations"
	templatemodule "github.com/ranakdinesh/spur-template/pkg/module"
	"github.com/rs/zerolog"
)

type Config struct {
	StorageProvider            string
	StorageEnabled             bool
	StorageBucket              string
	StorageRegion              string
	StorageEndpoint            string
	StorageAccessKeyID         string
	StorageSecretAccessKey     string
	StorageUseSSL              bool
	StorageForcePathStyle      bool
	StorageObjectPrefix        string
	StoragePublicBaseURL       string
	StorageMaxFileSizeBytes    int64
	StorageAllowedContentTypes string
}

type Options struct {
	DB                  *pgxpool.Pool
	Log                 *zerolog.Logger
	Cfg                 Config
	TenantIDFromContext func(context.Context) string
	UserIDFromContext   func(context.Context) uuid.UUID
	IsSuperAdmin        func(context.Context) bool
	DocumentStorage     ports.DocumentStorage
	ObjectStorage       ports.ObjectStorage
	MigrationRunner     func(ctx context.Context, moduleName string, fs interface{}) error
}

type Module struct {
	Services *Services
	Manifest templatemodule.Manifest

	handler *handlers.Handler
}

type Services struct {
	DocumentSign ports.Service
}

func New(ctx context.Context, opt Options) (*Module, error) {
	if opt.DB == nil {
		return nil, fmt.Errorf("document-sign: DB pool is required")
	}
	log := logging.Ensure(opt.Log)
	if opt.MigrationRunner != nil {
		if err := opt.MigrationRunner(ctx, permissions.ModuleCode, migrations.FS); err != nil {
			log.Error().Err(err).Str("operation", "run managed migrations").Msg("document-sign module startup failed")
			return nil, fmt.Errorf("document-sign: migrations: %w", err)
		}
	} else if err := runMigrations(ctx, opt.DB); err != nil {
		log.Error().Err(err).Str("operation", "run embedded migrations").Msg("document-sign module startup failed")
		return nil, fmt.Errorf("document-sign: migrations: %w", err)
	}

	store := postgres.New(opt.DB, log)
	objectStorage := opt.ObjectStorage
	if objectStorage == nil {
		objectStorage = storageadapter.NewObjectStorage(log)
	}
	documentStorage := opt.DocumentStorage
	if documentStorage == nil {
		documentStorage = storageadapter.NewTenantDocumentStorage(store, objectStorage, defaultStorageProviderFromConfig(opt.Cfg), log)
	}
	svc := services.NewDocumentSignService(store, log, services.WithObjectStorage(objectStorage), services.WithDocumentStorage(documentStorage))
	h := handlers.New(svc, opt.TenantIDFromContext, opt.UserIDFromContext, opt.IsSuperAdmin, log)

	log.Info().Str("module", permissions.ModuleCode).Msg("Document Sign module initialised")
	return &Module{Services: &Services{DocumentSign: svc}, Manifest: permissions.Manifest(), handler: h}, nil
}

func (m *Module) GetManifest() templatemodule.Manifest {
	if m == nil {
		return permissions.Manifest()
	}
	return m.Manifest
}

func (m *Module) RegisterRoutes(r chi.Router, protected ...func(http.Handler) http.Handler) {
	httpx.RegisterRoutes(r, m.handler, protected...)
}

func runMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	entries, err := fs.ReadDir(migrations.FS, ".")
	if err != nil {
		return err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		content, err := migrations.FS.ReadFile(name)
		if err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, string(content)); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}

func defaultStorageProviderFromConfig(cfg Config) *domain.StorageProviderSettings {
	if strings.TrimSpace(cfg.StorageBucket) == "" {
		return nil
	}
	provider, err := domain.ValidateStorageProvider(cfg.StorageProvider)
	if err != nil {
		return nil
	}
	maxFileSize := cfg.StorageMaxFileSizeBytes
	if maxFileSize <= 0 {
		maxFileSize = 26214400
	}
	allowed := strings.TrimSpace(cfg.StorageAllowedContentTypes)
	if allowed == "" {
		allowed = "application/pdf,image/png,image/jpeg,application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	}
	return &domain.StorageProviderSettings{
		TenantID:            uuid.New(),
		Provider:            provider,
		IsEnabled:           cfg.StorageEnabled,
		Bucket:              strings.TrimSpace(cfg.StorageBucket),
		Region:              stringPtrOrNil(cfg.StorageRegion),
		Endpoint:            stringPtrOrNil(cfg.StorageEndpoint),
		AccessKeyID:         stringPtrOrNil(cfg.StorageAccessKeyID),
		SecretAccessKey:     stringPtrOrNil(cfg.StorageSecretAccessKey),
		UseSSL:              cfg.StorageUseSSL,
		ForcePathStyle:      cfg.StorageForcePathStyle,
		ObjectPrefix:        stringPtrOrNil(cfg.StorageObjectPrefix),
		PublicBaseURL:       stringPtrOrNil(cfg.StoragePublicBaseURL),
		MaxFileSizeBytes:    maxFileSize,
		AllowedContentTypes: allowed,
	}
}

func stringPtrOrNil(value string) *string {
	clean := strings.TrimSpace(value)
	if clean == "" {
		return nil
	}
	return &clean
}
