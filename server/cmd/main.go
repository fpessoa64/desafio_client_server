package main

import (
	"database/sql"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/fpessoa64/desafio_client_server.git/server/internal/handlers"
	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
)

const (
	port        = ":8080"
	logFilePath = "./server/logs/server.log"
)

func main() {
	logFile, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Fatalf("Erro ao abrir server.log: %v", err)
	}
	defer logFile.Close()
	multiWriter := io.MultiWriter(os.Stdout, logFile)
	log.SetOutput(multiWriter)

	err = godotenv.Load()
	if err != nil {
		log.Println("Arquivo .env não encontrado ou não pôde ser carregado")
	}
	// Inicializa banco SQLite
	db, err := sql.Open("sqlite3", "cotacoes.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS cotacoes (id INTEGER PRIMARY KEY, bid TEXT, created_at DATETIME DEFAULT CURRENT_TIMESTAMP)`)
	if err != nil {
		log.Fatal(err)
	}
	http.HandleFunc("/cotacao", handlers.CotacaoHandler)

	log.Println("Servidor rodando na porta 8080...")
	log.Fatal(http.ListenAndServe(port, nil))
}
