build:
	docker-compose build durty-boy

run:
	docker-compose up durty-boy

devrun:
	go run cmd/daemon/main.go

test:
	go test -v ./...

init_db:
	go run cmd/daemon/main.go --init

swag:
	swag init -g cmd/daemon/main.go
