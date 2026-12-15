# Belajar Golang

Satu folder = satu materi = satu program yang bisa dijalankan. Progress dicatat di [PROGRESS.md](PROGRESS.md).

## Persiapan

1. Jalankan Docker Desktop.
2. Build image sekali saja:

```bash
make build
```

## Perintah sehari-hari

```bash
make run p=01-hello
make run p=01-hello a="-nama=Yuda"
make test p=01-hello
make vet
make fmt
make sh
```

Tidak perlu install Go di Mac. Semua jalan di container, kode tetap diedit di VS Code.

## Autocomplete di VS Code (opsional)

Install ekstensi **Dev Containers**, lalu `Cmd+Shift+P` → **Dev Containers: Reopen in Container**. VS Code akan berjalan di container yang sama sehingga gopls (autocomplete, go to definition) berfungsi penuh.

## Cara belajar

1. Baca `README.md` di folder materi.
2. Jalankan programnya, baca `main.go`.
3. Ubah-ubah kodenya, lihat hasilnya.
4. Tanya bagian yang belum paham.
5. Kerjakan tantangan di akhir README materi.
