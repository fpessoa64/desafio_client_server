# desafio_client_server

## Executando sem Docker Compose

### Pré-requisitos
- Go 1.24 instalado
- SQLite instalado
- atençao ao go.mod e go.sum  pois foram gerado em mac os m1

### Server
```sh
cd server/cmd
go run main.go
ou 
go run server/cmd/main.go
```

### Client
```sh
cd client/cmd
go run main.go
ou 
go run clientcmd/main.go
```

## Executando com Docker Compose

### Build e execução
```sh
docker-compose up --build
```

### Executar apenas o server
```sh
docker-compose up --build server
```

### Executar apenas o client
```sh
docker-compose up --build client
```

Os containers irão iniciar e comunicar entre si conforme configuração do `docker-compose.yml`.