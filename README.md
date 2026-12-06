# Cat-Note-Serve

REST API backend untuk aplikasi kasir dan inventaris **Cat Note**, dibangun menggunakan Go dengan arsitektur berlapis (_Layered Architecture_) dan database SQLite tertanam.

## Tech Stack

- **Bahasa:** Go
- **HTTP Router:** `go-chi/chi/v5`
- **Database:** SQLite (`modernc.org/sqlite` — _pure Go_, tanpa dependensi CGO)
- **Autentikasi & Keamanan:** JWT (`golang-jwt/jwt/v5`) & `bcrypt`
- **Konfigurasi:** `joho/godotenv`

## Struktur Proyek

```text
cat-note-serve/
├── cmd/
│   └── api/
│       └── main.go              # Entry point & dependency injection
├── internal/
│   ├── config/
│   │   └── db.go                # Inisialisasi SQLite & auto-migration
│   ├── handler/
│   │   ├── auth_handler.go      # HTTP controller modul autentikasi
│   │   └── table_handler.go     # HTTP controller modul master meja
│   ├── middleware/
│   │   └── auth_middleware.go   # Validasi JWT Bearer token
│   ├── model/
│   │   ├── table.go             # Entitas & DTO request meja
│   │   └── user.go              # Entitas & DTO request/response user
│   ├── repository/
│   │   ├── table_repo.go        # Akses database & query SQL tabel tables
│   │   └── user_repo.go         # Akses database & query SQL tabel users
│   ├── routes/
│   │   ├── router.go            # Router utama (/api)
│   │   ├── auth_route.go        # Sub-router modul autentikasi
│   │   └── table_route.go       # Sub-router modul master meja
│   └── service/
│       ├── auth_service.go      # Logika bisnis, hashing, & pembuatan JWT
│       └── table_service.go     # Validasi & logika bisnis master meja
├── migrations/
│   ├── 000001_create_users_table.down.sql
│   ├── 000001_create_users_table.up.sql
│   ├── 000002_create_tables_table.down.sql
│   └── 000002_create_tables_table.up.sql
├── .env
├── go.mod
└── README.md
```

## Menjalankan Proyek

1. **Salin dan sesuaikan konfigurasi environment:**

   ```bash
   cp .env.example .env
   ```

   Variabel yang digunakan:

   ```env
   APP_PORT=8080
   DB_PATH=catnote.db
   JWT_SECRET=ganti-dengan-secret-key-aman
   JWT_EXPIRES_HOURS=24
   ```

2. **Unduh dependensi dan jalankan server:**

   ```bash
   go mod tidy
   go run ./cmd/api
   ```

   Saat pertama kali dijalankan, server otomatis membuat file database SQLite (`catnote.db`) dan mengeksekusi seluruh skrip di folder `migrations/`.

3. **Build binary untuk production (opsional):**
   ```bash
   go build -o catnote-serve ./cmd/api
   ./catnote-serve
   ```

## Dokumentasi Endpoint

### Health Check

| Method | Endpoint      | Auth   | Param | Request | Deskripsi              |
| :----- | :------------ | :----- | :---- | :------ | :--------------------- |
| `GET`  | `/api/health` | Publik | -     | -       | Mengecek status server |

### Autentikasi (`/api/auth`)

| Method | Endpoint             | Auth         | Param | Request                                 | Deskripsi                                                       |
| :----- | :------------------- | :----------- | :---- | :-------------------------------------- | :-------------------------------------------------------------- |
| `POST` | `/api/auth/register` | Publik       | -     | name: str, username: str, password: str | Registrasi kasir baru (akun pertama otomatis berstatus `admin`) |
| `POST` | `/api/auth/login`    | Publik       | -     | username: str, password: str            | Login dan mendapatkan token JWT                                 |
| `GET`  | `/api/auth/me`       | Bearer Token | -     | -                                       | Mengambil profil kasir yang sedang login                        |

### Master Meja (`/api/tables`)

| Method   | Endpoint           | Auth         | Param   | Request                               | Deskripsi                                   |
| :------- | :----------------- | :----------- | :------ | :------------------------------------ | :------------------------------------------ |
| `GET`    | `/api/tables`      | Bearer Token | -       | -                                     | Mengambil seluruh daftar meja aktif         |
| `POST`   | `/api/tables`      | Bearer Token | -       | name: str, capacity: int              | Menambahkan meja baru                       |
| `GET`    | `/api/tables/{id}` | Bearer Token | id: int | -                                     | Mengambil detail meja berdasarkan ID        |
| `PUT`    | `/api/tables/{id}` | Bearer Token | id: int | name: str, capacity: int, status: str | Memperbarui data atau status meja           |
| `DELETE` | `/api/tables/{id}` | Bearer Token | id: int | -                                     | Menghapus meja secara lunak (_soft delete_) |

## Roadmap Pengembangan

- [x] Fondasi proyek, konfigurasi SQLite, & auto-migration
- [x] Modul Autentikasi (`users`, JWT middleware, register, login, profil)
- [x] Modul Master Meja (`tables`)
- [ ] Modul Master Menu & Varian Opsi (`menus`, `menu_options`)
- [ ] Modul Master Diskon (`discounts`)
- [ ] Modul Transaksi & Detail Pesanan (`transactions`, `transaction_items`)
- [ ] Modul Stok Bahan & Pengeluaran (`supplies`, `supply_items`)
