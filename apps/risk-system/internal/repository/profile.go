package repository

import (
	"context"
	"time"

	"risk-system/apps/risk-system/internal/domain"
	"risk-system/platform/monitoring/package/observability/logging"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type ProfileRepository interface {
	LoadProfile(ctx context.Context, userID string) (domain.Profile, error)
}

type MockProfileRepository struct{}

func NewMockProfileRepository() *MockProfileRepository {
	return &MockProfileRepository{}
}

func (r *MockProfileRepository) LoadProfile(ctx context.Context, userID string) (domain.Profile, error) {
	tracer := otel.Tracer("risk-system/repository")
	ctx, span := tracer.Start(ctx, "risk.profile_repository.load_profile")
	defer span.End()

	logger := logging.FromContext(ctx)
	logger.Info("loading user profile", "user_id", userID)

	time.Sleep(15 * time.Millisecond)

	profile := domain.Profile{
		UserID:      userID,
		RiskScore:   78,
		DeviceTrust: "medium",
	}

	span.SetAttributes(
		attribute.String("risk.user_id", userID),
		attribute.Int("risk.profile.score", profile.RiskScore),
		attribute.String("risk.profile.device_trust", profile.DeviceTrust),
	)

	return profile, nil
}
