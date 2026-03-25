package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"risk-system/apps/risk-system/internal/domain"
	"risk-system/platform/monitoring/package/observability/clientredis"
	"risk-system/platform/monitoring/package/observability/clientsql"
	"risk-system/platform/monitoring/package/observability/logging"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type ProfileRepository interface {
	LoadProfile(ctx context.Context, userID string) (domain.Profile, error)
}

type MockProfileRepository struct {
	cacheClient *clientredis.Client
	dbClient    *clientsql.Client
}

func NewMockProfileRepository(cacheClient *clientredis.Client, dbClient *clientsql.Client) *MockProfileRepository {
	return &MockProfileRepository{
		cacheClient: cacheClient,
		dbClient:    dbClient,
	}
}

func (r *MockProfileRepository) LoadProfile(ctx context.Context, userID string) (domain.Profile, error) {
	tracer := otel.Tracer("risk-system/repository")
	ctx, span := tracer.Start(ctx, "risk.profile_repository.load_profile")
	defer span.End()

	logger := logging.FromContext(ctx)
	logger.Info("loading user profile", "user_id", userID)

	profile, cacheHit := r.loadFromCache(ctx, userID)
	if !cacheHit {
		profile = r.loadFromDatabase(ctx, userID)
	}

	time.Sleep(3 * time.Millisecond)

	span.SetAttributes(
		attribute.String("risk.user_id", userID),
		attribute.Int("risk.profile.score", profile.RiskScore),
		attribute.String("risk.profile.device_trust", profile.DeviceTrust),
	)

	return profile, nil
}

func (r *MockProfileRepository) loadFromCache(ctx context.Context, userID string) (domain.Profile, bool) {
	if r.cacheClient == nil {
		return domain.Profile{}, false
	}

	value, err := r.cacheClient.Get(ctx, userID, func(ctx context.Context, key string) (any, error) {
		_ = ctx
		time.Sleep(4 * time.Millisecond)

		if !strings.HasPrefix(key, "cache-") {
			return nil, clientredis.ErrCacheMiss
		}

		return domain.Profile{
			UserID:      key,
			RiskScore:   35,
			DeviceTrust: "high",
		}, nil
	})
	if err != nil {
		if errors.Is(err, clientredis.ErrCacheMiss) {
			return domain.Profile{}, false
		}
		return domain.Profile{}, false
	}

	profile, ok := value.(domain.Profile)
	if !ok {
		return domain.Profile{}, false
	}

	return profile, true
}

func (r *MockProfileRepository) loadFromDatabase(ctx context.Context, userID string) domain.Profile {
	if r.dbClient == nil {
		return domain.Profile{
			UserID:      userID,
			RiskScore:   78,
			DeviceTrust: "medium",
		}
	}

	value, err := r.dbClient.Query(ctx, "select_profile", func(ctx context.Context) (any, error) {
		_ = ctx
		time.Sleep(15 * time.Millisecond)

		return domain.Profile{
			UserID:      userID,
			RiskScore:   78,
			DeviceTrust: "medium",
		}, nil
	})
	if err != nil {
		return domain.Profile{
			UserID:      userID,
			RiskScore:   78,
			DeviceTrust: "medium",
		}
	}

	profile, ok := value.(domain.Profile)
	if !ok {
		return domain.Profile{
			UserID:      userID,
			RiskScore:   78,
			DeviceTrust: "medium",
		}
	}

	return profile
}
