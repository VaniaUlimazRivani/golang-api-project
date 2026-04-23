# 🚀 Panduan Push Project ke GitHub

## Langkah 1: Buat Repository di GitHub

1. Buka [GitHub](https://github.com) dan login
2. Klik **"+"** di kanan atas → **"New repository"**
3. Isi detail:
   - **Repository name**: `golang-api-project`
   - **Description**: `Golang REST API - User Management System`
   - **Public/Private**: Pilih sesuai kebutuhan
4. **Jangan** initialize dengan README (karena sudah ada)
5. Klik **"Create repository"**

---

## Langkah 2: Setup Git di Local

Buka terminal di folder project:

```bash
cd d:\SEMESTER_6\TOPIK KHUSUS_P\PRAKTEK\program_bahasa_golang\golang-api-project
```

---

## Langkah 3: Inisialisasi Repository

```bash
# Initialize git repository
git init

# Add all files
git add .

# Commit initial files
git commit -m "Initial commit: Golang REST API project setup"

# Rename branch to main (if needed)
git branch -M main
```

---

## Langkah 4: Hubungkan dengan GitHub Remote

Ganti `YOUR_USERNAME` dengan username GitHub Anda:

```bash
git remote add origin https://github.com/YOUR_USERNAME/golang-api-project.git

# Verify remote
git remote -v
```

---

## Langkah 5: Push ke GitHub

```bash
# Push to GitHub
git push -u origin main
```

**Masukkan Personal Access Token jika diminta:**
1. Buka GitHub → Settings → Developer settings → Personal access tokens
2. Klik "Generate new token"
3. Pilih scopes: `repo`, `workflow`
4. Copy token dan paste ke terminal

---

## Langkah 6: Verifikasi

Kunjungi: `https://github.com/YOUR_USERNAME/golang-api-project`

Anda seharusnya melihat semua file project Anda!

---

## Workflow Git Selanjutnya

### Setelah membuat perubahan:

```bash
# Check status
git status

# Add changes
git add .

# Commit
git commit -m "Description of your changes"

# Push
git push origin main
```

### Membuat Branch untuk fitur baru:

```bash
# Create and switch to new branch
git checkout -b feature/new-feature

# Make changes...

# Push branch to GitHub
git push -u origin feature/new-feature

# Create Pull Request di GitHub UI
```

---

## Helpful Git Commands

```bash
# Check git log
git log --oneline

# See differences
git diff

# Undo last commit (uncommitted changes)
git reset --hard HEAD

# View branch list
git branch -a

# Switch branch
git checkout branch-name

# Delete branch
git branch -d branch-name

# Clone project di komputer lain
git clone https://github.com/YOUR_USERNAME/golang-api-project.git
```

---

## Tips Penting

✅ **Commit messages yang bagus:**
- Gunakan present tense: "Add feature" bukan "Added feature"
- Jelas dan deskriptif
- Contoh: `"Add JWT authentication"`, `"Fix user login bug"`

✅ **Jangan commit:**
- `.env` dengan secrets (sudah di .gitignore)
- Binary files yang besar
- Dependencies (gunakan `go mod`)

✅ **README.md penting:**
- Jangan lupa update README dengan informasi project Anda
- Ini akan tampil di halaman GitHub repo

---

## Menambahkan Badges (Opsional)

Tambahkan di README.md untuk membuat project lebih menarik:

```markdown
# Golang API Project

[![Go Tests](https://github.com/YOUR_USERNAME/golang-api-project/workflows/Go%20Tests/badge.svg)](https://github.com/YOUR_USERNAME/golang-api-project/actions)
[![Go Report Card](https://goreportcard.com/badge/github.com/YOUR_USERNAME/golang-api-project)](https://goreportcard.com/report/github.com/YOUR_USERNAME/golang-api-project)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

...rest of README
```

---

## Troubleshooting

### Masalah: "fatal: not a git repository"
```bash
git init
```

### Masalah: "Permission denied (publickey)"
- Generate SSH key atau gunakan HTTPS dengan Personal Access Token

### Masalah: "Updates were rejected"
```bash
git pull origin main
git push origin main
```

### Masalah: "fatal: 'origin' does not appear to be a 'git' repository"
```bash
git remote add origin https://github.com/YOUR_USERNAME/golang-api-project.git
```

---

## Setelah Submission

1. Ambil link repository: `https://github.com/YOUR_USERNAME/golang-api-project`
2. Submit ke dosen/platform pembelajaran Anda
3. Pastikan repo bersifat **Public** agar bisa dilihat

---

## Contoh Commit History yang Bagus

```
2024-01-15 Initial commit: Golang REST API project setup
2024-01-15 Add user authentication with JWT
2024-01-15 Add database configuration and models
2024-01-15 Add API documentation
2024-01-15 Add Docker support
```

---

**Selamat! Project Anda sudah online di GitHub! 🎉**

Jika ada pertanyaan, lihat [dokumentasi Git resmi](https://git-scm.com/doc)
