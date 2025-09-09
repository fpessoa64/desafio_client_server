package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/fpessoa64/desafio_client_server.git/server/internal/types"
	_ "github.com/mattn/go-sqlite3"
)

const (
	apiURL         = "https://economia.awesomeapi.com.br/json/last/USD-BRL"
	requestTimeout = 200 * time.Millisecond
	dbTimeout      = 10 * time.Millisecond
)

func createError(message string) []byte {
	data, _ := json.Marshal(types.ErrorResponse{Message: message})
	return data
}

func CotacaoHandler(w http.ResponseWriter, r *http.Request) {

	db, err := sql.Open("sqlite3", "cotacoes.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctxAPI, cancelAPI := context.WithTimeout(r.Context(), requestTimeout)
	defer cancelAPI()

	token := os.Getenv("token")
	if token == "" {
		log.Println("Token não encontrado nas variáveis de ambiente")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(createError("Token não encontrado"))
		return
	}

	api := apiURL + "?token=" + token
	req, err := http.NewRequestWithContext(ctxAPI, "GET", api, nil)
	if err != nil {
		log.Println("Erro ao criar request API:", err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(createError("Erro ao criar request API: " + err.Error()))
		return
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Println("Erro ao chamar API:", err)
		w.WriteHeader(http.StatusGatewayTimeout)
		w.Write(createError("Erro ao chamar API: " + err.Error()))
		return
	}
	defer resp.Body.Close()

	var cotacao types.CotacaoResponse
	if err := json.NewDecoder(resp.Body).Decode(&cotacao); err != nil {
		log.Println("Erro ao decodificar JSON:", err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Header().Set("Content-Type", "application/json")
		w.Write(createError("Erro ao decodificar JSON: " + err.Error()))
		return
	}

	ctxDB, cancelDB := context.WithTimeout(context.Background(), dbTimeout)
	defer cancelDB()

	ch := make(chan error, 1)
	go func() {
		_, err := db.ExecContext(ctxDB, "INSERT INTO cotacoes (bid) VALUES (?)", cotacao.USDBRL.Bid)
		ch <- err
	}()

	select {
	case err := <-ch:
		if err != nil {
			log.Println("Erro ao salvar no banco:", err)
			w.WriteHeader(http.StatusInternalServerError)
			w.Header().Set("Content-Type", "application/json")
			w.Write(createError(err.Error()))
			return
		}
	case <-ctxDB.Done():
		log.Println("Timeout ao salvar no banco")
		w.WriteHeader(http.StatusGatewayTimeout)
		w.Header().Set("Content-Type", "application/json")
		w.Write(createError("Timeout ao salvar no banco"))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"bid": cotacao.USDBRL.Bid})
}
