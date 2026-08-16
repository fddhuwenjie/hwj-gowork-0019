package main

import (
	"log"
	"net/http"

	"stage-load-service/internal/httpapi"
	"stage-load-service/internal/service"
	"stage-load-service/internal/storage"
)

func main() {
	store := storage.NewMemoryStore()
	svc := service.NewService(store)
	handler := httpapi.NewHandler(svc)

	log.Println("舞台吊杆载荷复核服务启动于 :8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal(err)
	}
}
