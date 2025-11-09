# ModuGin

Proyek "ModuGin" — sebuah kerangka API modular dengan penempatan kode terpisah per modul.

Struktur direktori yang dibuat:

```
ModuGin
 ├─ internal
 │  ├─ pkg
 │  └─ app
 └─ modules
    └─ auth
```

Kontrak singkat:
- `internal/pkg` untuk paket-paket internal (util, config, middleware, dll).
- `internal/app` untuk inisialisasi aplikasi (router, server bootstrap, wiring).
- `modules/[nama]` berisi modul-modul domain (contoh: `auth`, `user`, `product`).

Contoh: modul `modules/auth` berisi handler, service, dan model yang spesifik untuk autentikasi.

Cara pakai singkat:
- Tambahkan modul baru di `modules/<nama>`.
- Letakkan kode yang dapat dipakai ulang di `internal/pkg`.
- Gunakan `internal/app` untuk meng-hubungkan modul ke router dan start server.
