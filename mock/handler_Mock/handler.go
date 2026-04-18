package handler_Mock

import (
	"encoding/json"
	"log"
	"net/http"
	"sample/mock/dto_Mock"
	"sample/mock/service_Mock"
)

func HandlerMock(w http.ResponseWriter, r *http.Request) {

	log.Println("🔥 HANDLER HIT")

	if r.Method != http.MethodPost {
		http.Error(w, "Use POST method", http.StatusMethodNotAllowed)
		return
	}

	var user dto_Mock.UserData

	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		log.Println("❌ JSON ERROR:", err)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// ✅ VS CODE OUTPUT
	log.Println("✅ DATA RECEIVED:", user)

	result := service_Mock.RegisterUser(user)

	log.Println("✅ FINAL RESULT:", result)

	// ✅ THUNDER OUTPUT
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
