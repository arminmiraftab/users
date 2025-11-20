package infrastructure

import (
	"encoding/json"
	"fmt"
	"os"
	"test/internal/domain/model"
)

type InputData struct {
	User      model.InputUser      `json:"users"`
	Addresses []model.InputAddress `json:"addresses"`
}

func LoadInput(path string) (*InputData, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open input file: %w", err)
	}
	defer f.Close()
	var data InputData
	decoder := json.NewDecoder(f)
	if err := decoder.Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to decode input file: %w", err)
	}
	return &data, nil
}
