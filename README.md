# Donation Service

O `donation-service` registra e lista doações do SolidaryTech. A API usa Go e PostgreSQL e pode enviar eventos ao Amazon SQS. No fluxo atual, a aprovação do pagamento é simulada e cada doação persistida recebe o status `APPROVED`. A porta padrão é `8082`.

## API

| Método | Rota | Resultado |
| --- | --- | --- |
| GET | `/health` | `200` com o status do processo |
| POST | `/donations` | `201` com a doação. Envie `ngo_id`, `amount` e `donor_name` |
| GET | `/donations` | `200` com as doações em ordem decrescente de ID |

JSON inválido retorna `400`. A API espera `ngo_id` e `amount` numéricos e `donor_name` textual. O identificador da ONG é armazenado como referência. Na inicialização, o servidor precisa conectar ao PostgreSQL. A rota de saúde responde sem consultar o banco.

Quando SQS é habilitado, a API tenta enviar o evento de forma assíncrona depois de salvar a doação. Uma falha de envio aparece nos logs e o `201` indica que a doação foi salva.

## Desenvolvimento local

Use Go na versão indicada em [go.mod](go.mod) e Docker. Execute na raiz do repositório. O script [db/init.sql](db/init.sql) cria a tabela `donations`.

```bash
docker network create donation-dev
docker run --rm -d --name donation-postgres --network donation-dev \
  -e POSTGRES_USER=solidarytech -e POSTGRES_PASSWORD=local-dev \
  -e POSTGRES_DB=donation -p 127.0.0.1:5434:5432 \
  --mount "type=bind,source=$PWD/db/init.sql,target=/docker-entrypoint-initdb.d/01-init.sql,readonly" \
  postgres:17-alpine

docker exec donation-postgres pg_isready -h 127.0.0.1 -U solidarytech -d donation
```

Quando o banco aceitar conexões, inicie a API no host com a fila vazia para testar o fluxo com PostgreSQL.

```bash
DATABASE_URL='postgresql://solidarytech:local-dev@127.0.0.1:5434/donation?sslmode=disable' \
  AWS_SQS_URL= go run .
```

Para rodar a API em contêiner, use o nome do PostgreSQL na rede Docker.

```bash
docker build -t donation-service .
docker run --rm --network donation-dev -p 127.0.0.1:8082:8082 \
  -e DATABASE_URL='postgresql://solidarytech:local-dev@donation-postgres:5432/donation?sslmode=disable' \
  donation-service
```

Teste as rotas em outro terminal.

```bash
curl -fsS http://127.0.0.1:8082/health
curl -fsS http://127.0.0.1:8082/donations \
  -H 'Content-Type: application/json' \
  -d '{"ngo_id":1,"amount":25.50,"donor_name":"Pessoa de teste"}'
curl -fsS http://127.0.0.1:8082/donations
```

Ao terminar, pare a API, execute `docker stop donation-postgres` e remova a rede com `docker network rm donation-dev`.

| Variável | Uso |
| --- | --- |
| `DATABASE_URL` | Obrigatória. String de conexão com o PostgreSQL |
| `PORT` | Porta HTTP. Padrão `8082` |
| `AWS_SQS_URL` | URL da fila de eventos. Com `AWS_REGION`, habilita o envio ao SQS |
| `AWS_REGION` | Região da fila SQS. Obrigatória para habilitar o envio |

## AWS e entrega

Na conta pessoal, o serviço roda no EKS no namespace `solidarytech-personal-demo`. O bootstrap da [infraestrutura](https://github.com/devjean96/solidarytech-infrastructure) inicializa o RDS PostgreSQL privado, configura `DATABASE_URL` no Secret `donation-service-db` e entrega `AWS_REGION` e `AWS_SQS_URL` no ConfigMap `solidarytech-runtime`. A conexão com o RDS usa TLS. O Deployment usa `serviceAccountName: donation-service`, com IRSA e permissão `sqs:SendMessage` restrita à fila de eventos, que tem uma DLQ para o fluxo de consumo.

O [workflow de CI](.github/workflows/ci.yml) verifica os módulos Go, executa testes com detector de corridas, `gofmt`, golangci-lint, gosec e Trivy. Também sobe a imagem com PostgreSQL temporário e testa saúde, cadastro e consulta de doações. Achados críticos do Trivy bloqueiam a publicação. Em push para `main`, o workflow publica no ECR `solidarytech-donation-service` com tag imutável `sha-<SHA completo do commit>`. Na implantação GitOps, referencie essa tag no manifesto.

Configure a variável `AWS_REGION` do repositório para a região do ECR. Na conta pessoal, o Terraform usa `us-east-2` por padrão. O workflow usa os secrets `AWS_ACCESS_KEY_ID` e `AWS_SECRET_ACCESS_KEY`, mais `AWS_SESSION_TOKEN` para credenciais temporárias. A infraestrutura para AWS Academy está na branch [feat/aws-academy](https://github.com/devjean96/solidarytech-infrastructure/tree/feat/aws-academy).

## Verificações locais

```bash
go mod verify
go test -mod=readonly -race -cover ./...
gofmt -l .
```

Os testes unitários cobrem a saúde e a rejeição de JSON inválido e de métodos HTTP incompatíveis. A integração com PostgreSQL é exercitada no job da imagem.
