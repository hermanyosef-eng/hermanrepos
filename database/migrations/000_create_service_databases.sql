-- Database milik service Go yang berjalan sekarang. Tabelnya dibuat tiap service saat start
-- (services/*/internal/db/schema.sql). File 001 dan seterusnya berjalan di database POSTGRES_DB (lockinspace).
--
-- Seluruh folder ini dijalankan otomatis, urut nama file, hanya saat volume data masih kosong.
CREATE DATABASE auth_db;
CREATE DATABASE space_db;
CREATE DATABASE booking_db;
CREATE DATABASE inbox_db;
