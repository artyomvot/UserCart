package repository

import (
	"ProductCartService/internal/model"
	"context"
	"errors"
	"sync"
)

type Storage map[int64]*model.Cart

type Repository struct {
	mu      sync.RWMutex
	storage Storage
}

func New(cap int64) *Repository {
	return &Repository{
		storage: make(Storage, cap),
		mu:      sync.RWMutex{},
	}
}

func (r *Repository) AddProduct(ctx context.Context, user int64, sku int64, count uint16) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if user < 1 || sku < 1 {
		return errors.New("Invalid info about product or user")
	}
	if count == 0 {
		return errors.New("count cannot be zero")
	}
	cart, ok := r.storage[user]

	if !ok {
		newCart := model.Cart{
			User:        user,
			ProductInfo: make(map[int64]*model.Product),
		}

		r.storage[user] = &newCart
		cart = r.storage[user]
	}

	_, ok = cart.ProductInfo[sku]

	if !ok {
		cart.ProductInfo[sku] = &model.Product{
			Sku:   sku,
			Count: count,
		}
	} else {
		cart.ProductInfo[sku].Count += count
	}

	return nil
}

func (r *Repository) DeleteProduct(ctx context.Context, user int64, sku int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if user < 1 || sku < 1 {
		return errors.New("Invalid info about product or user")
	}

	cart, ok := r.storage[user]

	if !ok {
		return nil
	}

	_, ok = cart.ProductInfo[sku]

	if ok {
		delete(cart.ProductInfo, sku)
		return nil
	}

	return nil
}

func (r *Repository) ClearCart(ctx context.Context, user int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if user < 1 {
		return errors.New("userID must be defined")
	}
	_, ok := r.storage[user]
	if !ok {
		return nil
	}
	delete(r.storage, user)
	return nil
}

func (r *Repository) GetCart(ctx context.Context, user int64) (*model.Cart, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	cart, ok := r.storage[user]
	if !ok {
		return nil, nil
	}
	return cart, nil
}
