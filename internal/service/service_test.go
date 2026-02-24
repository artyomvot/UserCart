package service

import (
	"ProductCartService/internal/model"
	productclient "ProductCartService/internal/productClient"
	"ProductCartService/internal/service/mocks"
	"context"
	"errors"
	"testing"

	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/require"
)

func TestAddProduct_Success(t *testing.T) {
	ctrl := minimock.NewController(t)
	defer ctrl.Finish()

	repoMock := mocks.NewRepositoryMock(ctrl)
	clientMock := mocks.NewProductClientMock(ctrl)
	service := NewService(repoMock, clientMock)

	ctx := context.Background()

	clientMock.GetProductInfoMock.Expect(ctx, int64(123)).Return(
		&productclient.ClientResponse{Name: "test", Price: 100}, nil,
	)
	repoMock.AddProductMock.Expect(ctx, int64(1), int64(123), uint16(2)).Return(nil)

	err := service.AddProduct(ctx, 1, 123, 2)
	require.NoError(t, err)
}

func TestAddProduct_InvalidInput(t *testing.T) {
	ctrl := minimock.NewController(t)
	defer ctrl.Finish()

	repoMock := mocks.NewRepositoryMock(ctrl)
	clientMock := mocks.NewProductClientMock(ctrl)
	service := NewService(repoMock, clientMock)

	ctx := context.Background()

	tests := []struct {
		name    string
		userID  int64
		skuID   int64
		count   uint16
		wantErr bool
	}{
		{
			name:    "negative userID",
			userID:  -1,
			skuID:   123,
			count:   2,
			wantErr: true,
		},
		{
			name:    "negative skuID",
			userID:  1,
			skuID:   -123,
			count:   2,
			wantErr: true,
		},
		{
			name:    "zero count",
			userID:  1,
			skuID:   123,
			count:   0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.AddProduct(ctx, tt.userID, tt.skuID, tt.count)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestAddProduct_ProductNotFound(t *testing.T) {
	ctrl := minimock.NewController(t)
	defer ctrl.Finish()

	repoMock := mocks.NewRepositoryMock(ctrl)
	clientMock := mocks.NewProductClientMock(ctrl)
	service := NewService(repoMock, clientMock)

	ctx := context.Background()

	clientMock.GetProductInfoMock.Expect(ctx, int64(999)).Return(nil, errors.New("not found"))

	err := service.AddProduct(ctx, 1, 999, 2)
	require.Error(t, err)
}

func TestDeleteProduct_Success(t *testing.T) {
	ctrl := minimock.NewController(t)
	defer ctrl.Finish()

	repoMock := mocks.NewRepositoryMock(ctrl)
	clientMock := mocks.NewProductClientMock(ctrl)
	service := NewService(repoMock, clientMock)

	ctx := context.Background()

	repoMock.DeleteProductMock.Expect(ctx, int64(1), int64(123)).Return(nil)

	err := service.DeleteProduct(ctx, 1, 123)
	require.NoError(t, err)
}

func TestDeleteProduct_InvalidInput(t *testing.T) {
	ctrl := minimock.NewController(t)
	defer ctrl.Finish()

	repoMock := mocks.NewRepositoryMock(ctrl)
	clientMock := mocks.NewProductClientMock(ctrl)
	service := NewService(repoMock, clientMock)

	ctx := context.Background()

	tests := []struct {
		name    string
		userID  int64
		skuID   int64
		wantErr bool
	}{
		{
			name:    "negative userID",
			userID:  -1,
			skuID:   123,
			wantErr: true,
		},
		{
			name:    "negative skuID",
			userID:  1,
			skuID:   -123,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.DeleteProduct(ctx, tt.userID, tt.skuID)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestClearCart_Success(t *testing.T) {
	ctrl := minimock.NewController(t)
	defer ctrl.Finish()

	repoMock := mocks.NewRepositoryMock(ctrl)
	clientMock := mocks.NewProductClientMock(ctrl)
	service := NewService(repoMock, clientMock)

	ctx := context.Background()

	repoMock.ClearCartMock.Expect(ctx, int64(1)).Return(nil)

	err := service.ClearCart(ctx, 1)
	require.NoError(t, err)
}

func TestClearCart_InvalidInput(t *testing.T) {
	ctrl := minimock.NewController(t)
	defer ctrl.Finish()

	repoMock := mocks.NewRepositoryMock(ctrl)
	clientMock := mocks.NewProductClientMock(ctrl)
	service := NewService(repoMock, clientMock)

	ctx := context.Background()

	err := service.ClearCart(ctx, -1)
	require.Error(t, err)
}

func TestGetCart_Success(t *testing.T) {
	ctrl := minimock.NewController(t)
	defer ctrl.Finish()

	repoMock := mocks.NewRepositoryMock(ctrl)
	clientMock := mocks.NewProductClientMock(ctrl)
	service := NewService(repoMock, clientMock)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cart := &model.Cart{
		User: 1,
		ProductInfo: map[int64]*model.Product{
			123: {Sku: 123, Count: 2},
			456: {Sku: 456, Count: 1},
		},
	}

	repoMock.GetCartMock.Expect(ctx, int64(1)).Return(cart, nil)

	clientMock.GetProductInfoMock.Set(func(ctx context.Context, sku int64) (*productclient.ClientResponse, error) {
		if sku == 123 {
			return &productclient.ClientResponse{Name: "test1", Price: 100}, nil
		}
		if sku == 456 {
			return &productclient.ClientResponse{Name: "test2", Price: 200}, nil
		}
		return nil, errors.New("not found")
	})

	result, err := service.GetCart(ctx, 1)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, int64(400), result.TotalPrice)
	require.Equal(t, "test1", result.ProductInfo[123].Name)
	require.Equal(t, int64(100), result.ProductInfo[123].Price)
	require.Equal(t, "test2", result.ProductInfo[456].Name)
	require.Equal(t, int64(200), result.ProductInfo[456].Price)
}

func TestGetCart_EmptyCart(t *testing.T) {
	ctrl := minimock.NewController(t)
	defer ctrl.Finish()

	repoMock := mocks.NewRepositoryMock(ctrl)
	clientMock := mocks.NewProductClientMock(ctrl)
	service := NewService(repoMock, clientMock)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cart := &model.Cart{
		User:        1,
		ProductInfo: map[int64]*model.Product{},
	}

	repoMock.GetCartMock.Expect(ctx, int64(1)).Return(cart, nil)

	_, err := service.GetCart(ctx, 1)
	require.Error(t, err)
}

func TestGetCart_InvalidInput(t *testing.T) {
	ctrl := minimock.NewController(t)
	defer ctrl.Finish()

	repoMock := mocks.NewRepositoryMock(ctrl)
	clientMock := mocks.NewProductClientMock(ctrl)
	service := NewService(repoMock, clientMock)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	_, err := service.GetCart(ctx, -1)
	require.Error(t, err)
}

func TestGetCart_ProductServiceError(t *testing.T) {
	ctrl := minimock.NewController(t)
	defer ctrl.Finish()

	repoMock := mocks.NewRepositoryMock(ctrl)
	clientMock := mocks.NewProductClientMock(ctrl)
	service := NewService(repoMock, clientMock)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cart := &model.Cart{
		User: 1,
		ProductInfo: map[int64]*model.Product{
			123: {Sku: 123, Count: 2},
		},
	}

	repoMock.GetCartMock.Expect(ctx, int64(1)).Return(cart, nil)

	clientMock.GetProductInfoMock.Set(func(ctx context.Context, sku int64) (*productclient.ClientResponse, error) {
		return nil, errors.New("product service error")
	})

	_, err := service.GetCart(ctx, 1)
	require.Error(t, err)
}
