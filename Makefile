# Pemakaian:
#   make run p=01-hello              jalankan materi
#   make run p=01-hello a="-nama=Yuda"   dengan argumen
#   make test p=01-hello             jalankan test materi
#   make vet                         cek kode (static analysis)
#   make fmt                         rapikan format kode
#   make sh                          masuk shell di container

DC = docker compose run --rm go

run:
	$(DC) go run ./$(p) $(a)

test:
	$(DC) go test -v ./$(p)/...

vet:
	$(DC) go vet ./...

fmt:
	$(DC) gofmt -l -w .

sh:
	$(DC) bash

build:
	docker compose build

.PHONY: run test vet fmt sh build
