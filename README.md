## 🚀💻 Desafio Client-Server API

![Go](https://img.shields.io/badge/go-%2300ADD8.svg?style=for-the-badge&logo=go&logoColor=white)

<p>Este projeto é a solução para o desafio do Módulo de Banco de Dados do curso Go Expert da Full Cycle. Ele implementa uma arquitetura client-server em Go para obter a cotação do dólar, persistir os dados em um banco de dados SQLite e salvar o resultado em um arquivo local.</p>

---

### ✨ Destaques da Solução

A solução foi desenvolvida com foco em demonstrar proficiência nos seguintes conceitos-chave de Go:

* **API Client-Server:** Arquitetura para comunicação entre duas aplicações, onde o `client.go` solicita dados e o `server.go` atende a requisição, servindo como uma API interna.
* **Contextos para Controle de Tempo:** O uso do pacote `context` foi fundamental para gerenciar timeouts e garantir que as operações de requisição externa e persistência de dados não excedam os limites de tempo definidos, demonstrando resiliência e controle de fluxo.
* **Banco de Dados SQLite:** A aplicação utiliza um banco de dados SQLite para persistir as cotações, seguindo a boa prática de separar a lógica de negócio do armazenamento de dados.
* **Consumo de APIs Externas:** O `server.go` consome uma API externa, simulando um cenário real onde é necessário integrar com serviços de terceiros.
* **Manipulação de Arquivos:** O `client.go` demonstra a capacidade de manipular arquivos, salvando a cotação recebida em um formato específico, conforme solicitado.

---

### ⚙️ Tecnologias Utilizadas

* **Linguagem de Programação:** Go
* **Frameworks/Bibliotecas:**
    * `net/http`: Para a criação do servidor e do cliente HTTP.
    * `context`: Para o controle de timeouts.
    * `database/sql`: Para a interface com o banco de dados.
    * `go-sqlite3`: Driver para SQLite.
* **API Externa:** `https://economia.awesomeapi.com.br/json/last/USD-BRL`

---

### 🎯 Requisitos do Desafio

* **1. Comunicação Client-Server:** O `client.go` envia uma requisição `GET` para o `server.go` no endpoint `/cotacao`, solicitando o valor da cotação do dólar.
* **2. Consumo da API de Cotação:** O `server.go` realiza uma requisição para a AwesomeAPI e retorna o valor do câmbio (campo "bid") em JSON.
* **3. Persistência de Dados (Server-side):**
    * **Contexto de Cotação:** Timeout máximo de **200ms** para a requisição à API externa.
    * **Contexto de Banco de Dados:** Timeout máximo de **10ms** para a persistência dos dados no banco SQLite.
* **4. Recebimento da Cotação (Client-side):**
    * **Contexto de Requisição:** O `client.go` tem um timeout de **300ms** para receber a resposta do servidor.
    * **Processamento da Resposta:** O cliente recebe apenas o valor do campo "bid".
* **5. Tratamento de Erros com Contextos:** Todos os três contextos estão configurados para retornar erro em seus logs caso o tempo de execução seja insuficiente.
* **6. Geração de Arquivo:** O `client.go` salva a cotação em um arquivo chamado `cotacao.txt` no formato `Dólar: {valor}`.
* **7. Endpoint e Porta:** O endpoint é `/cotacao` e a porta do servidor é `8080`.

---

### 🏁 Como Executar o Projeto

1.  Clone o repositório:
    ```bash
    git clone https://github.com/PauloPimentel-github/desafio-client-server-api.git
    cd seu-repositorio
    ```

2.  Inicie o servidor em um terminal:
    ```bash
    go run server.go
    ```

3.  Em outro terminal, execute o cliente:
    ```bash
    go run client.go
    ```

## Curso Go Expert (Full Cycle)
<p>Feito com ♥ by Paulo H.G Pimentel</p>