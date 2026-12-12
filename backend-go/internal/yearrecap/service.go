package yearrecap

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func snapshotFresh(s *Snapshot) bool {
	if s == nil {
		return false
	}
	return s.PayloadVersion == PayloadVersion || s.IsFinal
}

// GetOrBuild loads a snapshot, optionally calling Python build when enabled.
func GetOrBuild(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, year int) (Snapshot, error) {
	existing, err := getByYear(ctx, pool, userID, year)
	if err != nil {
		return Snapshot{}, err
	}
	if snapshotFresh(existing) {
		ok, err := IsEligible(ctx, pool, userID, year)
		if err != nil {
			return Snapshot{}, err
		}
		if !ok {
			return Snapshot{}, ErrNotFound
		}
		return *existing, nil
	}
	if built, err := BuildNative(ctx, pool, userID, year); err == nil {
		return built, nil
	}
	root := repoRootFromWD()
	if root != "" {
		_ = TryPythonBuild(ctx, root, userID, year)
	}
	existing, err = getByYear(ctx, pool, userID, year)
	if err != nil || existing == nil {
		return Snapshot{}, ErrNotFound
	}
	ok, err := IsEligible(ctx, pool, userID, year)
	if err != nil || !ok {
		return Snapshot{}, ErrNotFound
	}
	return *existing, nil
}

// MyBanners returns banner list for profile surfaces.
func MyBanners(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (BannerListResponse, error) {
	snap, err := latest(ctx, pool, userID, false)
	if err != nil {
		return BannerListResponse{}, err
	}
	if snap != nil {
		ok, err := IsEligible(ctx, pool, userID, snap.Year)
		if err != nil {
			return BannerListResponse{}, err
		}
		if !ok {
			snap = nil
		}
	}
	if snap == nil {
		year := time.Now().UTC().Year()
		built, err := GetOrBuild(ctx, pool, userID, year)
		if err != nil {
			return BannerListResponse{Items: []BannerItem{}}, nil
		}
		snap = &built
	}
	return BannerListResponse{Items: []BannerItem{bannerFromSnapshot(*snap)}}, nil
}

// MyLatest returns latest eligible recap for the owner.
func MyLatest(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (Response, error) {
	snap, err := latest(ctx, pool, userID, false)
	if err != nil {
		return Response{}, err
	}
	if snap == nil {
		return Response{}, ErrNotFound
	}
	ok, err := IsEligible(ctx, pool, userID, snap.Year)
	if err != nil {
		return Response{}, err
	}
	if !ok {
		return Response{}, ErrNotFound
	}
	return toResponse(*snap), nil
}

// PublicLatest returns another user's latest recap when feature allows.
func PublicLatest(ctx context.Context, pool *pgxpool.Pool, targetID uuid.UUID, allowHidden bool) (Response, error) {
	var snap *Snapshot
	var err error
	if allowHidden {
		snap, err = latest(ctx, pool, targetID, false)
	} else {
		snap, err = latest(ctx, pool, targetID, true)
	}
	if err != nil {
		return Response{}, err
	}
	if snap != nil {
		ok, e := IsEligible(ctx, pool, targetID, snap.Year)
		if e != nil {
			return Response{}, e
		}
		if !ok {
			snap = nil
		}
	}
	if snap == nil {
		year := time.Now().UTC().Year()
		built, e := GetOrBuild(ctx, pool, targetID, year)
		if e != nil {
			return Response{}, ErrNotFound
		}
		snap = &built
	}
	if snap.IsHidden && !allowHidden {
		return Response{}, ErrNotFound
	}
	return toResponse(*snap), nil
}

// PublicByYear returns a user's recap for a year.
func PublicByYear(ctx context.Context, pool *pgxpool.Pool, targetID uuid.UUID, year int, allowHidden bool) (Response, error) {
	snap, err := getByYear(ctx, pool, targetID, year)
	if err != nil {
		return Response{}, err
	}
	if snap == nil {
		built, e := GetOrBuild(ctx, pool, targetID, year)
		if e != nil {
			return Response{}, ErrNotFound
		}
		snap = &built
	}
	if snap.IsHidden && !allowHidden {
		return Response{}, ErrNotFound
	}
	return toResponse(*snap), nil
}
