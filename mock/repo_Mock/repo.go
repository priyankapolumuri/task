package repo_Mock

import (
	"log"
	"sample/mock/dto_Mock"
)

func SaveUser(user dto_Mock.UserData) dto_Mock.UserData {

	log.Println("📦 Repository Layer Hit")

	return user
}
