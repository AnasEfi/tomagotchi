package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"tomagotchi/internal/handler"
	"tomagotchi/internal/repository"
	"tomagotchi/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://tomagotchi:secretpassword@localhost:5432/tomagotchi_db?sslmode=disable"
	}
	db, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Ошибка подключения к БД: %v", err)
	}
	defer db.Close()

	petRepo := repository.NewPetRepository(db)
	if err := petRepo.InitSchema(ctx); err != nil {
		log.Fatalf("Ошибка создания таблиц: %v", err)
	}

	petService := service.NewPetService(petRepo)
	petHandler := handler.NewPetHandler(petService)

	mux := http.NewServeMux()
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("./uploads"))))
	petHandler.RegisterRoutes(mux)

	fmt.Println("Сервер запущен на порту 8080")
	log.Fatal(http.ListenAndServe(":8080", mux))

}
