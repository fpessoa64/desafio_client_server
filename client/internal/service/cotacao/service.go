package cotacao

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type CotacaoService interface {
	BuscarCotacao(ctx context.Context, url string) (string, error)
	SalvarCotacao(valor string, path string) error
}

type cotacaoService struct{}

func NewCotacaoService() CotacaoService {
	return &cotacaoService{}
}

func (s *cotacaoService) BuscarCotacao(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	bid, ok := result["bid"]
	if !ok {
		return "", err
	}
	return bid, nil
}

func (s *cotacaoService) SalvarCotacao(valor string, path string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.WriteString(fmt.Sprintf("Dolar: %s\n", valor))
	return err
}
