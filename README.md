### Запуск MM докера
https://github.com/mattermost/docker
https://docs.mattermost.com/install/install-docker.html

```
docker compose -f docker-compose.yml -f docker-compose.without-nginx.yml up -d

## Или для docker via minikube:
minikube start
eval $(minikube docker-env)
minikube ssh "mkdir -p ./volumes/app/mattermost/{config,data,logs,plugins,client/plugins,bleve-indexes}"
minikube ssh "sudo chown -R 2000:2000 ./volumes/app/mattermost"
docker compose -f docker-compose.yml -f docker-compose.without-nginx.yml up -d
minikube ip

```

Подключиться к mm: http://localhost:8065

Init DB: `go run cmd/daemon/main.go --init`

Project layout:
- `cmd/daemon` - Main
- `internal/app/` - massangers implementations
- `internal/utils/` - util functions and structs

Swagger gen docs:

```
swag init -g cmd/daemon/main.go
```

TODO:
 - `godoc` документация

Возможности:

Получать из календаря дежурных GetDuty(from, to) -> array