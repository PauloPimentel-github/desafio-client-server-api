package main

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", "http://localhost:8080/cotacao", nil)
	if err != nil {
		panic(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer res.Body.Close()

	var bid string
	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Panic("Erro ao ler slice de bytes")
		return
	}

	err = json.Unmarshal(body, &bid)
	if err != nil {
		log.Panic("Erro ao fazer Unmarshal da resposta para objeto do tipo Cambio:", err)
		return
	}

	//criar arquivo
	f, err := os.Create("cotacao.txt")
	if err != nil {
		log.Panic("Erro ao criar arquivo", err)
	}

	//escrita no arquivo
	_, err = f.WriteString("Dólar:" + bid)
	if err != nil {
		log.Panic("Erro ao escrever no arquivo")
	}
	defer f.Close()
}
