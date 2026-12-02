# Trading Barang ERP — Vercel Edition (Tanpa VPS)

Versi full-stack serverless dari aplikasi **Trading Barang ERP** (Vue 3 + Vite + Go/Gin + PostgreSQL) yang dirancang berjalan **100% di ekosistem Vercel tanpa VPS**:

- **Frontend:** Vue 3 + Vite + Tailwind CSS (Static Hosting / CDN Vercel)
- **Backend API:** Go + Gin (`api/index.go` sebagai Vercel Serverless Function)
- **Database:** Neon Postgres (via **Vercel Storage**)
- **Foto Produk:** Vercel Blob (via **Vercel Storage**, otomatis fallback ke `./uploads/products/` saat dev lokal)

---

## Cara Deploy ke Vercel (Langkah demi Langkah)

### 1. Push ke GitHub
```bash
cd /home/sofyan/Developments/trading-barang-vercel
git init
git add .
git commit -m "Initial Vercel serverless setup"
git branch -M main
git remote add origin https://github.com/<username>/<repo-baru>.git
git push -u origin main
```

### 2. Import Project di Vercel Dashboard
1. Buka [Vercel Dashboard](https://vercel.com/dashboard) → klik **Add New → Project**.
2. Pilih repository GitHub yang baru dibuat.
3. Biarkan **Root Directory** di root (`./`) — `vercel.json` akan otomatis membangun `frontend/` dan men-deploy Go API di `api/index.go`.
4. Klik **Deploy** terlebih dahulu (atau tambahkan Environment Variables dulu sebelum deploy pertama).

### 3. Tambahkan Database & Penyimpanan Foto (Tab Storage)
Masuk ke project Anda di Vercel → buka tab **Storage**:
1. **Database PostgreSQL:**
   - Klik **Create Database** → pilih **Neon (Serverless Postgres)** → hubungkan ke project ini.
   - Vercel otomatis menambahkan variabel `DATABASE_URL`.
2. **Foto Produk (Vercel Blob):**
   - Klik **Create Storage** → pilih **Blob** → hubungkan ke project ini.
   - Vercel otomatis menambahkan variabel `BLOB_READ_WRITE_TOKEN`.

### 4. Konfigurasi Environment Variables
Buka **Settings → Environment Variables** di project Vercel dan tambahkan:

| Key | Value | Keterangan |
|---|---|---|
| `JWT_SECRET` | *(hasil `openssl rand -hex 32`)* | Wajib — kunci signing JWT |
| `GIN_MODE` | `release` | Mode production Gin |
| `AUTO_SEED` | `true` | Hanya pada deploy pertama untuk membuat data awal, lalu ubah ke `false` |
| `AUTO_MIGRATE` | `true` | Setelah tabel terbentuk, bisa diubah ke `false` agar cold start lebih cepat |

> **Catatan:** `VITE_API_BASE_URL` dan `ALLOWED_ORIGIN` **tidak perlu diisi** karena frontend dan backend berjalan di domain yang sama.

### 5. Redeploy & Verifikasi
1. Buka tab **Deployments** → klik **Redeploy** agar seluruh environment variables aktif.
2. Uji endpoint health check: `https://<project-anda>.vercel.app/ping` → harus merespons `{"message":"pong"}`.
3. Login ke aplikasi dengan akun default:
   - **Admin:** `admin` / `password`
   - **Staff:** `staff` / `password`
4. **Segera ubah password akun default** di menu Pengaturan Pengguna, lalu set `AUTO_SEED=false` di Vercel Environment Variables.

---

## Pengembangan Lokal

### Backend (Go)
```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/erp_pkp?sslmode=disable"
export JWT_SECRET="local-dev-secret-minimal-32-karakter"
go run ./backend
```

### Frontend (Vue + Vite)
```bash
cd frontend
npm install
npm run dev
```

Frontend dev server otomatis mengarah ke `http://localhost:8080`, dan upload foto produk otomatis tersimpan di `./uploads/products/` selama `BLOB_READ_WRITE_TOKEN` tidak diset.
