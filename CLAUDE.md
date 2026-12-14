# CLAUDE.md — agent-terminal

Aturan kerja untuk AI agent di project ini. Instruksi user di chat selalu menang
jika bertentangan dengan file ini.

## 1. Struktur

```
<project-root>/           # source code + repo git (satu-satunya repo)
├── cmd/agent-terminal/   # entry point CLI
├── internal/term/        # sesi pty + emulator VT + grid sel
├── internal/render/      # font, raster glyph, PNG
├── internal/cli/         # orkestrasi: run, script, serve
├── skills/agent-terminal/ # SKILL.md untuk Claude Code
└── .claude-plugin/       # manifest plugin
```

Kode dan git di root project. Jangan taruh dokumen internal di root project.

## 2. Aturan implementasi

- **Go, bukan bahasa lain.** Standar library lebih dulu; dependency baru butuh
  alasan yang jelas.
- **Satu file satu tanggung jawab.** Kalau sebuah file melewati 200 baris, pecah
  di batas tanggung jawab, bukan di tengah fungsi. Target repo ini: semua file
  di bawah 200 baris, tidak ada file di atas 1000.
- **Kode ini ditulis untuk dibaca agent.** Nama yang jelas lebih baik daripada
  komentar. Komentar hanya untuk keputusan yang tidak terlihat dari kode.
- **Kesalahan harus eksplisit.** Tidak ada error yang di-swallow, tidak ada
  `any` atau `interface{}` yang diteruskan, tidak ada cast unsafe.
- **Perubahan minimal.** Edit hanya file yang memang perlu berubah. Jangan
  format ulang kode yang tidak disentuh.
- **Test untuk logika baru.** Satu test kecil untuk setiap cabang, loop, atau
  parser yang ditambahkan. Test tidak boleh sleep dan tidak boleh accessed
  jaringan.

## 3. Perintah

```bash
go build ./...                 # build
go vet ./...                   # vet
go test ./...                  # test
gofmt -l .                     # cek format (jalankan gofmt -w hanya pada file yang disentuh)
```

Semua perintah build dan test berjalan di container, bukan di host:

```bash
docker run --rm --user "$(id -u):$(id -g)" --cap-drop=ALL \
  --security-opt no-new-privileges --memory 3g --cpus 2 --pids-limit 256 \
  --tmpfs /tmp:rw,exec,nosuid,nodev,size=2g,mode=1777 \
  -e HOME=/tmp -e GOPATH=/tmp/go -e GOMODCACHE=/tmp/go/pkg/mod -e GOCACHE=/tmp/gocache \
  -v "$PWD:/work" -w /work golang:1.26.11-bookworm \
  sh -c 'go build ./... && go vet ./... && go test ./...'
```

Mount `/usr/share/fonts` read-only kalau test render butuh font sistem.

## 4. Model yang tidak boleh dilanggar

- **Koordinat adalah sel, bukan pixel.** API publik memakai (row, col) 0-based.
  Pixel adalah turunan metrik font, jadi tidak stabil. Jangan bocorkan
  koordinat pixel ke API.
- **Renderer digambar di CPU.** Bottleneck ada di encode PNG, bukan raster.
  Jangan tambahkan jalur GPU tanpa pengukuran yang menunjukkan peningkatan
  kecepatan.
- **Font dibaca dari host.** Tidak ada font yang di-embed di repo. Deteksi
  otomatis mencari nama umum, lalu memindai direktori font sistem.
- **Mouse hanya ke program yang minta.** Tracker mouse membaca mode dari
  output program. Kalau mode tidak aktif, klik mengembalikan error, bukan
  diam-diam tidak dikirim.

## 5. Sebelum commit

1. `go build ./... && go vet ./... && go test ./...` hijau.
2. `git status` — hanya file yang relevan yang berubah.
3. `git diff --cached` — cek tidak ada `.env`, token, atau credential.
4. Pesan commit: Conventional Commits, bahasa Inggris, body menjelaskan kenapa.

Format:

```
feat(cli): add snapshot subcommand

<type>: feat, fix, docs, test, refactor, perf, build, ci, chore
<scope>: komponen yang berubah
```

## 6. Sebelum release

- Versi binary adalah tag git, bukan angka yang ditulis terpisah.
- README dan SKILL.md harus cocok dengan perilaku binary yang ada.
- Plugin marketplace butuh `.claude-plugin/marketplace.json` supaya bisa
  dipasang lewat `claude plugin marketplace add`.
