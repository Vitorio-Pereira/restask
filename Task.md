# TASK-005 — restask: API REST de Tarefas com PostgreSQL

**Projeto:** restask
**Roadmap:** Nível 2 — item 5
**Repo:** `github.com/Vitorio-Pereira/restask`
**Status geral:** 🟡 Em andamento — infra, setup Go, model e migration concluídos; repository quase pronto (falta pool de conexão e teste real); próximo: Service

---

## Objetivo

Construir uma API REST de gerenciamento de tarefas (CRUD completo), com persistência em PostgreSQL rodando em Docker Compose, organizada em três camadas (`handler → service → repository`), como base de prática para os conceitos de `database/sql`, organização em camadas e Postgres em produção.

---

## Contexto / decisões de arquitetura já fechadas

| Decisão | Escolha | Motivo |
|---|---|---|
| Banco | PostgreSQL 16 (Docker) | Prática mais próxima de produção real do que SQLite |
| Driver | `pgx/v5` via `stdlib` (compatível `database/sql`) | Aprender a interface genérica da stdlib primeiro; comparar com API nativa do `pgx` depois, isolado |
| Organização | Camada no topo (`internal/handler`, `internal/service`, `internal/repository`, `internal/model`), pacotes de verdade — não só pastas | Padrão mais comum em projetos Go de porte médio/grande; fronteira de visibilidade real entre camadas |
| ID | `UUID v7`, gerado em Go (`google/uuid`, `uuid.NewV7()`) | Ordenável por tempo (melhor índice B-tree que v4), funciona em qualquer versão de Postgres (não depende do `uuidv7()` nativo do PG18) |
| Status | Tipo nomeado `TaskStatus string` com constantes (`pending`, `in_progress`, `done`) | Extensível para uso futuro tipo Kanban (web/app); evita "magic strings" |

**Decisão fechada:** `status` será `ENUM` nativo do Postgres (`CREATE TYPE task_status AS ENUM (...)`) — prioriza integridade garantida no banco sobre flexibilidade de evolução (trade-off aceito: mudar valores no futuro exige `ALTER TYPE`, sem `DROP` direto de valor).

---

## Subtasks

### 1. Infra — ✅ Concluída
- [x] `docker-compose.yml`: serviço `db` (postgres:16), env vars via `.env`
- [x] Volume nomeado (`postgres_data:/var/lib/postgresql/data`) para persistência
- [x] Healthcheck completo (`pg_isready`, `interval: 10s`, `timeout: 5s`, `retries: 5`, `start_period: 30s`)
- [x] `.env.example` versionado, `.env` real no `.gitignore`
- [x] Validado: `docker compose ps` → `healthy`
- [x] Validado: conexão via `psql` (host, porta 5432) e via `docker exec`

### 2. Setup do módulo Go — 🟡 Quase concluída
- [x] `go mod init github.com/Vitorio-Pereira/restask`
- [x] `go get github.com/jackc/pgx/v5`
- [x] `go get github.com/jackc/pgx/v5/stdlib`
- [x] `go get github.com/google/uuid`
- [x] Estrutura de diretórios: `cmd/restask/`, `internal/{handler,service,repository,model}/`

### 3. Model (`internal/model/task.go`) — ✅ Concluída
- [x] Decidir `ENUM` vs `VARCHAR + CHECK` → **ENUM**
- [x] Struct `Task` com campos: `ID (uuid.UUID)`, `Title (string)`, `Status (TaskStatus)`, `CreatedAt`, `UpdatedAt (time.Time)`
- [x] Tipo `TaskStatus string` + constantes `StatusPending`, `StatusInProgress`, `StatusDone`
- [x] Tags JSON (`json:"..."`) em snake_case
- **Critério de pronto:** `go build ./...` passa; struct revisada por Claude ✅

### 4. Migration — ✅ Concluída
- [x] Definir onde as migrations vivem (pasta `migrations/` + `golang-migrate`, `-seq`)
- [x] `CREATE TYPE task_status AS ENUM` + `CREATE TABLE tasks` com `id UUID PRIMARY KEY`, `title`, `status`, `created_at DEFAULT NOW()`, `updated_at`
- [x] `down.sql` com ordem reversa (`DROP TABLE` antes de `DROP TYPE`)
- **Critério de pronto:** tabela criada no container, confirmada via `\d tasks` no `psql` ✅

### 5. Repository (`internal/repository/task_repository.go`) — 🟡 Quase concluída
- [x] Interface `TaskRepository` (`Create`, `GetByID`, `GetByTitle`, `List`, `Update`, `Delete`)
- [x] Implementação com `database/sql` + `pgx/stdlib` (6 métodos, `go build ./...` limpo)
- [ ] `sql.Open` + configuração de pool (`SetMaxOpenConns`, `SetMaxIdleConns`) — pendente, entra no `main.go`
- [x] Tratamento de erro: `ErrTaskNotFound` (via `sql.ErrNoRows` e `RowsAffected == 0`), `ErrNoFieldsToUpdate`
- [x] `Update` com SQL dinâmico (`UpdateTaskParams` com campos ponteiro, `setClauses`/`args`/`argPos`)
- **Critério de pronto:** testado isoladamente contra o Postgres real — **pendente**, só compilou até agora, ainda não rodou de fato

### 6. Service (`internal/service/task_service.go`) — ✅ Concluída
- [x] Validação de entrada (título vazio/só espaço, via `strings.TrimSpace` + `ErrEmptyTitle`)
- [x] Geração do UUID v7 (`uuid.NewV7()`) antes de chamar o repository
- [x] Status inicial `StatusPending` definido no `Create`
- [x] Delegação pura em `List`, `GetByID`, `GetByTitle`, `Delete`
- [x] `Update` converte `service.UpdateTaskParams` → `repository.UpdateTaskParams`, valida título condicionalmente
- **Critério de pronto:** cobre os casos de erro de validação sem tocar em SQL ou HTTP diretamente ✅

> **Feature futura (fora do escopo do CRUD atual):** job de limpeza automática — deletar tasks com status `done` após um período de retenção (ex: mês a mês), via goroutine + `time.Ticker` ou job separado. Decisão consciente de **não** fazer auto-delete síncrono ao marcar `done` (perderia histórico e criaria risco de exclusão acidental).

### 7. Handler (`internal/handler/task_handler.go`) — 🔲 Não iniciada
- [ ] Rotas: `POST /tasks`, `GET /tasks`, `GET /tasks/{id}`, `PUT /tasks/{id}`, `DELETE /tasks/{id}`
- [ ] Decode/encode JSON, status codes HTTP corretos (201, 404, 400, 500...)
- [ ] Definir se usa `net/http` puro (`ServeMux`) ou algum router (a decidir — trade-off simplicidade vs features)
- **Critério de pronto:** testável via `curl`/Postman contra o servidor rodando

### 8. `cmd/restask/main.go` — 🔲 Não iniciada
- [ ] Wiring: `sql.Open` → repository → service → handler → servidor HTTP
- [ ] Leitura de config (env vars: connection string do Postgres, porta do servidor)
- [ ] Retry de conexão com backoff (mencionado, ainda não implementado — importante pro `goagent` também)
- **Critério de pronto:** `go run ./cmd/restask` sobe o servidor e aceita requisições

### 9. Extra — comparação `pgx` nativo — 🔲 Não iniciada
- [ ] Reescrever **uma** função do repository usando `pgxpool` (API nativa, sem `database/sql`)
- [ ] Comparar ergonomia/performance lado a lado com a versão via `stdlib`
- **Critério de pronto:** anotação de comparação (não precisa virar parte do código final)

---

## Definition of Done (projeto completo)

- [ ] CRUD completo funcional via HTTP
- [ ] Camadas isoladas (handler não conhece SQL, repository não conhece HTTP)
- [ ] Erros nunca ignorados com `_`
- [ ] `go build ./...` e `go vet ./...` limpos
- [ ] README com instruções de setup (`docker compose up`, `.env`, `go run`)