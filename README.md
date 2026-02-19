# 📦 Ferramentas de Banco de Dados: Migrate & SQLC

Documentação de referência para uso diário das ferramentas `migrate` e `sqlc` no ambiente de desenvolvimento.

---

## 🔧 1. Migrate

### 1.1 Instalação (Linux / WSL)

Execute os comandos abaixo no terminal Linux para instalar a ferramenta `migrate`:
```bash
# Adicionar a chave GPG do repositório
curl -fsSL https://packagecloud.io/golang-migrate/migrate/gpgkey | sudo gpg --dearmor -o /etc/apt/keyrings/migrate.gpg

# Adicionar o repositório na lista do APT
echo "deb [signed-by=/etc/apt/keyrings/migrate.gpg] https://packagecloud.io/golang-migrate/migrate/ubuntu/ $(lsb_release -sc) main" | sudo tee /etc/apt/sources.list.d/migrate.list

# Atualizar e instalar
sudo apt-get update
sudo apt-get install -y migrate
```

---

### 1.2 Criar Nova Migração

> Os comandos abaixo podem ser executados diretamente do **PowerShell** ou **CMD**, utilizando o prefixo `wsl` para chamar a ferramenta instalada no Linux.
```bash
wsl migrate create -ext=sql -dir=sql/migrations -seq <nome_da_migracao>
```

| Argumento | Descrição |
|---|---|
| `wsl` | Chama o Subsistema Linux onde a ferramenta `migrate` está instalada |
| `create` | Comando para criar novos arquivos de migração |
| `-ext=sql` | Define que os arquivos gerados terão a extensão `.sql` |
| `-dir=sql/migrations` | Define a pasta de destino onde os arquivos serão salvos |
| `-seq` | Gera uma numeração sequencial (ex: `000001_init.up.sql`) em vez de um timestamp |
| `<nome_da_migracao>` | Nome descritivo da alteração (ex: `create_users_table`) |

**Exemplo:**
```bash
wsl migrate create -ext=sql -dir=sql/migrations -seq create_users_table
```

Isso gerará dois arquivos:
```
sql/migrations/000001_create_users_table.up.sql
sql/migrations/000001_create_users_table.down.sql
```

---

### 1.3 Executar Migrações

Utilize este comando para aplicar as migrações existentes no seu banco de dados local.
```bash
# Aplicar todas as migrações pendentes (up)
wsl migrate -path=sql/migrations -database "postgresql://admin:admin@localhost:5432/faculdade?sslmode=disable" -verbose up

# Reverter todas as migrações aplicadas (down)
wsl migrate -path=sql/migrations -database "postgresql://admin:admin@localhost:5432/faculdade?sslmode=disable" -verbose down
```

| Argumento | Descrição |
|---|---|
| `-path=sql/migrations` | Indica o diretório onde os arquivos de migração estão armazenados |
| `-database` | Define a string de conexão (URL) do banco de dados alvo |
| `-verbose` | Exibe logs detalhados de cada etapa da execução no terminal |
| `up` | Executa todas as migrações pendentes para atualizar o esquema do banco (arquivos `.up.sql`) |
| `down` | Reverte todas as migrações aplicadas (arquivos `.down.sql`) |

---

## ⚙️ 2. SQLC

O `sqlc` gera código Go tipado a partir de queries SQL, eliminando a necessidade de escrever boilerplate manualmente.

### 2.1 Instalação
```bash
go install github.com/kyleconroy/sqlc/cmd/sqlc@latest
```

### 2.2 Configuração

Crie o arquivo `sqlc.yaml` na raiz do projeto:
```yaml
version: "2"
sql:
  - engine: "postgresql"
    queries: "sql/queries"
    schema: "sql/migrations"
    gen:
      go:
        package: "db"
        out: "internal/db"
```

| Campo | Descrição |
|---|---|
| `engine` | Banco de dados utilizado (`postgresql`, `mysql`, `sqlite`) |
| `queries` | Pasta onde ficam os arquivos `.sql` com as queries |
| `schema` | Pasta onde ficam as migrações (usada para inferir o schema) |
| `out` | Pasta de saída do código Go gerado |
| `package` | Nome do pacote Go gerado |

### 2.3 Gerar o Código

Após escrever suas queries em `sql/queries/*.sql`, execute:
```bash
sqlc generate
```

Isso irá gerar automaticamente os arquivos Go com structs e funções tipadas correspondentes às suas queries.

---

## 📁 Estrutura de Pastas Sugerida
```
.
├── internal/
│   └── db/            # Código Go gerado pelo sqlc
├── sql/
│   ├── migrations/    # Arquivos .up.sql e .down.sql do migrate
│   └── queries/       # Queries SQL usadas pelo sqlc
└── sqlc.yaml          # Configuração do sqlc
```