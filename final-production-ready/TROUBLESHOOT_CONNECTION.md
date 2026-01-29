# 🔧 Bağlantı Sorunlarını Çözme

## ❌ Sorunlar

1. `POST http://localhost:8080/api/auth/register net::ERR_CONNECTION_REFUSED`
2. Google OAuth yönlendirmesi çalışmıyor

## 🔍 Adım Adım Kontrol

### 1. Backend Gerçekten Çalışıyor mu?

Terminal'de backend log'larını kontrol edin:

```
Starting SSH Terminal Application...
Environment: development
Database connected successfully
Database tables created/verified successfully
Warning: Google OAuth not configured
Server starting on port 8080
Frontend URL: http://localhost:3000
Server is ready to handle requests  ✅
Press Ctrl+C to shutdown
```

**Eğer görmüyorsanız:** Backend çalışmıyor demektir.

### 2. Backend Health Check

Yeni bir terminal açın ve test edin:

```bash
curl http://localhost:8080/api/health
```

**Beklenen çıktı:**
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

**Eğer çalışmıyorsa:**
```
curl: (7) Failed to connect to localhost port 8080: Connection refused
```

Bu durumda backend çalışmıyor!

### 3. Port Kontrolü

Backend'in hangi port'ta çalıştığını kontrol edin:

```bash
# macOS/Linux
lsof -i :8080

# Beklenen çıktı:
COMMAND   PID  USER   FD   TYPE DEVICE SIZE/OFF NODE NAME
go      12345  user    3u  IPv6  ...      0t0  TCP *:8080 (LISTEN)
```

**Hiçbir şey görmüyorsanız:** Backend çalışmıyor!

## ✅ Çözümler

### Çözüm 1: Backend'i Doğru Başlatın

```bash
cd backend

# Eğer çalışıyorsa önce durdurun (Ctrl+C)

# Yeniden başlatın
make run

# Veya direkt:
go run cmd/server/main.go
```

### Çözüm 2: Port Çakışması Varsa

Başka bir uygulama 8080 kullanıyor olabilir:

```bash
# Port'u kullanan process'i bulun
lsof -i :8080

# Kill edin
kill -9 <PID>

# Veya .env'de farklı port kullanın
PORT=8081
```

### Çözüm 3: Frontend Proxy Ayarları

Frontend'in backend'e nasıl bağlandığını kontrol edin:

**frontend/vite.config.js:**
```javascript
export default defineConfig({
  plugins: [react()],
  server: {
    port: 3000,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',  // Backend port'u
        changeOrigin: true,
      }
    }
  }
})
```

**frontend/.env:**
```env
VITE_API_URL=http://localhost:8080/api
```

Frontend'i yeniden başlatın:
```bash
cd frontend
npm run dev
```

## 🔧 Google OAuth Sorunları

### Google OAuth Neden Çalışmıyor?

#### 1. Backend .env Kontrolü

```bash
cd backend
cat .env
```

Görmelisiniz:
```env
GOOGLE_CLIENT_ID=
GOOGLE_CLIENT_SECRET=
```

**Boş ise:** Google OAuth çalışmaz (bu normal, şimdilik email/password kullanın)

#### 2. Google OAuth Gerekli mi?

**HAYIR!** Email/password ile kayıt yapabilirsiniz. Google OAuth opsiyoneldir.

Şimdilik atlayın, sadece email/password test edin.

## 🎯 Test Senaryosu

### 1. Backend Test

```bash
# Terminal 1 - Backend
cd backend
make run

# Çıktıda görmeli:
# Server is ready to handle requests
```

### 2. Health Check Test

```bash
# Terminal 2
curl http://localhost:8080/api/health

# Çıktı:
# {"success":true,"message":"API is running",...}
```

### 3. Register API Test

```bash
# Terminal 2
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test User",
    "email": "test@example.com",
    "password": "test123"
  }'

# Beklenen çıktı:
# {"success":true,"message":"User registered successfully",...}
```

**Eğer bu çalışıyorsa:** Backend tamam, frontend sorunu var.

### 4. Frontend Test

```bash
# Terminal 3
cd frontend
npm run dev

# Browser'da aç:
# http://localhost:3000/register
```

Form doldurun ve Submit edin.

**Browser Console'da (F12):**
```
Network Tab → register request → Response
```

## 🐛 Yaygın Hatalar ve Çözümleri

### Hata 1: "Failed to fetch"
**Neden:** Backend çalışmıyor
**Çözüm:** `make run` ile backend'i başlatın

### Hata 2: "CORS error"
**Neden:** Frontend URL backend .env'de yanlış
**Çözüm:** Backend .env'de:
```env
FRONTEND_URL=http://localhost:3000
```

### Hata 3: "405 Method Not Allowed"
**Neden:** Route tanımlı değil
**Çözüm:** routes.go'yu kontrol edin

### Hata 4: "email already registered"
**Neden:** Aynı email ile zaten kayıt olunmuş
**Çözüm:** Farklı email kullanın veya database'i temizleyin:
```bash
cd backend
rm -rf data/
make run  # Yeniden oluşacak
```

## 📊 Şu Anki Durum

```
✅ Faz 1: Temel Altyapı - TAMAMLANDI
✅ Faz 2: Kimlik Doğrulama - KOD TAMAMLANDI, TEST EDİLİYOR
   ✅ Backend endpoints hazır
   ✅ Frontend sayfalar hazır
   ⏳ Bağlantı sorunları çözülüyor
⏳ Faz 3: SSH Yönetimi - BEKLİYOR
⏳ Faz 4: Terminal - BEKLİYOR
```

## 🚀 Hızlı Başlatma (İki Terminal)

### Terminal 1 - Backend
```bash
cd backend
make run
# Bekleyin: "Server is ready to handle requests"
```

### Terminal 2 - Test
```bash
# Health check
curl http://localhost:8080/api/health

# Başarılı ise frontend başlat
cd frontend
npm run dev
```

### Browser
```
http://localhost:3000/register
```

## 📝 Checklist

- [ ] Backend çalışıyor (`make run`)
- [ ] Health check çalışıyor (`curl http://localhost:8080/api/health`)
- [ ] Frontend çalışıyor (`npm run dev`)
- [ ] Register sayfası açılıyor (`http://localhost:3000/register`)
- [ ] Network tab'de request gidiyor
- [ ] Backend log'da request görünüyor
- [ ] Response dönüyor

Hangi adımda takıldınız?
