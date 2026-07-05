package storage

import (
	"bytes"
	"context"
	"fmt"
	"net/url"
	"path"
	"strings"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/ranakdinesh/spur-documentsign/core/domain"
	"github.com/ranakdinesh/spur-documentsign/core/ports"
	"github.com/ranakdinesh/spur-documentsign/internal/logging"
	"github.com/rs/zerolog"
)

type ObjectStorage struct {
	log *zerolog.Logger
}

func NewObjectStorage(log *zerolog.Logger) *ObjectStorage {
	return &ObjectStorage{log: logging.Component(log, "document_sign_object_storage")}
}

func (s *ObjectStorage) PutObject(ctx context.Context, settings *domain.StorageProviderSettings, input ports.StoreObjectInput) (string, error) {
	if err := validateObject(settings, input); err != nil {
		return "", err
	}
	client, err := s.client(settings)
	if err != nil {
		return "", err
	}
	key := objectKey(settings.ObjectPrefix, input)
	_, err = client.PutObject(ctx, settings.Bucket, key, bytes.NewReader(input.Content), int64(len(input.Content)), minio.PutObjectOptions{ContentType: strings.TrimSpace(input.ContentType)})
	if err != nil {
		if s.log != nil {
			s.log.Error().Err(err).Str("tenant_id", input.TenantID.String()).Str("provider", settings.Provider).Str("bucket", settings.Bucket).Str("object_key", key).Msg("document-sign object storage put failed")
		}
		return "", err
	}
	return objectReference(settings, key), nil
}

func (s *ObjectStorage) TestStorage(ctx context.Context, settings *domain.StorageProviderSettings) error {
	if settings == nil {
		return domain.ErrStorageProviderMissing
	}
	if !settings.IsEnabled {
		return domain.ErrStorageProviderDisabled
	}
	client, err := s.client(settings)
	if err != nil {
		return err
	}
	ok, err := client.BucketExists(ctx, settings.Bucket)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("storage bucket %q does not exist or is not accessible", settings.Bucket)
	}
	return nil
}

func (s *ObjectStorage) client(settings *domain.StorageProviderSettings) (*minio.Client, error) {
	endpoint := strings.TrimSpace(valueOrDefault(settings.Endpoint, ""))
	if endpoint == "" && settings.Provider == domain.StorageProviderS3 {
		region := strings.TrimSpace(valueOrDefault(settings.Region, ""))
		if region == "" {
			endpoint = "s3.amazonaws.com"
		} else {
			endpoint = "s3." + region + ".amazonaws.com"
		}
	}
	if endpoint == "" {
		return nil, domain.ErrInvalidStorageSettings
	}
	lookup := minio.BucketLookupAuto
	if settings.ForcePathStyle || settings.Provider == domain.StorageProviderMinIO {
		lookup = minio.BucketLookupPath
	}
	return minio.New(normalizeEndpoint(endpoint), &minio.Options{
		Creds:        credentials.NewStaticV4(valueOrDefault(settings.AccessKeyID, ""), valueOrDefault(settings.SecretAccessKey, ""), ""),
		Secure:       settings.UseSSL,
		Region:       valueOrDefault(settings.Region, ""),
		BucketLookup: lookup,
	})
}

type TenantDocumentStorage struct {
	repo            ports.Repository
	objectStorage   ports.ObjectStorage
	defaultSettings *domain.StorageProviderSettings
	log             *zerolog.Logger
}

func NewTenantDocumentStorage(repo ports.Repository, objectStorage ports.ObjectStorage, defaultSettings *domain.StorageProviderSettings, log *zerolog.Logger) *TenantDocumentStorage {
	return &TenantDocumentStorage{repo: repo, objectStorage: objectStorage, defaultSettings: defaultSettings, log: logging.Component(log, "tenant_document_storage")}
}

func (s *TenantDocumentStorage) StoreDocument(ctx context.Context, input ports.StoreDocumentInput) (string, error) {
	if s == nil || s.objectStorage == nil {
		return "", domain.ErrStorageProviderMissing
	}
	settings, err := s.resolveSettings(ctx, input.TenantID)
	if err != nil {
		return "", err
	}
	return s.objectStorage.PutObject(ctx, settings, ports.StoreObjectInput{
		TenantID:     input.TenantID,
		Category:     "document-sign",
		RequestID:    input.RequestID,
		ArtifactType: input.ArtifactType,
		FileName:     input.FileName,
		ContentType:  input.ContentType,
		Content:      input.Content,
	})
}

func (s *TenantDocumentStorage) resolveSettings(ctx context.Context, tenantID uuid.UUID) (*domain.StorageProviderSettings, error) {
	if s.repo != nil {
		item, err := s.repo.GetStorageProviderSettings(ctx, tenantID)
		if err == nil {
			return item, nil
		}
		if err != domain.ErrStorageProviderMissing {
			return nil, err
		}
	}
	if s.defaultSettings == nil {
		return nil, domain.ErrStorageProviderMissing
	}
	copy := *s.defaultSettings
	copy.TenantID = tenantID
	return &copy, nil
}

func validateObject(settings *domain.StorageProviderSettings, input ports.StoreObjectInput) error {
	if settings == nil {
		return domain.ErrStorageProviderMissing
	}
	if !settings.IsEnabled {
		return domain.ErrStorageProviderDisabled
	}
	if settings.MaxFileSizeBytes > 0 && int64(len(input.Content)) > settings.MaxFileSizeBytes {
		return domain.ErrStorageFileTooLarge
	}
	if strings.TrimSpace(settings.AllowedContentTypes) != "" {
		contentType := strings.ToLower(strings.TrimSpace(input.ContentType))
		allowed := false
		for _, item := range strings.Split(settings.AllowedContentTypes, ",") {
			if strings.ToLower(strings.TrimSpace(item)) == contentType {
				allowed = true
				break
			}
		}
		if !allowed {
			return domain.ErrStorageContentTypeDenied
		}
	}
	return nil
}

func objectKey(prefix *string, input ports.StoreObjectInput) string {
	parts := []string{}
	if prefix != nil && strings.TrimSpace(*prefix) != "" {
		parts = append(parts, strings.Trim(strings.TrimSpace(*prefix), "/"))
	}
	parts = append(parts, input.TenantID.String(), input.Category, input.RequestID.String(), input.ArtifactType, path.Clean(input.FileName))
	return path.Join(parts...)
}

func objectReference(settings *domain.StorageProviderSettings, key string) string {
	if settings.PublicBaseURL != nil && strings.TrimSpace(*settings.PublicBaseURL) != "" {
		base := strings.TrimRight(strings.TrimSpace(*settings.PublicBaseURL), "/")
		return base + "/" + strings.TrimLeft(key, "/")
	}
	return settings.Provider + "://" + settings.Bucket + "/" + key
}

func normalizeEndpoint(value string) string {
	clean := strings.TrimSpace(value)
	if parsed, err := url.Parse(clean); err == nil && parsed.Host != "" {
		return parsed.Host
	}
	return strings.TrimPrefix(strings.TrimPrefix(clean, "https://"), "http://")
}

func valueOrDefault(value *string, fallback string) string {
	if value == nil || strings.TrimSpace(*value) == "" {
		return fallback
	}
	return strings.TrimSpace(*value)
}
