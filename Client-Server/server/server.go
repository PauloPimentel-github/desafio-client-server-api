package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	_ "modernc.org/sqlite" // Importa o driver sem CGO
)

type Cambio struct {
	UsdBrl UsdBrl `json:"USDBRL"`
}

type UsdBrl struct {
	Code       string `json:"-"`
	Codein     string `json:"-"`
	Name       string `json:"-"`
	High       string `json:"-"`
	Low        string `json:"-"`
	VarBid     string `json:"-"`
	PctChange  string `json:"-"`
	Bid        string `json:"bid"`
	Ask        string `json:"-"`
	Timestamp  string `json:"-"`
	CreateDate string `json:"-"`
}

// URL da API de câmbio.
const url = "https://economia.awesomeapi.com.br/json/last/USD-BRL"

// DSN para o banco de dados SQLite.
const database = "goexpert.db"

func main() {
	http.HandleFunc("/cotacao", buscaCambioHandler)
	http.ListenAndServe(":8080", nil)
}

// buscaCambioHandler lida com as requisições para buscar a cotação do dólar.
func buscaCambioHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/cotacao" {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	contextHttp, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(contextHttp, "GET", url, nil)
	if err != nil {
		log.Panic(err)
		return
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Panic(err)
		return
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Panic("Erro ao ler slice de bytes")
		return
	}
	var cambio Cambio
	err = json.Unmarshal(body, &cambio)
	if err != nil {
		log.Panic("Erro ao fazer Unmarshal da resposta para objeto do tipo Cambio")
		return
	}

	db, err := sql.Open("sqlite", database)
	if err != nil {
		log.Panic("Error ao abrir a conexão com o banco: ", err)
		return
	}

	log.Println("Conexão com o banco de dados estabelecida.")
	defer db.Close()

	contextDatabase, cancelDatabase := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancelDatabase()

	createTable(db)
	insertCambio(contextDatabase, db, cambio.UsdBrl.Bid)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(cambio.UsdBrl.Bid)
}

// insertCambio insere um novo cambio na tabela 'cambios'.
func insertCambio(_ context.Context, db *sql.DB, cambio string) error {
	// Prepara a query para evitar injeção de SQL.
	stmt, err := db.Prepare("INSERT INTO cambios(cambio) VALUES(?)")
	if err != nil {
		return fmt.Errorf("erro ao preparar a inserção: %w", err)
	}
	defer stmt.Close()

	_, err = stmt.Exec(cambio)
	if err != nil {
		return fmt.Errorf("erro ao executar a inserção: %w", err)
	}
	return nil
}

// createTable cria a tabela 'cambios' se ela não existir.
func createTable(db *sql.DB) error {
	sqlStmt := `
	CREATE TABLE IF NOT EXISTS cambios (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		bid TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`
	_, err := db.Exec(sqlStmt)
	if err != nil {
		return fmt.Errorf("erro ao criar a tabela: %w", err)
	}
	fmt.Println("Tabela 'cambios' verificada/criada com sucesso.")
	return nil
}
