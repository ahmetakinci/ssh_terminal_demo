# 🎯 Sizin İçin Özel Kurulum Talimatları

## ✅ Sorunlarınız Çözüldü!

### 1. ❌ "missing go.sum entry" → ✅ Çözüldü
- go.mod dosyası düzeltildi
- Import path'ler `awesomeProject` olarak güncellendi
- `make init` komutu eklendi

### 2. ❌ ".env file not found" → ✅ Çözüldü
- `.env` dosyası oluşturuldu
- Tüm gerekli değişkenler dolduruldu
- Config loading test edildi

## 🚀 Şimdi Ne Yapmalısınız?

### Adım 1: Projeyi IDE'nizde Açın
GoLand'de `ssh-terminal-app/backend` klasörünü açın.

### Adım 2: Terminal'de Backend Klasörüne Gidin
```bash
cd /path/to/ssh-terminal-app/backend
```

### Adım 3: İlk Kurulumu Yapın
```bash
make init
```

Bu komut:
- ✅ `.env` dosyasını kontrol eder (zaten var)
- ✅ `go mod download` çalıştırır
- ✅ `go mod tidy` ile go.sum oluşturur
- ✅ Tüm bağımlılıkları indirir

### Adım 4: Çalıştırın
```bash
make run
```

Ya da direkt:
```bash
go run cmd/server/main.go
```

### Adım 5: Test Edin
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

## 📝 .env Dosyası İçeriği

Backend `.env` dosyası şu değerlerle oluşturuldu:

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

# Google OAuth (Faz 2'de dolduracaksınız)
GOOGLE_CLIENT_ID=
GOOGLE_CLIENT_SECRET=
GOOGLE_REDIRECT_URL=http://localhost:8080/api/auth/google/callback

# Frontend URL (for CORS)
FRONTEND_URL=http://localhost:3000

# Encryption Key (32 bytes for AES-256)
ENCRYPTION_KEY=12345678901234567890123456789012
```

**⚠️ ÖNEMLİ:** Production'a çıkarken mutlaka `JWT_SECRET` ve `ENCRYPTION_KEY` değerlerini değiştirin!

## 🎨 Frontend Kurulumu

### Adım 1: Frontend Klasörüne Gidin
```bash
cd /path/to/ssh-terminal-app/frontend
```

### Adım 2: Dependencies Yükleyin
```bash
npm install
```

### Adım 3: .env Kontrol (Zaten Oluşturuldu)
```bash
cat .env
```

Görmelisiniz:
```env
VITE_API_URL=http://localhost:8080/api
```

### Adım 4: Çalıştırın
```bash
npm run dev
```

### Adım 5: Tarayıcıda Açın
```
http://localhost:3000
```

## ✅ Başarı Kontrolü

Her şey çalışıyorsa görmelisiniz:

### Backend (Terminal)
```
Starting SSH Terminal Application...
Environment: development
Database connected successfully
Database tables created/verified successfully
Server starting on port 8080
Frontend URL: http://localhost:3000
Server is ready to handle requests
Press Ctrl+C to shutdown
```

### Frontend (Tarayıcı)
- Ana sayfa görünmeli
- "Web-Based SSH Terminal" başlığı
- Login ve Sign Up butonları

## 🐛 Hala Sorun Çıkarsa

### 1. Go Module Cache Temizle
```bash
cd backend
go clean -modcache
rm go.sum
make init
```

### 2. GoLand Sync
GoLand'de:
- File → Invalidate Caches / Restart
- Settings → Go → Go Modules → Enable Go modules integration (✓)

### 3. GOPATH ve GOROOT Kontrol
Terminal'de:
```bash
go env GOPATH
go env GOROOT
```

GoLand'de aynı değerleri kullandığınızdan emin olun.

### 4. Detaylı Hata Mesajı İçin
```bash
cd backend
go run -v cmd/server/main.go
```

## 📚 Hazır Dökümanlar

1. **QUICKSTART.md** - Hızlı başlangıç kılavuzu
2. **TROUBLESHOOTING.md** - Tüm sorunlar ve çözümleri
3. **PROJECT_STRUCTURE.md** - Detaylı proje yapısı
4. **README.md** - Genel bilgiler

## 🎉 Sonraki Adım

Her şey çalışıyorsa **Faz 2: Kimlik Doğrulama**'ya geçebiliriz!

Faz 2'de:
- ✅ Kullanıcı kayıt/giriş sistemi
- ✅ JWT authentication
- ✅ Google OAuth
- ✅ Protected routes

Hazır mısınız? 🚀
