package main

import (
	"log"
	"net/http"

	"track-geometry-service/internal/httpapi"
	"track-geometry-service/internal/service"
	"track-geometry-service/internal/store"
)

func main() {
	st := store.NewMemoryStore()
	svc := service.NewService(st)
	router := httpapi.NewRouter(svc)

	log.Println("轨道几何测量复核服务启动，监听 :8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}
