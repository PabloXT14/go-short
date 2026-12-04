# 🔗 Go Short

Uma API HTTP simples, desenvolvida em Go, para criar URLs curtas e redirecionar para os endereços originais.

## ✨ Funcionalidades

- Criação de códigos curtos para URLs.
- Redirecionamento para a URL original usando o código gerado.
- Respostas JSON e middlewares para recuperação de falhas, identificação de requisições e registro de logs.
- Armazenamento em memória durante a execução do servidor.

## 📝 Requisitos

- [Go](https://go.dev/dl/) (versão indicada no `go.mod`).

## ⚙ Executando o projeto

Clone o repositório e entre na pasta:

```bash
git clone https://github.com/PabloXT14/go-short.git
cd go-short
```

Baixe as dependências e inicie o servidor:

```bash
go mod download
go run .
```

O servidor ficará disponível em `http://localhost:8080`.

## 💻 Uso da API

### Criar uma URL curta

```http
POST /api/shorten
Content-Type: application/json
```

Envie a URL original no corpo da requisição:

```json
{
  "url": "https://example.com"
}
```

Exemplo com `curl`:

```bash
curl -X POST "http://localhost:8080/api/shorten" \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com"}'
```

Uma criação bem-sucedida retorna o código curto com o status `201 Created`:

```json
{
  "data": {
    "code": "Ab3xYz90"
  }
}
```

### Acessar a URL original

Use o código retornado para redirecionar para o endereço original:

```http
GET /{code}
```

Exemplo:

```bash
curl -i "http://localhost:8080/Ab3xYz90"
```

Se o código existir, a API responde com o status `308 Permanent Redirect`. Para um código não encontrado, retorna `404 Not Found`:

```json
{
  "error": "code not found"
}
```

## 🛠 Tecnologias

- [Go](https://go.dev/)
- [Chi](https://github.com/go-chi/chi) para roteamento e middlewares HTTP.

> Os códigos e URLs são mantidos em memória e não persistem quando o servidor é reiniciado.

## 📝 License

Este projeto está sob a licença MIT. Veja o arquivo [LICENSE](./LICENSE) para mais informações.

<p align="center">
  Feito com 💜 por Pablo Alan 👋🏽 <a href="https://www.linkedin.com/in/pabloalan/" target="_blank">Entre em contato!</a>  
</p>
