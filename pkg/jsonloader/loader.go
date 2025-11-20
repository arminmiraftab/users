package jsonloader

import (
	"encoding/json"
	"os"
	entity "test/internal/domain/model"
)

//type InputData struct {
//	Users     []entity.InputUser    `json:"users"`
//	Addresses []entity.InputAddress `json:"addresses"`
//}

func LoadInput(path string) ([]entity.InputUser, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var users []entity.InputUser
	if err := json.NewDecoder(f).Decode(&users); err != nil {
		return nil, err
	}

	return users, nil
}
