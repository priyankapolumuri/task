package service_Mock

import (
	"log"
	"sample/mock/dto_Mock"
	"sample/mock/repo_Mock"
)

func RegisterUser(user dto_Mock.UserData) dto_Mock.UserData {

	log.Println("⚙️ Service Layer Hit")

	return repo_Mock.SaveUser(user)
}
