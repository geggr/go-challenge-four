# Rate Limiter (Go + Redis)

Um middleware que implementa o fluxo de rate limit, através de duas estratégias:
- IP
- Access Token

# Ferramentas

- Go lang
- Redis para persistência do cache

## Precendência

- Access Token sempre tem maior prioridade do que IP.

## Gestão de Limite

Quando o limite for excedido teremos uma resposta com status 429. E corpo:
```
you have reached the maximum number of requests or actions allowed within a certain time frame
```
As próximas requisições serão rejeitadas instantâneamente até que o tempo de duração do rate limit seja esgotado.

## Configuração

As variáveis de ambiente que devem ser configuradas para que a aplicação funcione corretamente:

- `HTTP_ADDR` (`:8080`)
- `STORE_STRATEGY` (`redis`): `redis` or `memory`
- `RATE_LIMIT_IP_RPS` : limite de requisições por IP
- `RATE_LIMIT_TOKEN_RPS` limite de requisições por token
- `TOKEN_LIMITS` (optional): limite de cada token
- `BLOCK_DURATION_SECONDS` duração do bloqueio
- `REDIS_ADDR`: endereço de conexão do redis
- `REDIS_PASSWORD` senha do redis
- `REDIS_DB` nome do banco
- `REDIS_KEY_PREFIX` prefixo da chave

## Iniciando

1. Crie um arquivo `.env` com base no `.env.example` e ajuste corretamente os valores.
2. Inicie os serviços utilizando `Docker Compose`

```bash
docker compose up --build
```

3. Execute testes:

- IP: `curl http://localhost:8080/`
- Access Token: `curl -H "API_KEY: tokenA" http://localhost:8080/`

## Strategy

O rate limite está configurando utilizando o design pattern Strategy, dessa forma podemos ter mais de um tipo de implementação de persisência, por exemplo para testes mais leves podemos querer utilizar uma solução em memória, ou, podemos querer salvar o rate limit dentro de um banco de dados relacional.

Para isso basta implementar a interface `Store` e trocar a implementação no `.env`.

### In-Memory

Para testes locais temos o `MemoryStore` que salva os dados de rate-limit na memória da aplicação. 

Para testar:

- Mude a estratégia no `.env` para `STORE_STRATEGY=memory`
- Inicie a aplicação 


## Testes

Para rodar os testes de unidade:
```bash
go test ./...
```

Para os testes locais utilizamos o `miniredis` (um servidor Redis in-memory) para validar o comportamento do rate-limit sem precisar do serviços Docker.

# Stress Test

Para testar o funcionamento temos um script que faz requisições concorrente, podemos usar para ver os erros 429:

```bash
go run ./stress-rate-limit.go -n 50 -c 20
```

E teremos uma respota como essa:

```
url=http://localhost:8080/
total=50 concurrency=20 timeout=5s
2xx=10 non-2xx=40 errors=0
duration=101ms rps=491.05
```

- 10 requisições com sucesso
- 40 requisições com rate-limit (429)