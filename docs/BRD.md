# Business Requirements Document (BRD)
## Weekleen — Personal Cleanup & Sorting Tracker

| | |
|---|---|
| **Versi** | 1.1 |
| **Tanggal** | 2026-07-01 |
| **Penulis** | Layen (ASF) |
| **Status** | Draft |

---

## 1. Latar Belakang

**ASF (Alam Sehat Foundation)** adalah komunitas lingkungan yang menyelenggarakan kegiatan bersih-bersih berbasis sukarela — salah satunya **WEEKLEEN**, sesi cleanup mingguan bersama relawan.

Saat ini tidak ada cara bagi relawan untuk **melacak kontribusi pribadi mereka** secara digital — berapa kali mereka ikut cleanup, berapa sampah yang mereka kumpulkan, jenis sampah apa yang mereka sortir. Semua ini hilang begitu saja setelah setiap sesi.

**Weekleen** (aplikasi) hadir sebagai **personal tracker untuk aktivitas cleanup dan sorting sampah**, dengan elemen gamifikasi yang membuat kontribusi terasa bermakna dan memotivasi konsistensi — mirip seperti Strava untuk lari, atau achievement system di game.

Weekleen dibangun dengan relawan ASF sebagai user pertama, namun dirancang agar bisa digunakan siapa saja yang ingin melacak kontribusi lingkungan pribadi mereka.

---

## 2. Tujuan Bisnis

1. **Memberikan relawan cara untuk melacak kontribusi pribadi** mereka dalam kegiatan cleanup dan sorting sampah.
2. **Mendorong konsistensi dan motivasi** melalui sistem gamifikasi (poin, XP, badge/achievement).
3. **Membangun rasa komunitas** melalui leaderboard yang menampilkan kontribusi antar sesama relawan.
4. **Menyediakan fondasi data** yang suatu saat bisa digunakan untuk laporan dampak ASF kepada pihak eksternal.
5. **Membangun platform** yang bisa di-generalize untuk komunitas cleanup di luar ASF di masa depan.

---

## 3. Ruang Lingkup (Scope)

### 3.1 MVP — Dalam Scope

- Registrasi dan login akun personal relawan
- Input log sesi cleanup pribadi: lokasi, jam mulai & selesai, sampah terkumpul, kategori sortir
- Kalkulasi poin/XP otomatis dari setiap log sesi
- Personal dashboard: ringkasan statistik dan riwayat sesi pribadi
- Achievement/badge system berdasarkan milestone personal
- Leaderboard komunitas

### 3.2 Phase 2 — Direncanakan, Belum Sekarang

- Sesi bersama / join event cleanup (koordinasi grup)
- Foto dokumentasi per sesi
- Komentar atau reaksi sosial antar user

### 3.3 Out-of-Scope untuk Saat Ini

- Sistem donasi atau pembayaran
- Notifikasi push / SMS / email otomatis
- Aplikasi mobile native (iOS/Android)
- Multi-tenant / multi-organisasi
- Integrasi peta interaktif

---

## 4. Stakeholder

| Stakeholder | Peran | Kepentingan |
|---|---|---|
| **Relawan / User** | User utama | Log sesi pribadi, lihat progress, dapat achievement |
| **ASF (organisasi)** | Operator awal | Data kontribusi relawan, fondasi untuk laporan dampak |
| **Sponsor / Donatur** | Pemirsa eksternal (Phase 3) | Melihat ringkasan dampak komunitas secara agregat |
| **Developer (Layen)** | Builder & maintainer | Membangun dan memelihara aplikasi |

---

## 5. Kebutuhan Bisnis (Business Needs)

### BN-01 — Log Sesi Pribadi
User harus bisa mencatat sesi cleanup yang mereka lakukan sendiri, dengan data: lokasi, jam mulai, jam selesai, estimasi sampah terkumpul (berat/volume), dan kategori sampah yang disortir.

### BN-02 — Sistem Poin & XP
Setiap sesi yang di-log harus menghasilkan poin/XP secara otomatis berdasarkan durasi, volume sampah, dan variasi kategori sortir. Ini adalah fondasi gamifikasi.

### BN-03 — Achievement / Badge
User bisa mendapatkan badge atau achievement berdasarkan milestone pribadi — misalnya: sesi pertama, 10 sesi berturut-turut, total 100kg sampah, dll. Sifatnya personal, bukan kompetitif.

### BN-04 — Personal Dashboard
User harus punya halaman profil/dashboard yang menampilkan: total sesi, total sampah terkumpul, breakdown per kategori sortir, XP/level saat ini, dan daftar achievement yang diraih.

### BN-05 — Leaderboard Komunitas
Harus ada leaderboard yang menampilkan ranking user berdasarkan total XP atau kontribusi, agar ada rasa komunitas dan motivasi sosial yang ringan.

---

## 6. Asumsi

- Aplikasi diakses melalui web browser (mobile-responsive).
- Koneksi internet tersedia saat penggunaan — tidak perlu mode offline.
- Bahasa antarmuka: Bahasa Indonesia (pertimbangkan English untuk versi generalized).
- Aplikasi di-deploy di VPS dengan spesifikasi terbatas (≤ 1 vCPU, ≤ 1 GB RAM).
- User pertama adalah relawan ASF yang sudah aktif dan familiar dengan kegiatan cleanup.
- Tidak ada migrasi data dari sistem lama.

---

## 7. Risiko

| Risiko | Mitigasi |
|---|---|
| Adoption rendah jika input log terasa merepotkan | Form input sesederhana dan secepat mungkin — prioritas UX |
| Sistem poin terasa tidak adil atau tidak memuaskan | Definisikan formula poin dengan jelas sejak awal, bisa di-tweak |
| Scope creep ke fitur sesi bersama sebelum core personal stabil | Disiplin pada phase boundary — sesi bersama masuk Phase 2 |
| Gamifikasi terasa "flat" setelah beberapa waktu | Rancang achievement system yang cukup dalam sejak awal |

---

## 8. Kriteria Keberhasilan (MVP)

- Relawan ASF bisa log sesi cleanup mereka sendiri dalam waktu < 2 menit.
- Setelah 3 sesi, user bisa melihat progress pribadi yang terasa bermakna di dashboard.
- Leaderboard aktif dengan minimal data dari relawan ASF yang sudah ada.
- Aplikasi berjalan stabil di VPS target.

---

## 9. Versi & Riwayat Dokumen

| Versi | Tanggal | Perubahan | Oleh |
|---|---|---|---|
| 1.0 | 2026-06-27 | Draft awal (framing koordinator-centric) | Layen |
| 1.1 | 2026-07-01 | Revisi besar: reframe ke personal tracking app + gamifikasi | Layen |

---

*Dokumen ini adalah living document. Update seiring perkembangan diskusi dan implementasi.*
