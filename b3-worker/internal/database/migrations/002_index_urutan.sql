-- BARU: migrasi kedua. File 001 tidak diubah: skema yang sudah jalan di produksi
-- hanya boleh berubah lewat file BARU bernomor lebih tinggi.
-- Index ini mempercepat "todo milik user X, urut tanggal".
CREATE INDEX b3_todos_user_dibuat ON b3_todos (user_id, dibuat_pada, id);
