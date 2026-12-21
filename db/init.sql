-- Dijalankan Postgres SEKALI, saat volume data pertama kali dibuat.
-- Database utama "belajar" sudah dibuat lewat POSTGRES_DB; ini database terpisah untuk test,
-- supaya menjalankan test tidak menghapus data aplikasi.
CREATE DATABASE belajar_test;
