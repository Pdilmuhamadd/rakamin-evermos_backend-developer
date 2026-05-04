# Rakamin X Evermos : Evermos Backend Developer Project Based Internship

## About the mini project
Mini Project ini adalah sebuah RESTful API untuk layanan *social commerce* yang mensimulasikan fungsionalitas inti dari platform Evermos. Sistem ini dirancang untuk menangani berbagai proses krusial dalam *e-commerce*, mulai dari manajemen pengguna, katalog produk, operasional toko, hingga pemrosesan transaksi penjualan secara terstruktur.

## Tech Stack
- **Language:** Golang
- **Framework:** Go Fiber
- **ORM:** GORM
- **Database:** MySQL
- **Authentication:** JWT (JSON Web Token)

## Core Feature
- **Autentikasi (Auth):** Sistem Register dan Login yang diamankan menggunakan JWT.
- **Manajemen Toko:** Pembuatan entitas toko secara otomatis ketika pengguna baru berhasil mendaftar.
- **Manajemen Alamat:** Fitur CRUD (Create, Read, Update, Delete) alamat pengiriman dengan validasi kepemilikan data pengguna.
- **Manajemen Kategori:** Pengelolaan kategori produk yang diotorisasi khusus untuk *role* Admin.
- **Manajemen Produk:** Pengelolaan data produk yang dilengkapi dengan fitur *pagination* dan pencarian dinamis (*filtering*).
- **Sistem Transaksi:** Pemrosesan *checkout* keranjang belanja yang secara otomatis menyimpan *snapshot* riwayat harga ke dalam tabel Log Produk.
- **Keamanan & Middleware:** Proteksi *endpoint* API menggunakan otorisasi JWT dan *Role-Based Access Control* (RBAC), serta validasi ketat untuk mencegah modifikasi data lintas pengguna.