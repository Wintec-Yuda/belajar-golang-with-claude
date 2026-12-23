# Pemakaian:
#   make run p=01-hello                  jalankan materi (program biasa)
#   make run p=01-hello a="-nama=Yuda"   dengan argumen
#   make serve p=a1-ping                 jalankan server di http://localhost:8080
#   make dev p=a1-ping                   server + restart otomatis saat kode disimpan
#   make race p=10-goroutine-channel     jalankan dengan race detector
#   make test p=a8-test a="-race -cover"  jalankan test (a = opsi tambahan, boleh kosong)
#   make serve-race p=a5-crud            server + race detector (port 8080 terbuka)
#   make db                              nyalakan Postgres (tunggu sampai siap)
#   make db-down                         matikan Postgres (data tetap ada)
#   make db-reset                        matikan DAN hapus data Postgres (cache modul Go aman)
#   make psql                            masuk ke konsol SQL (psql)
#   make vet                             cek kode (static analysis)
#   make fmt                             rapikan format kode
#   make sh                              masuk shell di container

DC  = docker compose run --rm go
DCP = docker compose run --rm --service-ports go

run:
	$(DC) go run ./$(p) $(a)

serve:
	$(DCP) go run ./$(p) $(a)

dev:
	$(DCP) air --build.cmd "go build -o /tmp/server ./$(p)" --build.bin "/tmp/server" \
		--build.include_ext "go" --build.exclude_dir "tmp" --build.delay 200

race:
	$(DC) go run -race ./$(p) $(a)

serve-race:
	$(DCP) go run -race ./$(p) $(a)

test:
	$(DC) go test -v $(a) ./$(p)/...

db:
	docker compose up -d --wait db

db-down:
	docker compose stop db

db-reset:
	docker compose rm -sf db
	docker volume rm -f golang_pg-data

psql:
	docker compose exec db psql -U belajar belajar

vet:
	$(DC) go vet ./...

fmt:
	$(DC) gofmt -l -w .

sh:
	$(DC) bash

build:
	docker compose build

.PHONY: run serve dev race serve-race db db-down db-reset psql test vet fmt sh build

# B5: jalankan susunan produksi (caddy + api + db)
B5 = docker compose -f b5-deploy/compose.yml --env-file b5-deploy/.env

deploy:
	sh b5-deploy/env.sh
	VERSION=$$(git rev-parse --short HEAD) $(B5) up -d --build --wait

deploy-logs:
	$(B5) logs -f api

deploy-ps:
	$(B5) ps

deploy-down:
	$(B5) down
