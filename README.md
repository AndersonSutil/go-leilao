# Sistema de Leilões - Fechamento Automático

Este projeto é um sistema de leilões que utiliza Goroutines para o fechamento automático após um período pré-determinado.

## Tecnologias
- Go
- MongoDB
- Docker & Docker Compose

## Configuração

O tempo de duração de cada leilão pode ser configurado através da variável de ambiente `AUCTION_DURATION`.

As variáveis de ambiente estão localizadas no arquivo `cmd/auction/.env`:

- `AUCTION_DURATION`: Define a duração do leilão (ex: `1m`, `2h`, `30s`). Padrão: `5m`.
- `MONGODB_URL`: URL de conexão com o MongoDB.
- `MONGODB_DB`: Nome do banco de dados.

## Como Rodar

### Pré-requisitos
- Docker instalado

### Execução

Para iniciar o projeto, execute:

```bash
docker-compose up -d
```

A API estará disponível em `http://localhost:8080`.

## Endpoints Principais

- `POST /auction`: Cria um novo leilão.
- `GET /auction`: Lista todos os leilões.
- `GET /auction/:auctionId`: Detalhes de um leilão específico.
- `POST /bid`: Realiza um lance em um leilão ativo.

## Fechamento Automático

Ao criar um leilão, uma Goroutine é iniciada em background. Ela aguarda o tempo definido em `AUCTION_DURATION` e, após esse período, atualiza o status do leilão para "Completed" (fechado) no banco de dados.
