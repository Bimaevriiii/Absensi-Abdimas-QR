# Hadir frontend React PWA

Branch `staging-fe` berisi frontend React/Vite yang disajikan Nginx. API Go dan PostgreSQL berasal dari branch `staging-be` pada repositori yang sama. Frontend menampilkan direktori murid/guru, impor Excel, absensi, dan rekap melalui API yang diatur saat container mulai.

## Dokploy staging

1. Buat resource Docker Compose baru dari repositori ini, branch `staging-fe`, file `compose.yaml` di root.
2. Isi Environment `API_ORIGIN=https://api.hadir-staging.ekozenlabs.cloud`.
3. Siapkan DNS dan sertifikat HTTPS untuk API dari resource `staging-be`. Periksa endpoint `https://api.hadir-staging.ekozenlabs.cloud/readyz` terlebih dahulu.
4. Pada tab Domains, arahkan `hadir-staging.ekozenlabs.cloud` ke service `web`, port `8080`, path `/`, dengan HTTPS. Pindahkan routing domain dari resource lama ke resource ini saat FE siap. Deploy ulang untuk menerapkan domain. [Dokumentasi domain Compose](https://docs.dokploy.com/docs/core/docker-compose/domains)
5. Jalankan smoke test berikut dan login kembali dari frontend.

```bash
sh frontend/smoke.sh https://hadir-staging.ekozenlabs.cloud https://api.hadir-staging.ekozenlabs.cloud
```

`API_ORIGIN` merupakan origin API publik yang dapat dijangkau browser, misalnya `https://api.hadir.com`. Runtime config dan CSP dihasilkan dari env saat container mulai. Mengubah env memerlukan restart atau redeploy container. FE dan API memakai HTTPS dengan induk domain yang sama agar cookie sesi `SameSite=Strict` dapat dipakai.

## Menjalankan lokal

Persyaratan Node.js 22.13+, npm, atau Docker Engine dengan Compose.

```bash
cp .env.example .env
docker compose -f compose.yaml -f compose.local.yaml up --build -d
sh frontend/smoke.sh http://localhost:18088 http://localhost:18089
```

Buka `http://localhost:18088`. Jalankan backend dari branch `staging-be` pada `http://localhost:18089`. Overlay lokal menetapkan alamat API tersebut.

Untuk pengembangan tanpa Docker, jalankan dari folder `frontend`.

```bash
npm ci
API_ORIGIN=http://localhost:18089 npm run dev -- --host localhost --port 18088
npm run build
API_ORIGIN=http://localhost:18089 npm run preview -- --host localhost --port 18088
```

Vite menyediakan runtime config untuk dev/preview. Image produksi menggunakan script runtime dan Nginx. Cookie dikirim dengan `credentials: include`, sedangkan backend mengizinkan origin frontend secara persis melalui env `FRONTEND_ORIGIN`.

## Pemeriksaan

Uji login, refresh halaman, logout, direktori desktop/ponsel, unduh template, preview dan simpan Excel, scan QR, rekap, manifest, serta service worker. Validasi HTTP dan HTTPS lintas origin dijalankan dari browser. Ponsel untuk pemindaian kamera dan instalasi PWA membutuhkan domain HTTPS yang dapat dijangkau perangkat.

Image Nginx menggunakan port 8080 dan script startup menulis runtime config ke direktori sementara. [Dokumentasi image Nginx unprivileged](https://github.com/nginx/docker-nginx-unprivileged/blob/main/README.md)

## Revisi staging Desember 2026

Login memakai username dan kata sandi. Tombol mata menampilkan atau menyembunyikan input kata sandi pada login dan formulir akun Super Admin. Label peran adalah Operator untuk penjaga gerbang, Admin untuk operator administrasi, dan Super Admin untuk pengelola.

Pada Kartu QR, atur filter peserta, kelas/bagian, paralel atau kategori staf, lalu pilih **Unduh semua kartu PDF**. Satu berkas memuat enam kartu per halaman A4. Peserta aktif sesuai filter menjadi isi ekspor.

Pengaturan menyediakan jadwal Senin–Minggu untuk murid, guru, dan staf. Super Admin memilih hari aktif/libur serta jam masuk dan pulang. Tabel Guru & Staf menyediakan kategori Guru dan Staf nonpengajar.

Rekap absensi memakai satu tabel. Pilih Murid beserta kelas/paralel atau Guru & Staf beserta kategori/bagian, lalu periode maksimal 366 hari. **Excel rekap** dan **CSV detail** mengunduh seluruh peserta sesuai filter. Tabel menampilkan 20 peserta per halaman.

Deploy backend revisi sebelum frontend. Pertahankan `API_ORIGIN` resource FE menuju API staging dan `FRONTEND_ORIGIN` API menuju domain FE staging. Compose Path staging adalah `compose.yaml`.


## Pembaruan direktori dan jadwal

Direktori Murid dan Guru & Staf menyediakan **Unduh contoh Excel**, **Impor Excel**, dan **Ekspor data**. Untuk pegawai, isi sheet `Guru & Staf` dengan kolom `NIP`, `NAMA`, `KATEGORI`, `BAGIAN`. Kategori berisi `guru` atau `staf`. Gunakan tipe Teks untuk nomor induk. Periksa file, perbaiki masalah yang ditampilkan, lalu simpan. Batas unggahan 1 MiB dan 5.000 baris. Impor ulang melewati identitas yang sudah terdaftar. Ekspor direktori mengikuti filter dan mencakup semua halaman.

Catatan manual dan koreksi memakai pencarian peserta. Pilih kategori, lalu kelas untuk murid, kemudian cari nama, NISN, NIS Lokal, atau NIP. Untuk koreksi, pilih tanggal catatan. Super Admin memberi alasan setiap koreksi.

Tabel direktori, rekap, dan akun memakai 20 baris per halaman. Kartu QR, hasil pencarian peserta, riwayat perubahan, dan daftar masalah impor juga memakai pagination. Unduh semua kartu PDF tetap mencakup seluruh hasil filter aktif.

Pada Pengaturan, pilih hari Senin–Minggu untuk mengedit jam Murid, Guru, dan Staf. Perubahan pada beberapa hari disimpan bersama melalui **Simpan pengaturan**. Penanda pada hari membantu menemukan jam yang perlu diperbaiki.
