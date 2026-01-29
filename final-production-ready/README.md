# SSH Terminal - Web-Based SSH Client

Tarayıcı üzerinden SSH bağlantılarınızı yönetebileceğiniz, güvenli ve kullanımı kolay bir web uygulaması.

## 🏗️ Mimari

### Backend (Go)
- **Framework**: Gorilla Mux (HTTP Router)
- **Veritabanı**: SQLite
- **WebSocket**: Gorilla WebSocket
- **SSH**: golang.org/x/crypto/ssh
- **Auth**: JWT + Google OAuth 2.0

### Frontend (React)
- **Framework**: React 18 + Vite
- **Routing**: React Router v6
- **Styling**: Tailwind CSS
- **Terminal**: xterm.js
- **HTTP Client**: Axios

### Veri Akışı
```
[Browser] ←→ [React App] ←→ [REST API] ←→ [Go Backend] ←→ [SQLite]
                  ↓                           ↓
            [WebSocket] ←→ [WebSocket Server] ←→ [SSH Client] ←→ [Remote Server]
```

## 📋 Özellikler

### ✅ Faz 1: Temel Altyapı (Tamamlandı)
- [x] Backend proje yapısı
- [x] Frontend proje yapısı
- [x] Veritabanı şeması
- [x] Temel routing
- [x] CORS ve middleware'ler

### 🔄 Faz 2: Kimlik Doğrulama (Geliştirilecek)
- [ ] Kullanıcı kayıt
- [ ] Kullanıcı giriş
- [ ] JWT token yönetimi
- [ ] Google OAuth entegrasyonu
- [ ] Auth middleware

### 🔄 Faz 3: SSH Bağlantı Yönetimi (Geliştirilecek)
- [ ] SSH bağlantısı ekleme
- [ ] Bağlantıları listeleme
- [ ] Bağlantı düzenleme/silme
- [ ] Şifre/key encryption

### 🔄 Faz 4: SSH Terminal (Geliştirilecek)
- [ ] WebSocket sunucusu
- [ ] Gerçek SSH bağlantı motoru
- [ ] Terminal UI (xterm.js)
- [ ] Terminal I/O bridge

## 🚀 Kurulum ve Çalıştırma

> **⚡ Hızlı Başlangıç:** Detaylı kurulum için [QUICKSTART.md](QUICKSTART.md) dosyasına bakın!

### Backend

```bash
cd backend

# 1. İlk kurulum (tek seferlik)
make init
# Bu komut şunları yapar:
# - .env dosyasını .env.example'dan kopyalar
# - Go bağımlılıklarını indirir
# - go.sum dosyasını oluşturur

# 2. Uygulamayı çalıştır
make run

# Alternatif olarak:
go run cmd/server/main.go
```

Backend varsayılan olarak `http://localhost:8080` adresinde çalışır.

**✅ Test:** 
```bash
curl http://localhost:8080/api/health
```

### Frontend

```bash
cd frontend

# 1. Bağımlılıkları yükle
npm install

# 2. .env dosyasını oluştur
cp .env.example .env

# 3. Development server'ı başlat
npm run dev
```

Frontend varsayılan olarak `http://localhost:3000` adresinde çalışır.

## 🗂️ Proje Yapısı

```
ssh-terminal-app/
├── backend/
│   ├── cmd/
│   │   └── server/
│   │       └── main.go           # Ana entry point
│   ├── config/
│   │   └── config.go             # Konfigürasyon yönetimi
│   ├── database/
│   │   └── database.go           # DB bağlantı ve şema
│   ├── handlers/
│   │   └── health.go             # HTTP handler'lar
│   ├── middleware/
│   │   ├── cors.go               # CORS middleware
│   │   └── logging.go            # Request logging
│   ├── models/
│   │   ├── user.go               # User model
│   │   └── ssh_connection.go    # SSH connection model
│   ├── routes/
│   │   └── routes.go             # Route tanımları
│   ├── services/                 # Business logic
│   └── utils/
│       ├── response.go           # HTTP response helpers
│       └── validation.go         # Validation helpers
│
└── frontend/
    ├── src/
    │   ├── components/
    │   │   ├── Navbar.jsx        # Navigation bar
    │   │   └── Loading.jsx       # Loading component
    │   ├── pages/
    │   │   ├── Home.jsx          # Ana sayfa
    │   │   ├── Login.jsx         # Login sayfası
    │   │   └── Register.jsx      # Kayıt sayfası
    │   ├── services/
    │   │   └── api.js            # API client
    │   ├── context/              # React context (auth vb.)
    │   ├── hooks/                # Custom hooks
    │   ├── utils/                # Utility functions
    │   ├── App.jsx               # Ana app component
    │   ├── main.jsx              # Entry point
    │   └── index.css             # Global styles
    ├── index.html
    ├── vite.config.js
    └── tailwind.config.js
```

## 🔐 SSH Bağlantısı Nasıl Çalışır?

(Faz 4'te detaylandırılacak)

1. **Kullanıcı Kaydı**: Frontend'den SSH bağlantı bilgileri gönderilir
2. **Şifreleme**: Backend'de şifre/key AES-256 ile şifrelenir
3. **Veritabanı**: Şifrelenmiş veri SQLite'a kaydedilir
4. **WebSocket Bağlantısı**: Kullanıcı "Bağlan" butonuna tıklayınca WebSocket açılır
5. **SSH Bağlantısı**: Backend, golang.org/x/crypto/ssh ile gerçek SSH bağlantısı kurar
6. **Terminal Bridge**: WebSocket ↔ SSH I/O köprüsü kurulur
7. **Gerçek Zamanlı İletişim**: Kullanıcının terminal komutları SSH'a iletilir, çıktılar browser'a geri döner

## 🤖 Yapay Zeka Kullanımı

Bu proje tamamen **Claude 4.5 Opus** kullanılarak geliştirilmiştir.

### AI Kullanım Süreci:

1. **Mimari Tasarım**: Proje yapısı ve teknoloji seçimleri AI ile tartışılarak belirlendi
2. **Kod Üretimi**: Tüm kod dosyaları AI tarafından üretildi
3. **Best Practices**: Go ve React best practice'leri AI tarafından uygulandı
4. **Güvenlik**: JWT, OAuth, şifreleme gibi güvenlik katmanları AI rehberliğinde tasarlandı
5. **İteratif Geliştirme**: Her faz için AI ile iteratif olarak geliştirildi

### AI'nin Katkıları:
- ✅ Temiz ve maintainable kod yapısı
- ✅ Güvenlik odaklı tasarım
- ✅ Scalable mimari
- ✅ Comprehensive error handling
- ✅ Documentation ve code comments

## 📝 API Endpoints

### Health Check
```
GET /api/health
```

### Authentication (Faz 2)
```
POST /api/auth/register
POST /api/auth/login
GET  /api/auth/google
GET  /api/auth/google/callback
```

### SSH Connections (Faz 3 - Protected)
```
POST   /api/ssh/connections
GET    /api/ssh/connections
PUT    /api/ssh/connections/:id
DELETE /api/ssh/connections/:id
```

### WebSocket Terminal (Faz 4 - Protected)
```
WS /api/ws/terminal/:connectionId
```

## 🛠️ Teknolojiler

**Backend:**
- Go 1.21+
- Gorilla Mux (HTTP Router)
- Gorilla WebSocket
- SQLite3
- JWT (golang-jwt/jwt)
- Google OAuth 2.0
- bcrypt (Şifre hashleme)
- AES-256 (Şifreleme)

**Frontend:**
- React 18
- Vite
- React Router v6
- Tailwind CSS
- Axios
- xterm.js (Terminal emulator)

## 📊 Geliştirme Durumu

| Faz | Durum | Tamamlanma |
|-----|-------|------------|
| Faz 1: Temel Altyapı | ✅ Tamamlandı | 100% |
| Faz 2: Kimlik Doğrulama | 🔄 Bekliyor | 0% |
| Faz 3: SSH Yönetimi | 🔄 Bekliyor | 0% |
| Faz 4: SSH Terminal | 🔄 Bekliyor | 0% |

## 🔜 Sonraki Adımlar

1. **Faz 2**: Kimlik doğrulama sistemini implement et
2. **Faz 3**: SSH bağlantı yönetimi API'lerini tamamla
3. **Faz 4**: Gerçek SSH terminal fonksiyonunu implement et
4. **Testing**: Unit ve integration testleri ekle
5. **Deployment**: Production ortamına deploy et

## 📄 Lisans

Bu proje eğitim amaçlı geliştirilmiştir.

## 👨‍💻 Geliştirici

AI-Powered Development with Claude 4.5 Opus
