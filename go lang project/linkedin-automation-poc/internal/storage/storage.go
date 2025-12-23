package storage

import (
	"encoding/json"
	"os"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

type Storage struct {
	file string
}

func New(file string) *Storage {
	return &Storage{file: file}
}

func (s *Storage) Save(page *rod.Page) {
	cookies := page.MustCookies()
	data, _ := json.Marshal(cookies)
	_ = os.WriteFile(s.file, data, 0644)
}

func (s *Storage) Load(page *rod.Page) error {
	data, err := os.ReadFile(s.file)
	if err != nil {
		return err
	}

	var cookies []*proto.NetworkCookieParam
	_ = json.Unmarshal(data, &cookies)
	page.SetCookies(cookies)
	return nil
}
