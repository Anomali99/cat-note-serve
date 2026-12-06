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
│   │   └── auth_handler.go      # HTTP controller & respons JSON
│   ├── middleware/
│   │   └── auth_middleware.go   # Validasi JWT Bearer token
│   ├── model/
│   │   └── user.go              # Entitas database & DTO request/response
│   ├── repository/
│   │   └── user_repo.go         # Akses database & query SQL
│   ├── routes/
│   │   ├── router.go            # Router utama (/api)
│   │   └── auth_route.go        # Sub-router modul autentikasi
│   └── service/
│       └── auth_service.go      # Logika bisnis, hashing, & pembuatan JWT
├── migrations/
│   ├── 000001_create_users_table.down.sql
│   └── 000001_create_users_table.up.sql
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

| Method | Endpoint      | Auth   | Deskripsi              |
| :----- | :------------ | :----- | :--------------------- |
| `GET`  | `/api/health` | Publik | Mengecek status server |

### Autentikasi (`/api/auth`)

| Method | Endpoint             | Auth         | Request                                 | Deskripsi                                                       |
| :----- | :------------------- | :----------- | :-------------------------------------- | :-------------------------------------------------------------- |
| `POST` | `/api/auth/register` | Publik       | name: str, username: str, password: str | Registrasi kasir baru (akun pertama otomatis berstatus `admin`) |
| `POST` | `/api/auth/login`    | Publik       | username: str, password: str            | Login dan mendapatkan token JWT                                 |
| `GET`  | `/api/auth/me`       | Bearer Token | -                                       | Mengambil profil kasir yang sedang login                        |

## Roadmap Pengembangan

- [x] Fondasi proyek, konfigurasi SQLite, & auto-migration
- [x] Modul Autentikasi (`users`, JWT middleware, register, login, profil)
- [ ] Modul Master Meja (`tables`)
- [ ] Modul Master Menu & Varian Opsi (`menus`, `menu_options`)
- [ ] Modul Master Diskon (`discounts`)
- [ ] Modul Transaksi & Detail Pesanan (`transactions`, `transaction_items`)
- [ ] Modul Stok Bahan & Pengeluaran (`supplies`, `supply_items`)
