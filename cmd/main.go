package main

import (
	"ProductCartService/internal/handlers"
	"ProductCartService/internal/middleware"
	productclient "ProductCartService/internal/productClient"
	"ProductCartService/internal/repository"
	"ProductCartService/internal/service"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	repo := repository.New(25)
	productClient := productclient.NewClient("http://route256.pavl.uk:8080", "testtoken")
	defer productClient.Stop()

	productService := service.NewService(repo, productClient)
	server := handlers.NewServer(productService)

	http.HandleFunc("POST /user/{user_id}/cart/{sku_id}", middleware.Logger(server.AddProduct))
	http.HandleFunc("DELETE /user/{user_id}/cart/{sku_id}", middleware.Logger(server.DeleteProduct))
	http.HandleFunc("DELETE /user/{user_id}/cart", middleware.Logger(server.ClearCart))
	http.HandleFunc("GET /user/{user_id}/cart", middleware.Logger(server.GetCart))

	srv := &http.Server{
		Addr:    ":8082",
		Handler: nil,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Println("Сервер запущен на порту 8082")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Ошибка сервера: %v", err)
		}
	}()

	<-quit
	log.Println("Получен сигнал остановки, завершаю работу...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Ошибка при остановке сервера: %v", err)
	}

	log.Println("Сервер остановлен")
}
