package repository

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAddProduct(t *testing.T) {
	ctx := context.Background()
	repo := New(10)

	err := repo.AddProduct(ctx, 1, 123, 2)
	require.NoError(t, err)

	cart, err := repo.GetCart(ctx, 1)
	require.NoError(t, err)
	require.NotNil(t, cart)
	require.Contains(t, cart.ProductInfo, int64(123))
	require.Equal(t, uint16(2), cart.ProductInfo[123].Count)
}

func TestAddProduct_Twice(t *testing.T) {
	ctx := context.Background()
	repo := New(10)

	repo.AddProduct(ctx, 1, 123, 2)
	repo.AddProduct(ctx, 1, 123, 3)

	cart, _ := repo.GetCart(ctx, 1)
	require.Equal(t, uint16(5), cart.ProductInfo[123].Count)
}

func TestAddProduct_Invalid(t *testing.T) {
	ctx := context.Background()
	repo := New(10)

	err := repo.AddProduct(ctx, -1, 123, 2)
	require.Error(t, err)

	err = repo.AddProduct(ctx, 1, -123, 2)
	require.Error(t, err)

	err = repo.AddProduct(ctx, 1, 123, 0)
	require.Error(t, err)
}

func TestDeleteProduct(t *testing.T) {
	ctx := context.Background()
	repo := New(10)

	repo.AddProduct(ctx, 1, 123, 2)
	err := repo.DeleteProduct(ctx, 1, 123)
	require.NoError(t, err)

	cart, _ := repo.GetCart(ctx, 1)
	_, exists := cart.ProductInfo[123]
	require.False(t, exists)
}

func TestDeleteProduct_NotFound(t *testing.T) {
	ctx := context.Background()
	repo := New(10)

	err := repo.DeleteProduct(ctx, 1, 999)
	require.NoError(t, err)
}

func TestDeleteProduct_Invalid(t *testing.T) {
	ctx := context.Background()
	repo := New(10)

	err := repo.DeleteProduct(ctx, -1, 123)
	require.Error(t, err)

	err = repo.DeleteProduct(ctx, 1, -123)
	require.Error(t, err)
}

func TestClearCart(t *testing.T) {
	ctx := context.Background()
	repo := New(10)

	repo.AddProduct(ctx, 1, 123, 2)
	repo.AddProduct(ctx, 1, 456, 3)

	err := repo.ClearCart(ctx, 1)
	require.NoError(t, err)

	cart, _ := repo.GetCart(ctx, 1)
	require.Nil(t, cart)
}

func TestClearCart_NotFound(t *testing.T) {
	ctx := context.Background()
	repo := New(10)

	err := repo.ClearCart(ctx, 999)
	require.NoError(t, err)
}

func TestGetCart(t *testing.T) {
	ctx := context.Background()
	repo := New(10)

	repo.AddProduct(ctx, 1, 123, 2)
	cart, err := repo.GetCart(ctx, 1)

	require.NoError(t, err)
	require.NotNil(t, cart)
	require.Equal(t, int64(1), cart.User)
	require.Len(t, cart.ProductInfo, 1)
}

func TestGetCart_NotFound(t *testing.T) {
	ctx := context.Background()
	repo := New(10)

	cart, err := repo.GetCart(ctx, 999)
	require.NoError(t, err)
	require.Nil(t, cart)
}
