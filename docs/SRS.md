# Software Requirements Specification (SRS)
## Weekleen — Personal Cleanup & Sorting Tracker

| | |
|---|---|
| **Versi** | 1.0 |
| **Tanggal** | 2026-07-01 |
| **Penulis** | Layen (ASF) |
| **Status** | Draft |
| **Referensi** | BRD v1.1 |

---

## 1. Pendahuluan

### 1.1 Tujuan Dokumen
Dokumen ini mendefinisikan kebutuhan fungsional dan non-fungsional dari aplikasi Weekleen MVP. Dokumen ini menjadi acuan utama untuk desain sistem, implementasi, dan pengujian.

### 1.2 Ruang Lingkup
SRS ini mencakup **MVP Weekleen** — personal cleanup tracker dengan gamifikasi untuk relawan ASF. Fitur sesi bersama dan integrasi OAuth tidak termasuk dalam scope dokumen ini (Phase 2).

### 1.3 Definisi & Singkatan

| Istilah | Definisi |
|---|---|
| **Sesi** | Satu kegiatan cleanup yang di-log oleh user |
| **XP** | Experience Points — poin yang terakumulasi dari setiap sesi |
| **Achievement** | Badge yang diperoleh user saat mencapai milestone tertentu |
| **Leaderboard** | Halaman ranking user berdasarkan total XP |
| **LVP** | Low Value Plastics |
| **HVP** | High Value Plastics |
| **B3** | Bahan Berbahaya dan Beracun (baterai, lampu, oli, dll) |

---

## 2. Gambaran Sistem

### 2.1 Perspektif Produk
Weekleen adalah aplikasi web yang memungkinkan individu mencatat aktivitas cleanup dan sorting sampah pribadi mereka, mendapatkan XP dan achievement, serta melihat progress diri dan komunitas melalui leaderboard.

### 2.2 Fungsi Utama (ringkasan)
- Registrasi dan autentikasi user
- Log sesi cleanup pribadi
- Kalkulasi XP otomatis
- Personal dashboard
- Achievement system
- Leaderboard komunitas

### 2.3 Karakteristik User

| Tipe User | Deskripsi |
|---|---|
| **Relawan** | User utama. Mendaftar, log sesi, lihat dashboard dan leaderboard. |
| **Admin** | Relawan dengan akses tambahan. Bisa melihat data agregat semua user, mengelola kategori, dan moderasi konten. |

### 2.4 Asumsi & Ketergantungan
- Aplikasi diakses via web browser, mobile-responsive
- Deployed di VPS ≤ 1 vCPU / 1 GB RAM
- Stack: Go + HTMX + Tailwind + PostgreSQL
- Tidak memerlukan mode offline

---

## 3. Kebutuhan Fungsional

Format user story: `Sebagai [user], saya bisa [aksi], sehingga [manfaat].`

---

### 3.1 Autentikasi

**FR-AUTH-01 — Registrasi**
Sebagai pengunjung, saya bisa mendaftar akun baru dengan mengisi username dan password, sehingga saya punya akun personal di Weekleen.

- Username harus unik, 3–30 karakter, alphanumeric + underscore
- Password minimal 8 karakter
- Setelah registrasi, user langsung login otomatis

**FR-AUTH-02 — Login**
Sebagai user terdaftar, saya bisa login dengan username dan password saya.

**FR-AUTH-03 — Logout**
Sebagai user yang sedang login, saya bisa logout dari sesi saya.

**FR-AUTH-04 — Ganti Password**
Sebagai user yang sedang login, saya bisa mengganti password saya dengan memasukkan password lama dan password baru.

> **Catatan Phase 2:** Kolom `email` dan `google_id` sudah disiapkan di skema database sejak MVP (nullable), untuk memudahkan migrasi ke email/OAuth auth tanpa kehilangan data.

---

### 3.2 Log Sesi Cleanup

**FR-SESSION-01 — Buat Log Sesi**
Sebagai relawan, saya bisa mencatat sesi cleanup yang saya lakukan dengan mengisi form berikut:

| Field | Tipe | Wajib | Keterangan |
|---|---|---|---|
| Lokasi | Text | Ya | Nama lokasi bebas (misal: "Sungai Ciliwung, Depok") |
| Tanggal | Date | Ya | Default: hari ini |
| Jam mulai | Time | Ya | |
| Jam selesai | Time | Ya | Harus setelah jam mulai |
| Catatan | Text | Tidak | Deskripsi bebas, maks 500 karakter |

**FR-SESSION-02 — Input Data Sampah per Sesi**
Dalam form yang sama, user mengisi data sampah yang dikumpulkan:

| Field | Tipe | Wajib | Keterangan |
|---|---|---|---|
| LVP (gram) | Number | Tidak | Low Value Plastics |
| HVP (gram) | Number | Tidak | High Value Plastics |
| Residue (gram) | Number | Tidak | Sampah non-plastik lainnya |
| Organik (gram) | Number | Tidak | Sampah organik |
| B3 (gram) | Number | Tidak | Bahan Berbahaya dan Beracun |

- Minimal satu kategori harus diisi (tidak boleh semua nol)
- Nilai tidak boleh negatif

**FR-SESSION-03 — Lihat Riwayat Sesi**
Sebagai relawan, saya bisa melihat daftar semua sesi cleanup yang pernah saya catat, diurutkan dari yang terbaru.

**FR-SESSION-04 — Lihat Detail Sesi**
Sebagai relawan, saya bisa membuka detail satu sesi untuk melihat semua data yang saya input.

**FR-SESSION-05 — Edit Log Sesi**
Sebagai relawan, saya bisa mengedit sesi yang sudah saya catat, selama sesi tersebut belum lebih dari 7 hari yang lalu.

**FR-SESSION-06 — Hapus Log Sesi**
Sebagai relawan, saya bisa menghapus sesi yang sudah saya catat. XP dari sesi tersebut akan dikurangi dari total XP saya.

---

### 3.3 Sistem XP & Poin

**FR-XP-01 — Kalkulasi XP Otomatis**
Sistem menghitung XP secara otomatis setiap kali sesi baru di-submit, berdasarkan formula berikut:

```
Base XP     = durasi sesi (menit) × 1
Weight XP   = total sampah terkumpul (gram) ÷ 100   [dibulatkan ke bawah]
Variety XP  = jumlah kategori yang diisi × 5

Total XP = Base XP + Weight XP + Variety XP
```

**Contoh:**
- Sesi 60 menit, 500g LVP + 200g Organik = 2 kategori
- Base: 60, Weight: 7, Variety: 10 → **Total: 77 XP**

> Formula ini bersifat v1 dan dapat di-tweak tanpa breaking change karena XP di-recalculate dari data mentah.

**FR-XP-02 — Total XP Terakumulasi**
XP dari semua sesi dijumlahkan menjadi total XP user. Total XP ini yang digunakan untuk leaderboard dan penentuan level.

**FR-XP-03 — Level System**
User memiliki level berdasarkan total XP akumulasi:

| Level | Nama | XP Dibutuhkan |
|---|---|---|
| 1 | Pemula | 0 |
| 2 | Relawan | 500 |
| 3 | Penjaga | 1.500 |
| 4 | Pelindung | 3.500 |
| 5 | Pahlawan Hijau | 7.000 |

---

### 3.4 Achievement / Badge

**FR-ACH-01 — Unlock Achievement**
Sistem secara otomatis mengecek dan memberikan achievement setiap kali user menyimpan sesi baru.

**FR-ACH-02 — Daftar Achievement**

| ID | Nama | Kondisi |
|---|---|---|
| ACH-01 | Langkah Pertama | Selesaikan sesi pertama |
| ACH-02 | Konsisten | 5 sesi dalam satu bulan kalender |
| ACH-03 | Rajin | 10 sesi dalam satu bulan kalender |
| ACH-04 | Sortir Pemula | Gunakan 3 kategori dalam satu sesi |
| ACH-05 | Sortir Master | Gunakan semua 5 kategori dalam satu sesi |
| ACH-06 | 1kg Club | Kumpulkan total 1.000g sampah (kumulatif) |
| ACH-07 | 10kg Club | Kumpulkan total 10.000g sampah (kumulatif) |
| ACH-08 | 50kg Club | Kumpulkan total 50.000g sampah (kumulatif) |
| ACH-09 | Maraton | Sesi dengan durasi ≥ 120 menit |
| ACH-10 | B3 Hunter | Log sampah B3 sebanyak 5 kali |

**FR-ACH-03 — Lihat Achievement**
User bisa melihat semua achievement — baik yang sudah diraih maupun yang belum (dengan kondisi tersembunyi / ditampilkan sebagai "?").

---

### 3.5 Personal Dashboard

**FR-DASH-01 — Statistik Ringkasan**
Dashboard user menampilkan:
- Total sesi
- Total durasi cleanup (jam)
- Total sampah terkumpul (kg), dengan breakdown per kategori
- Total XP dan level saat ini
- Jumlah achievement diraih

**FR-DASH-02 — Grafik Aktivitas**
Dashboard menampilkan grafik sederhana aktivitas sesi per minggu/bulan (bar chart jumlah sesi atau total sampah).

**FR-DASH-03 — Sesi Terbaru**
Dashboard menampilkan 5 sesi terakhir dengan info ringkas (tanggal, lokasi, total sampah, XP didapat).

**FR-DASH-04 — Achievement Terbaru**
Dashboard menampilkan achievement yang baru saja diraih (maks 3 terbaru).

---

### 3.6 Leaderboard

**FR-LB-01 — Leaderboard Global**
Halaman leaderboard menampilkan ranking semua user berdasarkan total XP, menampilkan: rank, username, level, total XP, dan total sesi.

**FR-LB-02 — Highlight Posisi Sendiri**
User yang sedang login akan di-highlight posisinya di leaderboard, meskipun tidak berada di halaman pertama.

**FR-LB-03 — Pagination**
Leaderboard menampilkan 20 user per halaman.

---

### 3.7 Profil User

**FR-PROFILE-01 — Lihat Profil Sendiri**
User bisa melihat halaman profil mereka sendiri yang menampilkan: username, level, total XP, statistik singkat, dan daftar achievement.

**FR-PROFILE-02 — Lihat Profil User Lain**
User bisa melihat profil publik user lain (dari leaderboard) — menampilkan info yang sama kecuali data sesi yang bersifat privat.

---

### 3.8 Admin

**FR-ADMIN-01 — Lihat Data Agregat**
Admin bisa melihat ringkasan data seluruh komunitas: total sesi, total user aktif, total sampah terkumpul per kategori.

**FR-ADMIN-02 — Manajemen User**
Admin bisa menonaktifkan akun user yang bermasalah.

---

## 4. Kebutuhan Non-Fungsional

### 4.1 Performa
- **NFR-PERF-01:** Halaman utama (dashboard, leaderboard) harus load dalam < 2 detik pada koneksi normal.
- **NFR-PERF-02:** Aplikasi harus bisa menangani 50 concurrent user pada VPS target (1 vCPU / 1 GB RAM).

### 4.2 Keamanan
- **NFR-SEC-01:** Password disimpan menggunakan bcrypt (cost factor ≥ 12).
- **NFR-SEC-02:** Session menggunakan HTTP-only cookie dengan expiry 7 hari.
- **NFR-SEC-03:** Semua input user di-sanitize sebelum disimpan ke database.
- **NFR-SEC-04:** User hanya bisa edit/hapus sesi milik mereka sendiri.

### 4.3 Kegunaan (Usability)
- **NFR-USE-01:** Form input sesi harus bisa diselesaikan dalam < 2 menit.
- **NFR-USE-02:** Aplikasi harus mobile-responsive dan nyaman digunakan di layar 375px ke atas.

### 4.4 Maintainability
- **NFR-MAIN-01:** Formula XP (FR-XP-01) harus bisa diubah tanpa migrasi data — XP di-recalculate dari data mentah sesi.
- **NFR-MAIN-02:** Daftar achievement (FR-ACH-02) harus bisa ditambah tanpa perubahan skema database.

---

## 5. Batasan Teknis

- Bahasa pemrograman: Go
- Frontend: HTMX + Tailwind CSS
- Database: PostgreSQL (via pgx, raw SQL)
- Deployment: single binary di VPS Linux
- Tidak menggunakan ORM
- Tidak menggunakan JavaScript framework (SPA)

---

## 6. Versi & Riwayat Dokumen

| Versi | Tanggal | Perubahan | Oleh |
|---|---|---|---|
| 1.0 | 2026-07-01 | Draft awal | Layen |

---

*Dokumen ini adalah living document. Kebutuhan baru masuk sebagai amendment bernomor versi.*
