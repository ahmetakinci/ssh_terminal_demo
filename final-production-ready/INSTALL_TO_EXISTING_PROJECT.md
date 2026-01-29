# 🎯 Mevcut Projenize Kurulum (awesomeProject)

## 📦 İndirdiğiniz Dosyalar

1. `ssh-terminal-backend.tar.gz` - Backend dosyaları
2. `ssh-terminal-frontend.tar.gz` - Frontend dosyaları

## 🚀 Kurulum Adımları

### Seçenek A: Yeni Klasör Oluşturun (Önerilen)

```bash
# Ana dizinde yeni proje klasörü oluştur
cd ~/Desktop  # veya istediğiniz bir yer
mkdir ssh-terminal-app
cd ssh-terminal-app

# Backend'i çıkar
tar -xzf ~/Downloads/ssh-terminal-backend.tar.gz
cd backend
make init
make run
```

### Seçenek B: Mevcut awesomeProject'i Kullanın

```bash
cd ~/path/to/awesomeProject

# Mevcut dosyaları yedekleyin (ihtiyaten)
mkdir -p ../backup
cp -r . ../backup/awesomeProject-backup

# Backend dosyalarını çıkarın
tar -xzf ~/Downloads/ssh-terminal-backend.tar.gz

# Backend klasörüne gidin
cd backend

# Kurulum
make init

# Çalıştır
make run
```

## 📝 Manuel Kurulum (tar.gz olmadan)

Eğer dosyaları manuel olarak kopyalamak isterseniz:

### 1. Backend Yapısı Oluşturun

```bash
cd ~/path/to/awesomeProject

# Klasör yapısını oluştur
mkdir -p cmd/server
mkdir -p config
mkdir -p database
mkdir -p handlers
mkdir -p middleware
mkdir -p models
mkdir -p routes
mkdir -p services
mkdir -p utils
```

### 2. Dosyaları Kopyalayın

Claude'un outputs klasöründen indirdiğiniz dosyaları ilgili klasörlere kopyalayın:

- `cmd/server/main.go`
- `config/config.go`
- `database/database.go`
- `handlers/health.go`
- `middleware/cors.go`
- `middleware/logging.go`
- `models/user.go`
- `models/ssh_connection.go`
- `routes/routes.go`
- `utils/response.go`
- `utils/validation.go`
- `go.mod`
- `Makefile`
- `.env`
- `.env.example`
- `.gitignore`

### 3. Go Module'ü Düzenleyin

`go.mod` dosyasını açın ve module adını projenizle eşleştirin:

```go
module awesomeProject

go 1.21

require (
    github.com/gorilla/mux v1.8.1
    github.com/gorilla/websocket v1.5.1
    github.com/golang-jwt/jwt/v5 v5.2.0
    github.com/mattn/go-sqlite3 v1.14.19
    golang.org/x/crypto v0.18.0
    github.com/joho/godotenv v1.5.1
    github.com/rs/cors v1.10.1
    golang.org/x/oauth2 v0.16.0
    google.golang.org/api v0.158.0
)
```

### 4. Dependencies'i İndirin

```bash
cd ~/path/to/awesomeProject

# Eski go.sum'ı sil
rm go.sum

# Yeni dependencies'i indir
go mod download
go mod tidy
```

### 5. .env Dosyasını Oluşturun

`.env` dosyası oluşturun:

```env
# Server Configuration
PORT=8080
ENVIRONMENT=development

# Database
DB_PATH=./data/ssh_terminal.db

# JWT Configuration
JWT_SECRET=my-super-secret-jwt-key-please-change-in-production-12345
JWT_EXPIRATION=24h
REFRESH_TOKEN_EXPIRATION=168h

# Google OAuth
GOOGLE_CLIENT_ID=
GOOGLE_CLIENT_SECRET=
GOOGLE_REDIRECT_URL=http://localhost:8080/api/auth/google/callback

# Frontend URL (for CORS)
FRONTEND_URL=http://localhost:3000

# Encryption Key (32 bytes for AES-256)
ENCRYPTION_KEY=12345678901234567890123456789012
```

### 6. Çalıştırın

```bash
# Makefile ile
make init
make run

# veya direkt
go run cmd/server/main.go
```

## ✅ Test Edin

Başka bir terminal:
```bash
curl http://localhost:8080/api/health
```

Beklenen çıktı:
```json
{
  "success": true,
  "message": "API is running",
  "data": {
    "status": "healthy",
    "version": "1.0.0"
  }
}
```

## 🐛 Sorun Çıkarsa

### Hata: "No rule to make target init"

**Neden:** Makefile bulunamıyor veya yanlış klasördesiniz.

**Çözüm:**
```bash
# Doğru klasörde olduğunuzdan emin olun
pwd  # Çıktı: .../awesomeProject veya .../ssh-terminal-app

# Makefile var mı kontrol edin
ls -la Makefile

# Yoksa manuel çalıştırın
go mod download
go mod tidy
go run cmd/server/main.go
```

### Hata: "stat cmd/server/main.go: no such file or directory"

**Neden:** Dosya yapısı yanlış veya dosyalar eksik.

**Çözüm:**
```bash
# Mevcut dosya yapısını kontrol edin
ls -la cmd/server/

# main.go var mı?
cat cmd/server/main.go

# Yoksa, tar.gz'yi tekrar çıkarın
tar -xzf ~/Downloads/ssh-terminal-backend.tar.gz
```

## 📂 Olması Gereken Yapı

```
awesomeProject/  (veya ssh-terminal-app/)
├── cmd/
│   └── server/
│       └── main.go
├── config/
│   └── config.go
├── database/
│   └── database.go
├── handlers/
│   └── health.go
├── middleware/
│   ├── cors.go
│   └── logging.go
├── models/
│   ├── user.go
│   └── ssh_connection.go
├── routes/
│   └── routes.go
├── utils/
│   ├── response.go
│   └── validation.go
├── .env
├── .env.example
├── .gitignore
├── go.mod
├── Makefile
└── README.md
```

## 💡 Pratik İpucu

En kolayı:

1. Yeni bir terminal penceresi açın
2. Yeni bir klasör oluşturun: `mkdir ~/ssh-terminal-app`
3. Oraya tar.gz dosyalarını çıkarın
4. `make init` ve `make run` yapın

Bu şekilde mevcut `awesomeProject`'iniz de bozulmamış olur!

## 🚀 Hızlı Başlangıç (Kısa Yol)

```bash
# 1. Yeni klasör oluştur
mkdir ~/ssh-terminal-app
cd ~/ssh-terminal-app

# 2. Backend'i çıkar
tar -xzf ~/Downloads/ssh-terminal-backend.tar.gz

# 3. Kurulum ve çalıştır
cd backend
make init
make run
```

Hepsi bu kadar! ✨
