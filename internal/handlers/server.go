package handlers

import (
	"ProductCartService/internal/model"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type Service interface {
	AddProduct(ctx context.Context, user int64, sku int64, count uint16) error
	DeleteProduct(ctx context.Context, user int64, sku int64) error
	ClearCart(ctx context.Context, user int64) error
	GetCart(ctx context.Context, user int64) (*model.Cart, error)
}

type Server struct {
	service Service
}

func NewServer(service Service) *Server {
	return &Server{
		service: service,
	}
}

type AddProductRequest struct {
	Count uint16 `json:"count"`
}

type GetCartProduct struct {
	SkuID int64  `json:"sku_id"`
	Count uint16 `json:"count"`
	Name  string `json:"name"`
	Price uint32 `json:"price"`
}

type GetCartResponse struct {
	TotalPrice uint32           `json:"total_price"`
	Products   []GetCartProduct `json:"product"`
}

func (s *Server) AddProduct(w http.ResponseWriter, r *http.Request) {
	strU := r.PathValue("user_id")
	userID, err := strconv.ParseInt(strU, 10, 64)
	if err != nil || userID < 1 {
		w.WriteHeader(http.StatusBadRequest)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"error":"Invalid user ID"}`)
		return
	}

	strS := r.PathValue("sku_id")
	skuID, err := strconv.ParseInt(strS, 10, 64)
	if err != nil || skuID < 1 {
		w.WriteHeader(http.StatusBadRequest)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"error":"Invalid sku ID"}`)
		return
	}

	var req AddProductRequest
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"error":"Invalid count"}`)
		return
	}
	if req.Count < 1 {
		w.WriteHeader(http.StatusBadRequest)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"error":"Count must be at least 1"}`)
		return
	}

	err = s.service.AddProduct(r.Context(), userID, skuID, req.Count)
	if err != nil {
		if strings.Contains(err.Error(), "invalid") {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `{"error":"%s"}`, err.Error())
			return
		}
		if strings.Contains(err.Error(), "product info") {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprintf(w, `{"error":"%s"}`, err.Error())
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, `{"error":"Internal Error"}`)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"success":true}`)
}

func (s *Server) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	strU := r.PathValue("user_id")
	userID, err := strconv.ParseInt(strU, 10, 64)
	if err != nil || userID < 1 {
		w.WriteHeader(http.StatusBadRequest)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"error":"Invalid user ID"}`)
		return
	}

	strS := r.PathValue("sku_id")
	skuID, err := strconv.ParseInt(strS, 10, 64)
	if err != nil || skuID < 1 {
		w.WriteHeader(http.StatusBadRequest)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"error":"Invalid sku ID"}`)
		return
	}

	err = s.service.DeleteProduct(r.Context(), userID, skuID)
	if err != nil {
		if strings.Contains(err.Error(), "invalid") {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `{"error":"%s"}`, err.Error())
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, `{"error":"Internal Error"}`)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"success":true}`)
}

func (s *Server) ClearCart(w http.ResponseWriter, r *http.Request) {
	strU := r.PathValue("user_id")
	userID, err := strconv.ParseInt(strU, 10, 64)
	if err != nil || userID < 1 {
		w.WriteHeader(http.StatusBadRequest)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"error":"Invalid user ID"}`)
		return
	}

	err = s.service.ClearCart(r.Context(), userID)
	if err != nil {
		if strings.Contains(err.Error(), "invalid") {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `{"error":"%s"}`, err.Error())
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, `{"error":"Internal Error"}`)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"success":true}`)
}

func (s *Server) GetCart(w http.ResponseWriter, r *http.Request) {
	strU := r.PathValue("user_id")
	userID, err := strconv.ParseInt(strU, 10, 64)
	if err != nil || userID < 1 {
		w.WriteHeader(http.StatusBadRequest)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"error":"Invalid user ID"}`)
		return
	}

	cart, err := s.service.GetCart(r.Context(), userID)
	if err != nil {
		if strings.Contains(err.Error(), "invalid") {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `{"error":"%s"}`, err.Error())
			return
		}
		if strings.Contains(err.Error(), "not found") || strings.Contains(err.Error(), "empty") {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprintf(w, `{"error":"%s"}`, err.Error())
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, `{"error":"Internal Error"}`)
		return
	}

	res := GetCartResponse{
		TotalPrice: uint32(cart.TotalPrice),
		Products:   make([]GetCartProduct, 0, len(cart.ProductInfo)),
	}

	for _, item := range cart.ProductInfo {
		res.Products = append(res.Products, GetCartProduct{
			SkuID: item.Sku,
			Count: item.Count,
			Name:  item.Name,
			Price: uint32(item.Price),
		})
	}

	jsonData, err := json.Marshal(res)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"error":"Internal Error"}`)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_, err = w.Write(jsonData)
	if err != nil {
		log.Printf("GET /user/<user_id>/cart out failed: %s", err.Error())
		return
	}
}
