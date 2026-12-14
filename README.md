# Hadir backend Go

Branch `staging-be` berisi API Go dan PostgreSQL. Frontend berasal dari branch `staging-fe` pada repositori yang sama. API memakai prefix `/api`, autentikasi cookie, biodata murid/guru, impor Excel, absensi QR, koreksi, audit, dan rekap.

## Dokploy staging

Gunakan resource Docker Compose staging yang sudah menjalankan PostgreSQL. Catat nama project Compose dan nama volume database saat ini, lalu buat backup sebelum mengganti branch.

1. Simpan backup melalui terminal service `db`, atau melalui CLI host berikut. Gunakan path Compose dan project yang ditampilkan Dokploy.

   ```bash
   umask 077
   docker compose exec -T db sh -c 'export PGPASSWORD="$POSTGRES_PASSWORD"; exec pg_dump -h 127.0.0.1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc' > hadir-staging-before-split.dump
   ```

2. Ubah sumber resource tersebut ke branch `staging-be`, file `compose.yaml` di root, dengan mode Docker Compose. Pertahankan nilai `POSTGRES_DB`, `POSTGRES_USER`, dan `POSTGRES_PASSWORD` yang sedang dipakai. Isi `FRONTEND_ORIGIN=https://hadir-staging.ekozenlabs.cloud`.
3. Periksa Preview Compose. Service `db` memakai volume bernama sama dengan deployment lama dan service `api` dapat menjangkau `db`. Key volume `postgres_data` dan mount database tetap menjadi acuan. Jika nama volume hasil preview berubah, hubungkan volume lama secara eksplisit dengan deklarasi berikut sebelum deploy, menggunakan nama volume yang dicatat pada langkah awal.

   ```yaml
   volumes:
     postgres_data:
       external: true
       name: NAMA_VOLUME_LAMA
   ```

4. Siapkan resource FE baru dari branch `staging-fe` dengan env yang tercantum pada README frontend. Pada saat peralihan, lepas entri domain yang mengarah ke service `web` pada resource backend lama. Resource backend hasil pemisahan menyediakan service `api` dan `db`. Buat DNS `api.hadir-staging.ekozenlabs.cloud` menuju host Dokploy. Tambahkan domain itu ke service `api`, port `8080`, path `/`, lalu aktifkan HTTPS. PostgreSQL memakai jaringan internal `app`. Periksa Preview Compose untuk konektivitas jaringan setelah domain ditambahkan.
5. Deploy dan periksa `https://api.hadir-staging.ekozenlabs.cloud/readyz`. Perubahan domain di Dokploy diterapkan saat deployment. [Dokumentasi domain Compose](https://docs.dokploy.com/docs/core/docker-compose/domains)
6. Ubah routing domain FE setelah aplikasi dari branch `staging-fe` siap. Browser perlu login kembali karena sesi baru diterbitkan pada host API.

## Environment

Salin `.env.example` ke `.env` untuk lokal atau isi nilai di Environment Dokploy.

| Variabel | Pemakaian |
| --- | --- |
| `POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD` | Kredensial database Compose |
| `FRONTEND_ORIGIN` | Origin FE HTTPS persis, misalnya `https://hadir-staging.ekozenlabs.cloud` |
| `DATABASE_URL` atau `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_SSLMODE` | Koneksi untuk proses Go yang dijalankan langsung |
| `HTTP_ADDR` | Alamat listener Go, Compose menggunakan `0.0.0.0:8080` |
| `COOKIE_SECURE` | Compose produksi menetapkan `true`. Lokal HTTP loopback menggunakan `false` |

Origin FE harus berupa skema dan host, termasuk port bila ada. HTTPS didukung untuk staging/produksi. HTTP digunakan untuk pengembangan loopback. FE dan API ditempatkan pada HTTPS dengan induk domain yang sama agar cookie `SameSite=Strict` terkirim. Cookie host API memakai `HttpOnly` dan `Secure`.

## Menjalankan lokal

Persyaratan Go 1.27+, PostgreSQL 17, atau Docker Engine dengan Compose.

```bash
cp .env.example .env
# Isi kredensial database lokal.
docker compose -f compose.yaml -f compose.local.yaml up --build -d
sh backend/deploy/smoke.sh http://localhost:18089 http://localhost:18088
```

Overlay lokal memasang API di `127.0.0.1:18089`, FE yang diizinkan adalah `http://localhost:18088`. Gunakan kredensial lokal berbeda saat mengisi contoh env.

Untuk menjalankan Go langsung dari folder `backend`, isi konfigurasi database dan `FRONTEND_ORIGIN`, lalu jalankan `go run ./cmd/hadir migrate` dan `go run ./cmd/hadir serve`.

Buat Super Admin pertama hanya pada database baru atau jika akun belum tersedia. Masuk ke container API lalu baca kata sandi secara interaktif.

```bash
docker compose exec api sh
read -r -p 'Username Super Admin: ' ADMIN_USERNAME
read -r -s -p 'Kata sandi minimal 12 karakter: ' ADMIN_PASSWORD
echo
export ADMIN_USERNAME ADMIN_PASSWORD
/app/hadir create-admin
unset ADMIN_USERNAME ADMIN_PASSWORD
exit
```

## Pemeriksaan

```bash
cd backend
go test ./...
go vet ./...
# TEST_DATABASE_URL menjalankan tes integrasi pada database sementara bernama hadir_stage1_test.
```

Untuk staging, jalankan `sh backend/deploy/smoke.sh https://api.hadir-staging.ekozenlabs.cloud https://hadir-staging.ekozenlabs.cloud`, lalu uji login dari frontend, unduhan dan impor Excel, serta alur absensi. Hasil tes integrasi memakai database uji yang dapat dikosongkan oleh suite.

## Revisi staging Desember 2026

Login menggunakan username, dengan 1–64 karakter huruf, angka, titik, garis bawah, atau tanda hubung. Username disimpan sebagai huruf kecil. Akun lama otomatis mendapat username dari bagian email sebelum `@`. Karakter lain diganti `-`, awalan diperbaiki dengan `user-`, panjang dasar dibatasi 48 karakter, dan benturan mendapat akhiran `-2`, `-3`, dan seterusnya dalam urutan email lalu ID. Kata sandi dan sesi yang ada tetap berlaku.

Sesudah migrasi, lihat pemetaan akun lama melalui terminal container API dengan `/app/hadir list-usernames`. Perintah ini mencetak JSON email lama dan username, tanpa kata sandi. Buat akun baru memakai `ADMIN_USERNAME` pada perintah `create-admin` di atas.

Label peran adalah Operator (`petugas`), Admin (`operator`), dan Super Admin (`pengelola`). Hak akses mengikuti kode peran tersebut. Super Admin dapat melihat input kata sandi baru saat membuat/reset akun. Database menyimpan hash Argon2id.

Jadwal Senin–Minggu memuat hari aktif, jam masuk dan pulang untuk murid, guru, serta staf. Migrasi menyalin jam lama ke tujuh hari aktif. Riwayat jadwal dipakai untuk tanggal pencatatan manual dan rekap. Jadwal baru berlaku mulai tanggal sekolah saat disimpan. Jam pulang merupakan informasi jadwal, dengan jeda pemindaian pulang tetap lima menit setelah masuk.

Kategori staf disimpan sebagai `employee_category=staf` pada peserta dengan `role=guru`. Guru lama mendapat kategori `guru`. Token QR dan catatan presensi dipertahankan.

`GET /api/reports/class?class=9&parallel=3&from=2026-12-01&to=2026-12-13` tersedia untuk Admin dan Super Admin. `parallel=*` memilih semua paralel, sedangkan nilai kosong memilih paralel yang belum diisi. Periode maksimal 366 hari sampai tanggal sekolah saat ini. Tambahkan `format=xlsx` untuk mengunduh matriks yang sama, dengan nomor induk sebagai teks dan total per status.

Deployment revisi dilakukan berurutan pada resource staging BE lalu FE, setelah backup database. Compose Path staging tetap `compose.yaml`. Setelah deployment, periksa readiness, pemetaan username, login, jadwal, dan ekspor. Untuk rollback aplikasi yang mendahului migrasi username, pulihkan backup database sebelum menjalankan kode lama karena akun baru dapat memiliki email kosong.


## Rekap dan Excel direktori

`GET /api/reports/class` menerima `kind=murid` beserta `class` dan `parallel`, atau `kind=guru` beserta `employee_category=all|guru|staf` dan opsional `group` untuk bagian. Gunakan `from` dan `to` dengan periode maksimal 366 hari. Parameter `page` memilih halaman berisi 20 peserta. Respons menambahkan `total`, `page`, dan `page_size`. Permintaan tanpa `kind` memakai murid dan permintaan tanpa `page` mempertahankan hasil lengkap untuk pemanggil lama. `format=xlsx` mengunduh matriks status, sedangkan `format=csv` mengunduh rincian harian termasuk jam, status, dan keterangan. Ekspor mencakup seluruh peserta sesuai filter. Sel identitas pada Excel memakai teks. CSV memberi awalan apostrof pada nomor bernol awal dan nilai yang dapat dibaca sebagai formula.

Endpoint Excel tersedia bagi Admin dan Super Admin.

- `GET /api/students/export` mengunduh biodata murid dengan sembilan kolom sesuai template impor.
- `GET /api/employees/export` mengunduh sheet `Guru & Staf` dengan kolom `NIP`, `NAMA`, `KATEGORI`, `BAGIAN`.
- Ekspor direktori menerima `q`, `group`, `parallel` dan `employee_category`. `parallel=*` atau parameter yang dihilangkan mencakup semua paralel. Nilai kosong memilih paralel yang belum diisi.
- `GET /api/employees/import/template` mengunduh template kosong dan sheet contoh.
- `POST /api/employees/import?mode=preview|commit` menerima body biner XLSX dengan Content-Type Excel. Batas unggahan 1 MiB dan 5.000 baris. NIP harus berupa sel teks, kategori berisi `guru` atau `staf`. Preview menunjukkan baris baru, dilewati, dan bermasalah. Commit memvalidasi ulang dalam transaksi dan menyimpan seluruh baris valid bersama. Nomor yang sudah terdaftar sebagai pegawai dilewati. Konflik dengan NIS Lokal murid atau masalah validasi menggagalkan penyimpanan file.

Pembaruan ini memakai struktur database yang sudah tersedia. Terapkan resource `staging-be` kemudian `staging-fe`, dengan Compose Path `compose.yaml` dan konfigurasi domain BE/FE sesuai bagian Dokploy di atas.


## Rekap Harian, Per Orang, dan Bulanan

Endpoint `GET /api/reports/class` mendukung mode berikut bagi Admin dan Super Admin.

| Mode | Parameter | Hasil |
| --- | --- | --- |
| `daily` | `from` dan `to` berisi tanggal yang sama, beserta filter peserta | Satu baris per peserta dengan `entries` berisi rincian presensi hari tersebut |
| `person` | `person_id`, `kind`, `from`, `to` | Satu peserta dengan riwayat tanggal terbaru di atas. Filter kelas/bagian diabaikan karena identitas dipilih lewat ID. `kind` mengikuti role peserta. |
| `monthly` | `month=YYYY-MM`, beserta filter peserta | Total status per peserta untuk bulan terpilih. Bulan berjalan berakhir di tanggal sekolah hari ini. |

`kind=murid` memakai `class` dan `parallel`, sedangkan `kind=guru` memakai opsional `employee_category` serta `group`. Jam pada `entries` berupa timestamp ISO, dengan `timezone` sekolah pada respons. Detail memuat ID catatan jika tersedia, tanggal, status, masuk/pulang nullable, menit terlambat, keterangan, dan sumber. Rekap menyertakan hari tanpa catatan menggunakan status Belum absen atau Libur sesuai riwayat jadwal. `totals.Hadir` adalah Tepat waktu ditambah Terlambat. Alpa, Izin, dan Sakit mengikuti catatan yang tersimpan.

`page` memakai 20 peserta pada Harian/Bulanan atau 20 tanggal pada Per Orang. `total` mengikuti satuan pagination tersebut. Ringkasan total Per Orang selalu dihitung untuk seluruh rentang. Semua ekspor mengabaikan pembatasan halaman. `format=xlsx` mengikuti bentuk tab, sedangkan `format=csv` memuat rincian setiap peserta per tanggal. Bulan mendatang ditolak. Rentang Per Orang maksimal 366 hari sampai hari ini. Permintaan tanpa `mode` mempertahankan bentuk rekap sebelumnya.

Kalender bulanan mengambil detail hanya saat peserta dibuka, menggunakan `mode=person` dan tanggal awal/akhir bulan tanpa parameter halaman. Pengelompokan peserta menggunakan kelas/bagian terkini pada direktori. Perubahan ini memakai struktur database yang tersedia. Deploy backend sebelum frontend.
