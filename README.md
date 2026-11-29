# Perpustakaan Mini

Aplikasi web full-stack untuk mengelola data buku, kategori, pengguna, serta peminjaman dan pengembalian buku pada perpustakaan skala kecil.

Backend menggunakan Go Fiber v3, GORM, dan MySQL dengan autentikasi JWT. Frontend menggunakan HTML, CSS, dan JavaScript.

## Anggota dan Job Desk

| Nama | NIM | Job desk | Endpoint / halaman yang dikerjakan |
|------|-----|----------|-------------------------------------|
| Nursyafika | H1H024023 | Autentikasi, middleware (JWT dan pembatasan hak akses Admin/Member), config, validasi, dan error handler global | `/api/auth/*`, `login.html`, `register.html`, `index.html` |
| Anggota 2 | H1H0240x | CRUD Kategori | `/api/kategori`, `kategori.html` |
| Anggota 3 | H1H0240x | CRUD Buku (relasi Preload, pagination, pencarian, filter) | `/api/buku`, `buku.html` |
| Anggota 4 | H1H0240x | CRUD Peminjaman (transaksi stok, pembatasan per pengguna) | `/api/peminjaman`, `peminjaman.html` |

Deployment (backend, database, frontend) dan integrasi dikerjakan bersama.

## Teknologi

### Backend
- Go
- Fiber v3
- GORM
- MySQL
- PostgreSQL sebagai alternatif sesuai konfigurasi
- golang-jwt/jwt v5
- bcrypt
- go-playground/validator

### Frontend
- HTML
- CSS
- JavaScript

## Struktur Proyek

```text
perpustakaan-mini/
│
├── backend/
│   ├── cmd/
│   │   └── api/
│   │       └── main.go
│   │
│   ├── internal/
│   │   ├── config/
│   │   ├── handler/
│   │   ├── middleware/
│   │   ├── model/
│   │   ├── response/
│   │   ├── router/
│   │   └── validation/
│   │
│   ├── .env.example
│   ├── .gitignore
│   ├── Dockerfile
│   ├── go.mod
│   └── go.sum
│
└── frontend/
    ├── index.html
    ├── login.html
    ├── register.html
    ├── buku.html
    ├── kategori.html
    ├── peminjaman.html
    ├── css/
    └── js/
        ├── app.js
        └── config.js
```

### Cara Menjalankan Aplikasi

### 1\. Persiapan Database

Pastikan MySQL sudah berjalan.

Buat database:

sql
CREATE DATABASE perpustakaan;


### 2\. Menjalankan Backend

Masuk ke direktori backend:

bash
cd backend


Salin .env.example menjadi .env, kemudian sesuaikan konfigurasi database dan JWT.

Instal dependensi:

bash
go mod tidy


Jalankan backend:

bash
go run ./cmd/api


Backend berjalan pada:

text
http://127.0.0.1:3000


Periksa status API:

text
http://127.0.0.1:3000/api/status


### 3\. Menjalankan Frontend

Buka folder proyek menggunakan Visual Studio Code.

Jalankan frontend menggunakan Live Server.

Alamat frontend yang digunakan saat pengujian:

text
http://127.0.0.1:5500/frontend/index.html


Konfigurasi alamat API terdapat pada:

text
frontend/js/config.js


Konfigurasi API:

javascript
window.API_URL = "http://localhost:3000/api";


Pastikan origin frontend diizinkan dalam konfigurasi CORS backend.

### URL Deployment

* Frontend: Belum tersedia.

* Backend: Belum tersedia.

* Video presentasi: Belum tersedia.

### Akun Uji

Akun berikut digunakan dalam pengujian lokal:

| Role   | Email             | Keterangan                                 |
| ------ | ----------------- | ------------------------------------------ |
| Admin  | admin@perpus.test | Login admin berhasil diuji                 |
| Member | anggota1@test.com | Registrasi dan login member berhasil diuji |

Kata sandi tidak dicantumkan dalam README publik.

### Dokumentasi API

Semua endpoint menggunakan prefix /api.

Header autentikasi:

http
Authorization: Bearer <token>


### 1\. Status API

| Method | Endpoint    | Keterangan           | Auth  |
| ------ | ----------- | -------------------- | ----- |
| GET    | /api/status | Memeriksa status API | Tidak |

### 2\. Autentikasi

| Method | Endpoint             | Keterangan                                  | Auth  |
| ------ | -------------------- | ------------------------------------------- | ----- |
| POST   | /api/auth/registrasi | Registrasi pengguna sebagai member          | Tidak |
| POST   | /api/auth/login      | Login dan mendapatkan JWT                   | Tidak |
| GET    | /api/auth/profil     | Mendapatkan profil pengguna                 | Ya    |
| POST   | /api/auth/logout     | Logout dengan menghapus token di sisi klien | Ya    |

### 3\. Kategori

| Method | Endpoint          | Keterangan              | Hak akses        |
| ------ | ----------------- | ----------------------- | ---------------- |
| GET    | /api/kategori     | Melihat daftar kategori | Admin dan Member |
| GET    | /api/kategori/:id | Melihat detail kategori | Admin dan Member |
| POST   | /api/kategori     | Menambahkan kategori    | Admin            |
| PUT    | /api/kategori/:id | Mengubah kategori       | Admin            |
| DELETE | /api/kategori/:id | Menghapus kategori      | Admin            |

### 4\. Buku

| Method | Endpoint      | Keterangan          | Hak akses        |
| ------ | ------------- | ------------------- | ---------------- |
| GET    | /api/buku     | Melihat daftar buku | Admin dan Member |
| GET    | /api/buku/:id | Melihat detail buku | Admin dan Member |
| POST   | /api/buku     | Menambahkan buku    | Admin            |
| PUT    | /api/buku/:id | Mengubah data buku  | Admin            |
| DELETE | /api/buku/:id | Menghapus buku      | Admin            |

### 5\. Peminjaman

| Method | Endpoint            | Keterangan                                               | Hak akses        |
| ------ | ------------------- | -------------------------------------------------------- | ---------------- |
| GET    | /api/peminjaman     | Admin melihat semua data, member hanya miliknya          | Admin dan Member |
| GET    | /api/peminjaman/:id | Melihat detail peminjaman dengan pemeriksaan kepemilikan | Admin dan Member |
| POST   | /api/peminjaman     | Membuat peminjaman dan mengurangi stok                   | Admin dan Member |
| PUT    | /api/peminjaman/:id | Mengubah status peminjaman dan menyesuaikan stok         | Admin            |
| DELETE | /api/peminjaman/:id | Menghapus data peminjaman                                | Admin            |

### Pengujian

Pengujian yang telah dilakukan selama pengerjaan proyek:

* Menjalankan backend menggunakan Go Fiber.

* Memeriksa endpoint status API.

* Menguji login admin.

* Menguji registrasi dan login member.

* Menguji autentikasi menggunakan JWT.

* Menguji pembatasan akses berdasarkan role.

* Menguji penolakan token tidak valid.

* Menguji CRUD kategori dan buku.

* Menguji proses peminjaman dan pengembalian.

* Memeriksa perubahan stok buku.

* Menguji integrasi API dengan frontend.

### Hasil Pengujian Backend

| Pengujian                      | Hasil                   |
| ------------------------------ | ----------------------- |
| GET /api/status                | Berhasil                |
| Login admin                    | Berhasil                |
| Registrasi member              | Berhasil                |
| Login member                   | Berhasil                |
| Token tidak valid              | Ditolak dengan HTTP 401 |
| Akses member ke endpoint admin | Ditolak dengan HTTP 403 |
| CRUD kategori                  | Berhasil diuji          |
| CRUD buku                      | Berhasil diuji          |
| Peminjaman buku                | Berhasil diuji          |
| Pengembalian buku              | Berhasil diuji          |
| Perubahan stok buku            | Berhasil diuji          |

Pemeriksaan build:

bash
go build ./...


Hasil: berhasil.

Pemeriksaan test:

bash
go test ./...


Perintah berhasil dijalankan, tetapi belum terdapat file pengujian otomatis ([no test files]).

### Catatan Keamanan

* Password pengguna disimpan menggunakan hashing bcrypt.

* Field password tidak disertakan dalam respons JSON (json:"-").

* JWT digunakan untuk autentikasi pengguna.

* Middleware Auth memeriksa token sebelum mengakses endpoint terproteksi.

* Middleware HanyaPeran membatasi akses berdasarkan role pengguna.

* Endpoint pengelolaan kategori, buku, dan perubahan peminjaman dibatasi untuk admin.

* Member hanya dapat melihat data peminjamannya sendiri.

* Stok buku diperbarui melalui transaksi dan pembaruan stok bersyarat.

* File .env tidak dimasukkan ke repository dan menggunakan .env.example sebagai contoh konfigurasi.

### Repository GitHub

[https://github.com/mzulfan13-code/Kelompok1-ShiftA-ResponsiPemweb2GoFiber]
