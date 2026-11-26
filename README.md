# Sistema de leilões com fechamento automático

API em Go para criar leilões e dar lances. Cada leilão criado agora é fechado sozinho depois de um tempo configurável, sem precisar de nenhuma ação manual.

## Como o fechamento funciona

Assim que um leilão é gravado no banco, o repositório (`internal/infra/database/auction/create_auction.go`) dispara uma goroutine para aquele leilão. Ela calcula o horário de término (momento da criação somado ao valor de `AUCTION_DURATION`), espera até lá e então atualiza o status do leilão no MongoDB para `Completed` (fechado).

A requisição de criação não fica esperando por isso: a resposta volta na hora e o fechamento acontece em segundo plano. O update só mexe em leilões que ainda estão abertos, então ele não sobrescreve nada caso o leilão já tenha sido fechado.

Os status retornados pela API são:

| Valor | Status |
| --- | --- |
| `0` | Aberto (`Active`) |
| `1` | Fechado (`Completed`) |

## Pré-requisitos

- Docker e Docker Compose
- Go 1.20 ou mais recente, apenas se quiser rodar os testes fora do Docker

## Variáveis de ambiente

As variáveis ficam em `cmd/auction/.env`, que é usado tanto pela aplicação quanto pelo Docker Compose.

| Variável | Exemplo | Para que serve |
| --- | --- | --- |
| `AUCTION_DURATION` | `20s` | Tempo de vida do leilão. Quando ele passa, o leilão é fechado automaticamente. |
| `AUCTION_INTERVAL` | `20s` | Tempo usado na validação dos lances. Lances recebidos depois desse prazo são ignorados. |
| `BATCH_INSERT_INTERVAL` | `20s` | Intervalo para gravar os lances acumulados em lote. |
| `MAX_BATCH_SIZE` | `4` | Quantidade de lances que dispara a gravação do lote. |
| `MONGODB_URL` | `mongodb://admin:admin@mongodb:27017/auctions?authSource=admin` | Endereço de conexão com o MongoDB. |
| `MONGODB_DB` | `auctions` | Nome do banco usado pela aplicação. |

### Configurando o tempo do leilão

`AUCTION_DURATION` aceita qualquer valor no formato de duração do Go, por exemplo `30s`, `5m`, `1h` ou `1h30m`. Se a variável estiver vazia ou com um valor inválido, o leilão dura 5 minutos.

Recomendo deixar `AUCTION_DURATION` e `AUCTION_INTERVAL` com o mesmo valor. Assim, o momento em que o leilão para de aceitar lances bate com o momento em que ele aparece como fechado.

Para mudar o tempo, basta editar o `.env`:

```env
AUCTION_INTERVAL=1m
AUCTION_DURATION=1m
```

Depois disso, suba os containers de novo para que o novo valor seja carregado.

## Rodando o projeto

Na raiz do projeto:

```bash
docker compose up --build
```

A API fica disponível em `http://localhost:8080` e o MongoDB em `localhost:27017`.

Para derrubar tudo:

```bash
docker compose down
```

## Testando na prática

Crie um leilão:

```bash
curl -i -X POST http://localhost:8080/auction \
  -H "Content-Type: application/json" \
  -d '{
    "product_name": "Celular",
    "category": "Eletrônicos",
    "description": "Celular seminovo com caixa e carregador",
    "condition": 1
  }'
```

Logo depois de criar, consulte os leilões fechados. O que você acabou de criar ainda não deve aparecer na lista:

```bash
curl "http://localhost:8080/auction?status=1"
```

Espere o tempo definido em `AUCTION_DURATION` e repita a consulta. Agora ele deve aparecer, com `"status": 1`.

Se preferir acompanhar um leilão específico, pegue o `id` dele na listagem e consulte direto:

```bash
curl http://localhost:8080/auction/<id-do-leilao>
```

Um detalhe: `GET /auction?status=0` não filtra só os abertos. Hoje esse valor devolve todos os leilões, abertos e fechados.

### Rotas disponíveis

| Método | Rota | Descrição |
| --- | --- | --- |
| `POST` | `/auction` | Cria um leilão |
| `GET` | `/auction` | Lista leilões. `status` é obrigatório (`1` traz os fechados, `0` traz todos). `category` é opcional |
| `GET` | `/auction/:auctionId` | Busca um leilão pelo id |
| `GET` | `/auction/winner/:auctionId` | Mostra o lance vencedor de um leilão |
| `POST` | `/bid` | Cria um lance |
| `GET` | `/bid/:auctionId` | Lista os lances de um leilão |
| `GET` | `/user/:userId` | Busca um usuário pelo id |

## Testes automatizados

O teste `TestCreateAuction_ShouldCloseAuctionAfterDuration` cria um leilão com `AUCTION_DURATION` de 2 segundos, confere que ele nasce aberto, espera o prazo acabar e verifica que o status mudou para fechado sozinho. Ele usa um MongoDB de verdade e grava os dados em um banco separado (`auctions_test`), que é apagado no final.

### Pelo Docker

Suba o MongoDB e espere alguns segundos até ele ficar pronto:

```bash
docker compose up -d mongodb
```

Rode os testes dentro do container da aplicação:

```bash
docker compose run --rm --entrypoint go app test -v ./internal/infra/database/auction/
```

### Na sua máquina

Com o MongoDB rodando (pode ser o do `docker compose up -d mongodb`):

```bash
go test -v ./internal/infra/database/auction/
```

Por padrão o teste se conecta em `mongodb://admin:admin@127.0.0.1:27017/?authSource=admin`. Se o seu MongoDB estiver em outro endereço, informe pela variável `MONGODB_URL`:

```bash
MONGODB_URL="mongodb://usuario:senha@host:27017/?authSource=admin" go test -v ./internal/infra/database/auction/
```

Se o MongoDB não estiver acessível, o teste de fechamento é marcado como ignorado (`SKIP`) em vez de falhar.
