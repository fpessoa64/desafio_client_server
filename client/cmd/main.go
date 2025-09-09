package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/fpessoa64/desafio_client_server.git/client/internal/service/cotacao"
)

const (
	apiUrl = "http://server:8080/cotacao"
	file   = "cotacao.txt"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	service := cotacao.NewCotacaoService()
	valor, err := service.BuscarCotacao(ctx, apiUrl)
	if err != nil {
		log.Println("Erro ao buscar cotação:", err)
		os.Exit(1)
	}

	log.Println("Cotação do dólar:", valor)

	// Salvar cotação em arquivo
	if err := service.SalvarCotacao(valor, file); err != nil {
		log.Println("Erro ao salvar cotação:", err)
		os.Exit(1)
	}

	log.Println("Cotação salva em", file)
}
