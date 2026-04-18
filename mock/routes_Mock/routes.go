package routes_Mock

import (
	"log"
	"net/http"
	"sample/mock/handler_Mock"
)

func RegisterRoutes(mux *http.ServeMux) {

	log.Println("✅ ROUTES REGISTERED")

	mux.HandleFunc("/auth/register", handler_Mock.HandlerMock)
}
