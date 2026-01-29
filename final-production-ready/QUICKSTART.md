# 🚀 Hızlı Başlangıç Kılavuzu

## ⚡ Backend Kurulumu (Go)

### 1. Backend Klasörüne Git
```bash
cd backend
```

### 2. Projeyi Initialize Et
```bash
make init
```

Bu komut:
- ✅ `.env` dosyasını oluşturur (.env.example'dan kopyalar)
- ✅ Go bağımlılıklarını indirir
- ✅ go.sum dosyasını oluşturur
- ✅ Proje yapısını düzenler

### 3. .env Dosyasını Kontrol Et
```bash
cat .env
```

Önemli ayarlar:
- `PORT=8080` - Backend port numarası
- `JWT_SECRET` - Production'da mutlaka değiştirin!
- `ENCRYPTION_KEY` - 32 karakter olmalı
- `FRONTEND_URL=http://localhost:3000` - CORS için

### 4. Uygulamayı Çalıştır
```bash
make run
```

Veya direkt olarak:
```bash
go run cmd/server/main.go
```

### 5. Test Et
Başka bir terminalde:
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

## ⚡ Frontend Kurulumu (React)

### 1. Frontend Klasörüne Git
```bash
cd frontend
```

### 2. Node Modules'leri Yükle
```bash
npm install
```

### 3. .env Dosyasını Oluştur
```bash
cp .env.example .env
```

### 4. Development Server'ı Başlat
```bash
npm run dev
```

Frontend şu adreste çalışacak: **http://localhost:3000**

### 5. Tarayıcıda Aç
```
http://localhost:3000
```

## 🎯 Başarılı Kurulum Kontrolü

### Backend Çalışıyor mu?
```bash
curl http://localhost:8080/api/health
```

### Frontend Çalışıyor mu?
Tarayıcıda: `http://localhost:3000`

## 🐛 Sorun Giderme

### 1. "missing go.sum entry" Hatası
**Çözüm:**
```bash
cd backend
rm go.sum  # Varsa sil
go mod download
go mod tidy
```

### 2. ".env file not found" Hatası
**Çözüm:**
```bash
cd backend
cp .env.example .env
```

### 3. "port already in use" Hatası
**Backend için (.env'de):**
```
PORT=8081  # Farklı bir port kullan
```

**Frontend için (vite.config.js'de):**
```javascript
server: {
  port: 3001  // Farklı bir port
}
```

### 4. CORS Hatası
**Çözüm:**
Backend `.env` dosyasında FRONTEND_URL'i kontrol et:
```
FRONTEND_URL=http://localhost:3000
```

### 5. Database Hatası
**Çözüm:**
```bash
cd backend
rm -rf data/  # Database'i temizle
make run      # Yeniden başlat (otomatik oluşacak)
```

## 📝 Faydalı Komutlar

### Backend
```bash
# Yardım
make help

# İlk kurulum
make init

# Çalıştır
make run

# Build
make build

# Temizle
make clean

# Test (gelecekte eklenecek)
make test
```

### Frontend
```bash
# Development
npm run dev

# Production build
npm run build

# Preview production build
npm run preview
```

## 🔧 Environment Variables

### Backend (.env)
```env
PORT=8080                          # Server port
ENVIRONMENT=development            # development/production
DB_PATH=./data/ssh_terminal.db    # SQLite database path
JWT_SECRET=your-secret-key         # JWT encryption key
FRONTEND_URL=http://localhost:3000 # Frontend URL for CORS
```

### Frontend (.env)
```env
VITE_API_URL=http://localhost:8080/api  # Backend API URL
```

## ✅ İlk Çalıştırma Checklist

- [ ] Backend klasöründe `make init` çalıştırdım
- [ ] Backend `.env` dosyasını kontrol ettim
- [ ] Backend `make run` ile başlattım
- [ ] Health check endpoint'ini test ettim (`curl http://localhost:8080/api/health`)
- [ ] Frontend klasöründe `npm install` çalıştırdım
- [ ] Frontend `.env` dosyasını oluşturdum
- [ ] Frontend `npm run dev` ile başlattım
- [ ] Tarayıcıda `http://localhost:3000` açtım

## 🎉 Başarılı!

Her şey çalışıyorsa, artık **Faz 2: Kimlik Doğrulama**'ya geçebilirsiniz!

## 📚 Daha Fazla Bilgi

- [README.md](README.md) - Proje genel bilgileri
- [PROJECT_STRUCTURE.md](PROJECT_STRUCTURE.md) - Detaylı klasör yapısı
- Backend API: http://localhost:8080/api
- Frontend: http://localhost:3000
