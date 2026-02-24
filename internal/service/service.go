package service

import (
	"ProductCartService/internal/model"
	productclient "ProductCartService/internal/productClient"
	errgroup "ProductCartService/pkg/errGroup"
	"context"
	"fmt"
	"sync"
)

type Repository interface {
	AddProduct(ctx context.Context, userID int64, skuID int64, count uint16) error
	DeleteProduct(ctx context.Context, userID int64, skuID int64) error
	ClearCart(ctx context.Context, userID int64) error
	GetCart(ctx context.Context, userID int64) (*model.Cart, error)
}
type ProductClient interface {
	GetProductInfo(ctx context.Context, sku int64) (*productclient.ClientResponse, error)
}

type Service struct {
	repository Repository
	client     ProductClient
}

func NewService(repository Repository, client ProductClient) *Service {
	return &Service{
		repository: repository,
		client:     client,
	}
}

func (s *Service) AddProduct(ctx context.Context, user int64, sku int64, count uint16) error {
	if user < 1 || sku < 1 {
		return fmt.Errorf("add product: invalid user(%d) or sku(%d)", user, sku)
	}
	if count == 0 {
		return fmt.Errorf("add product: count cannot be zero for user %d sku %d", user, sku)
	}
	_, err := s.client.GetProductInfo(ctx, sku)
	if err != nil {
		return fmt.Errorf("add product: failed to get product info for sku %d: %w", sku, err)
	}

	return s.repository.AddProduct(ctx, user, sku, count)
}

func (s *Service) DeleteProduct(ctx context.Context, user int64, sku int64) error {
	if user < 1 || sku < 1 {
		return fmt.Errorf("delete product: invalid user(%d) or sku(%d)", user, sku)
	}
	return s.repository.DeleteProduct(ctx, user, sku)
}

func (s *Service) ClearCart(ctx context.Context, user int64) error {
	if user < 1 {
		return fmt.Errorf("clear cart: invalid user id %d", user)
	}
	return s.repository.ClearCart(ctx, user)
}

func (s *Service) GetCart(ctx context.Context, user int64) (*model.Cart, error) {
	if user < 1 {
		return nil, fmt.Errorf("get cart: invalid user id %d", user)
	}

	cart, err := s.repository.GetCart(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("get cart: failed to get cart from repo for user %d: %w", user, err)
	}
	if len(cart.ProductInfo) == 0 {
		return nil, fmt.Errorf("get cart: cart for user %d not found or empty", user)
	}

	g, ctx := errgroup.WithContext(ctx)
	mu := sync.Mutex{}

	for sku, product := range cart.ProductInfo {
		sku := sku
		product := product

		g.Go(func() error {
			resp, err := s.client.GetProductInfo(ctx, sku)
			if err != nil {
				return fmt.Errorf("failed to get product info for sku %d: %w", sku, err)
			}

			mu.Lock()
			product.Name = resp.Name
			product.Price = resp.Price
			mu.Unlock()

			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, fmt.Errorf("get cart: failed to get product info: %w", err)
	}

	cart.TotalPrice = 0
	for _, product := range cart.ProductInfo {
		cart.TotalPrice += product.Price * int64(product.Count)
	}

	return cart, nil
}
