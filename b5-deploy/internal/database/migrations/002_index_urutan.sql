-- BARU: migrasi kedua. File 001 tidak diubah: skema yang sudah jalan di produksi
-- hanya boleh berubah lewat file BARU bernomor lebih tinggi.
-- Index ini mempercepat "todo milik user X, urut tanggal".
CREATE INDEX b5_todos_user_dibuat ON b5_todos (user_id, dibuat_pada, id);
