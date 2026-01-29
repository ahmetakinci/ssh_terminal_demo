# 🔧 Sorun Giderme Kılavuzu

Bu dokümanda karşılaşabileceğiniz yaygın sorunlar ve çözümleri bulabilirsiniz.

## Backend Sorunları

### ❌ Sorun: "missing go.sum entry for module"

**Hata Mesajı:**
```
missing go.sum entry for module providing package github.com/joho/godotenv
```

**Neden Oluşur:**
- go.sum dosyası mevcut değil
- Bağımlılıklar doğru indirilmemiş
- Module cache bozulmuş olabilir

**Çözüm 1 - Önerilen:**
```bash
cd backend
make init
```

**Çözüm 2 - Manuel:**
```bash
cd backend
rm go.sum  # Varsa eski dosyayı sil
go mod download
go mod tidy
```

**Çözüm 3 - Tam Temizlik:**
```bash
cd backend
rm go.sum
go clean -modcache  # Module cache'i temizle
go mod download
go mod tidy
```

---

### ❌ Sorun: ".env file not found" veya Config Load Hatası

**Hata Mesajı:**
```
Warning: .env file not found, using environment variables
```

**Çözüm:**
```bash
cd backend
cp .env.example .env
```

.env dosyasını düzenleyin:
```env
PORT=8080
JWT_SECRET=güçlü-bir-secret-key-buraya
ENCRYPTION_KEY=tam-32-karakter-uzunlugunda-key
```

---

### ❌ Sorun: "bind: address already in use"

**Hata Mesajı:**
```
listen tcp :8080: bind: address already in use
```

**Neden Oluşur:**
Port zaten kullanımda.

**Çözüm 1 - Port'u Değiştir:**
`.env` dosyasında:
```env
PORT=8081  # veya başka bir port
```

**Çözüm 2 - Mevcut Process'i Durdur:**
```bash
# macOS/Linux
lsof -ti:8080 | xargs kill -9

# Windows
netstat -ano | findstr :8080
taskkill /PID <PID_NUMBER> /F
```

---

### ❌ Sorun: Database Hatası

**Hata Mesajı:**
```
Failed to initialize database: unable to open database file
```

**Çözüm:**
```bash
cd backend
mkdir -p data  # data klasörünü oluştur
chmod 755 data # Yazma izni ver
```

Eğer database bozulmuşsa:
```bash
rm -rf data/
make run  # Otomatik yeniden oluşacak
```

---

### ❌ Sorun: Import Path Hatası

**Hata Mesajı:**
```
package awesomeProject/config is not in GOROOT
```

**Çözüm:**
Tüm import path'lerin `awesomeProject/...` formatında olduğundan emin olun.

go.mod dosyası:
```go
module awesomeProject
```

Import örneği:
```go
import (
    "awesomeProject/config"
    "awesomeProject/database"
)
```

---

## Frontend Sorunları

### ❌ Sorun: "Cannot find module" Hatası

**Hata Mesajı:**
```
Error: Cannot find module 'react'
```

**Çözüm:**
```bash
cd frontend
rm -rf node_modules package-lock.json
npm install
```

---

### ❌ Sorun: CORS Hatası

**Hata Mesajı (Browser Console):**
```
Access to XMLHttpRequest at 'http://localhost:8080/api/health' from origin 
'http://localhost:3000' has been blocked by CORS policy
```

**Çözüm 1 - Backend .env Kontrol:**
```env
FRONTEND_URL=http://localhost:3000
```

**Çözüm 2 - Port Kontrolü:**
Frontend'in çalıştığı portu kontrol edin:
```bash
# Frontend terminalde
npm run dev
# Hangi portta çalıştığını not alın (genelde 3000)
```

Backend `.env` dosyasını güncelleyin:
```env
FRONTEND_URL=http://localhost:FRONTEND_PORT
```

---

### ❌ Sorun: "Port 3000 is already in use"

**Çözüm 1 - Port Değiştir:**
`vite.config.js`:
```javascript
export default defineConfig({
  plugins: [react()],
  server: {
    port: 3001,  // Farklı bir port
    // ...
  }
})
```

**Çözüm 2 - Process'i Durdur:**
```bash
# macOS/Linux
lsof -ti:3000 | xargs kill -9

# Windows
netstat -ano | findstr :3000
taskkill /PID <PID_NUMBER> /F
```

---

### ❌ Sorun: Tailwind CSS Çalışmıyor

**Belirtiler:**
- Stil uygulanmıyor
- Sayfalar düz HTML görünümünde

**Çözüm:**
```bash
cd frontend

# 1. Dependencies'i kontrol et
npm install -D tailwindcss postcss autoprefixer

# 2. Config dosyalarını kontrol et
cat tailwind.config.js
cat postcss.config.js

# 3. index.css'de @tailwind direktifleri var mı?
cat src/index.css

# 4. Dev server'ı yeniden başlat
npm run dev
```

---

### ❌ Sorun: API Çağrıları 404 Veriyor

**Hata (Browser Console):**
```
GET http://localhost:3000/api/health 404 (Not Found)
```

**Neden:**
Proxy ayarı çalışmıyor veya backend çalışmıyor.

**Çözüm:**

1. **Backend çalışıyor mu kontrol et:**
```bash
curl http://localhost:8080/api/health
```

2. **Vite proxy ayarlarını kontrol et:**
`vite.config.js`:
```javascript
server: {
  port: 3000,
  proxy: {
    '/api': {
      target: 'http://localhost:8080',
      changeOrigin: true,
    }
  }
}
```

3. **Frontend .env kontrol:**
```env
VITE_API_URL=http://localhost:8080/api
```

---

## Genel Sorunlar

### ❌ Sorun: "Module version conflict"

**Çözüm:**
```bash
# Backend
cd backend
go clean -modcache
rm go.sum
go mod tidy

# Frontend
cd frontend
rm -rf node_modules package-lock.json
npm install
```

---

### ❌ Sorun: Git Clone Sonrası İlk Çalıştırma

**Adım Adım:**

1. **Backend:**
```bash
cd backend
make init
make run
```

2. **Frontend (başka terminal):**
```bash
cd frontend
npm install
npm run dev
```

3. **Test:**
```bash
# Terminal 3
curl http://localhost:8080/api/health

# Browser
http://localhost:3000
```

---

## Platform Spesifik Sorunlar

### macOS

#### Go Binary Çalışmıyor
```bash
# Apple Silicon (M1/M2/M3)
go env -w GOARCH=arm64

# Intel
go env -w GOARCH=amd64
```

### Windows

#### PowerShell'de Make Komutu Yok
**Çözüm 1 - Chocolatey ile Make Kur:**
```powershell
choco install make
```

**Çözüm 2 - Komutları Manuel Çalıştır:**
```powershell
cd backend
go mod download
go mod tidy
go run cmd/server/main.go
```

#### Path Separator Sorunları
Windows'ta `\` yerine `/` kullanın:
```go
dbPath := "./data/ssh_terminal.db"  // ✅ Doğru
dbPath := ".\\data\\ssh_terminal.db"  // ❌ Yanlış
```

### Linux

#### Permission Denied
```bash
chmod +x backend/install-deps.sh
chmod 755 backend/data
```

---

## Hata Ayıklama İpuçları

### Backend Debug

**Verbose Logging:**
```bash
cd backend
LOG_LEVEL=debug go run cmd/server/main.go
```

**Database İçeriğini Görüntüleme:**
```bash
sqlite3 backend/data/ssh_terminal.db
.tables
SELECT * FROM users;
.quit
```

### Frontend Debug

**Browser DevTools:**
1. F12 veya Cmd+Option+I
2. Console tab - JavaScript hataları
3. Network tab - API çağrıları
4. Application tab - LocalStorage

**React DevTools:**
```bash
# Browser extension kur:
# Chrome: React Developer Tools
# Firefox: React Developer Tools
```

---

## Hala Çözülmedi mi?

1. **Logları Kontrol Et:**
   - Backend: Terminal output
   - Frontend: Browser console (F12)

2. **Versiyonları Kontrol Et:**
```bash
# Go version
go version  # En az 1.21

# Node version
node --version  # En az 18.x

# npm version
npm --version  # En az 9.x
```

3. **GitHub Issues:**
   - Benzer bir sorun var mı kontrol et
   - Yeni issue aç (hata mesajı + environment bilgisi)

4. **Temiz Başlangıç:**
```bash
# Backend
cd backend
make clean
rm -rf data/
make init

# Frontend
cd frontend
rm -rf node_modules .vite dist
npm install
```

---

## Faydalı Komutlar

```bash
# Backend
make help          # Tüm komutları göster
make clean         # Temizle
go mod graph       # Bağımlılık grafiği

# Frontend  
npm run dev        # Development
npm run build      # Production build
npm run preview    # Build'i preview et

# System
lsof -i :8080      # Port kullanımı (macOS/Linux)
netstat -an | grep 8080  # Port kullanımı (Linux)
```
