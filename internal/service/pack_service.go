package service

import (
	"context"
	"license-management-system/internal/domain"
	"license-management-system/internal/dto"
	"license-management-system/internal/repository"
	"license-management-system/internal/utils"
)

type PackService struct {
	packRepo repository.SubscriptionPackRepository
}

func NewPackService(packRepo repository.SubscriptionPackRepository) *PackService {
	return &PackService{
		packRepo: packRepo,
	}
}

// CreatePack creates a new subscription pack
func (s *PackService) CreatePack(ctx context.Context, req *dto.SubscriptionPackCreateRequest) (*domain.SubscriptionPack, error) {
	// Check if SKU already exists
	existingPack, err := s.packRepo.GetBySKU(ctx, req.SKU)
	if err != nil {
		return nil, utils.WrapError(err, "CREATE_ERROR", "Failed to check existing pack", 500)
	}

	if existingPack != nil {
		return nil, utils.NewError("SKU_EXISTS", "SKU already exists", 409)
	}

	pack := &domain.SubscriptionPack{
		Name:          req.Name,
		Description:   req.Description,
		SKU:           req.SKU,
		Price:         req.Price,
		ValidityMonths: req.ValidityMonths,
	}

	if err := s.packRepo.Create(ctx, pack); err != nil {
		return nil, utils.WrapError(err, "CREATE_ERROR", "Failed to create subscription pack", 500)
	}

	return pack, nil
}

// GetPack retrieves a pack by ID
func (s *PackService) GetPack(ctx context.Context, id int64) (*domain.SubscriptionPack, error) {
	pack, err := s.packRepo.GetByID(ctx, id)
	if err != nil {
		return nil, utils.WrapError(err, "GET_ERROR", "Failed to retrieve pack", 500)
	}

	if pack == nil {
		return nil, utils.ErrNotFound
	}

	return pack, nil
}

// GetPackBySKU retrieves a pack by SKU
func (s *PackService) GetPackBySKU(ctx context.Context, sku string) (*domain.SubscriptionPack, error) {
	pack, err := s.packRepo.GetBySKU(ctx, sku)
	if err != nil {
		return nil, utils.WrapError(err, "GET_ERROR", "Failed to retrieve pack", 500)
	}

	if pack == nil {
		return nil, utils.ErrNotFound
	}

	return pack, nil
}

// UpdatePack updates pack information
func (s *PackService) UpdatePack(ctx context.Context, id int64, req *dto.SubscriptionPackUpdateRequest) (*domain.SubscriptionPack, error) {
	pack, err := s.packRepo.GetByID(ctx, id)
	if err != nil {
		return nil, utils.WrapError(err, "UPDATE_ERROR", "Failed to retrieve pack", 500)
	}

	if pack == nil {
		return nil, utils.ErrNotFound
	}

	// Update fields
	if req.Name != "" {
		pack.Name = req.Name
	}
	if req.Description != "" {
		pack.Description = req.Description
	}
	if req.SKU != "" {
		// Check if new SKU already exists
		if req.SKU != pack.SKU {
			existingPack, err := s.packRepo.GetBySKU(ctx, req.SKU)
			if err != nil {
				return nil, utils.WrapError(err, "UPDATE_ERROR", "Failed to check SKU", 500)
			}
			if existingPack != nil {
				return nil, utils.NewError("SKU_EXISTS", "SKU already exists", 409)
			}
		}
		pack.SKU = req.SKU
	}
	if req.Price > 0 {
		pack.Price = req.Price
	}
	if req.ValidityMonths > 0 {
		pack.ValidityMonths = req.ValidityMonths
	}

	if err := s.packRepo.Update(ctx, pack); err != nil {
		return nil, utils.WrapError(err, "UPDATE_ERROR", "Failed to update pack", 500)
	}

	return pack, nil
}

// DeletePack soft deletes a pack
func (s *PackService) DeletePack(ctx context.Context, id int64) error {
	pack, err := s.packRepo.GetByID(ctx, id)
	if err != nil {
		return utils.WrapError(err, "DELETE_ERROR", "Failed to retrieve pack", 500)
	}

	if pack == nil {
		return utils.ErrNotFound
	}

	if err := s.packRepo.Delete(ctx, id); err != nil {
		return utils.WrapError(err, "DELETE_ERROR", "Failed to delete pack", 500)
	}

	return nil
}

// ListPacks retrieves a paginated list of packs
func (s *PackService) ListPacks(ctx context.Context, page, limit int) ([]*domain.SubscriptionPack, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	packs, total, err := s.packRepo.List(ctx, page, limit)
	if err != nil {
		return nil, 0, utils.WrapError(err, "LIST_ERROR", "Failed to list packs", 500)
	}

	return packs, total, nil
}
