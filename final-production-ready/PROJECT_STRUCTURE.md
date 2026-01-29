# SSH Terminal App - Proje Yapısı

## 📁 Klasör Yapısı

```
ssh-terminal-app/
│
├── 📄 README.md                          # Ana proje dokümantasyonu
│
├── 📁 backend/                           # Go Backend
│   ├── 📄 .env.example                   # Environment değişkenleri şablonu
│   ├── 📄 .gitignore                     # Git ignore kuralları
│   ├── 📄 go.mod                         # Go modül dosyası
│   ├── 📄 Makefile                       # Build ve run komutları
│   │
│   ├── 📁 cmd/
│   │   └── 📁 server/
│   │       └── 📄 main.go                # 🚀 Ana entry point
│   │
│   ├── 📁 config/
│   │   └── 📄 config.go                  # ⚙️ Konfigürasyon yönetimi
│   │
│   ├── 📁 database/
│   │   └── 📄 database.go                # 🗄️ SQLite bağlantı ve şema
│   │
│   ├── 📁 handlers/
│   │   └── 📄 health.go                  # 🏥 Health check handler
│   │   # auth.go (Faz 2'de eklenecek)
│   │   # ssh.go (Faz 3'te eklenecek)
│   │   # websocket.go (Faz 4'te eklenecek)
│   │
│   ├── 📁 middleware/
│   │   ├── 📄 cors.go                    # 🌐 CORS middleware
│   │   └── 📄 logging.go                 # 📝 Request logging
│   │   # auth.go (Faz 2'de eklenecek)
│   │
│   ├── 📁 models/
│   │   ├── 📄 user.go                    # 👤 User model ve DTO'lar
│   │   └── 📄 ssh_connection.go          # 🖥️ SSH connection model
│   │
│   ├── 📁 routes/
│   │   └── 📄 routes.go                  # 🛤️ Route tanımları
│   │
│   ├── 📁 services/
│   │   # auth_service.go (Faz 2'de eklenecek)
│   │   # ssh_service.go (Faz 3'te eklenecek)
│   │   # encryption_service.go (Faz 3'te eklenecek)
│   │   # terminal_service.go (Faz 4'te eklenecek)
│   │
│   └── 📁 utils/
│       ├── 📄 response.go                # 📤 HTTP response helpers
│       └── 📄 validation.go              # ✅ Validation helpers
│       # jwt.go (Faz 2'de eklenecek)
│       # encryption.go (Faz 3'te eklenecek)
│
└── 📁 frontend/                          # React Frontend
    ├── 📄 .env.example                   # Environment değişkenleri şablonu
    ├── 📄 .gitignore                     # Git ignore kuralları
    ├── 📄 package.json                   # NPM dependencies
    ├── 📄 vite.config.js                 # Vite konfigürasyonu
    ├── 📄 tailwind.config.js             # Tailwind CSS konfigürasyonu
    ├── 📄 postcss.config.js              # PostCSS konfigürasyonu
    ├── 📄 index.html                     # HTML entry point
    │
    └── 📁 src/
        ├── 📄 main.jsx                   # 🚀 React entry point
        ├── 📄 App.jsx                    # 📱 Ana app component
        ├── 📄 index.css                  # 🎨 Global styles
        │
        ├── 📁 components/
        │   ├── 📄 Navbar.jsx             # 🧭 Navigation bar
        │   └── 📄 Loading.jsx            # ⏳ Loading spinner
        │   # ProtectedRoute.jsx (Faz 2'de eklenecek)
        │   # SSHConnectionCard.jsx (Faz 3'te eklenecek)
        │   # SSHConnectionForm.jsx (Faz 3'te eklenecek)
        │   # Terminal.jsx (Faz 4'te eklenecek)
        │
        ├── 📁 pages/
        │   ├── 📄 Home.jsx               # 🏠 Ana sayfa
        │   ├── 📄 Login.jsx              # 🔐 Login sayfası (placeholder)
        │   └── 📄 Register.jsx           # ✍️ Kayıt sayfası (placeholder)
        │   # Dashboard.jsx (Faz 3'te eklenecek)
        │   # TerminalPage.jsx (Faz 4'te eklenecek)
        │
        ├── 📁 services/
        │   └── 📄 api.js                 # 🌐 API client (Axios)
        │   # websocket.js (Faz 4'te eklenecek)
        │
        ├── 📁 context/
        │   # AuthContext.jsx (Faz 2'de eklenecek)
        │   # SSHContext.jsx (Faz 3'te eklenecek)
        │
        ├── 📁 hooks/
        │   # useAuth.js (Faz 2'de eklenecek)
        │   # useWebSocket.js (Faz 4'te eklenecek)
        │
        ├── 📁 utils/
        │   # validation.js (Faz 2'de eklenecek)
        │   # storage.js (Faz 2'de eklenecek)
        │
        └── 📁 assets/
            # images, icons (gerekirse)
```

## 🔄 Fazlara Göre Dosya Ekleme Planı

### ✅ Faz 1: Temel Altyapı (TAMAMLANDI)
**Backend:**
- ✅ cmd/server/main.go
- ✅ config/config.go
- ✅ database/database.go
- ✅ handlers/health.go
- ✅ middleware/cors.go
- ✅ middleware/logging.go
- ✅ models/user.go
- ✅ models/ssh_connection.go
- ✅ routes/routes.go
- ✅ utils/response.go
- ✅ utils/validation.go

**Frontend:**
- ✅ src/main.jsx
- ✅ src/App.jsx
- ✅ src/index.css
- ✅ src/components/Navbar.jsx
- ✅ src/components/Loading.jsx
- ✅ src/pages/Home.jsx
- ✅ src/pages/Login.jsx (placeholder)
- ✅ src/pages/Register.jsx (placeholder)
- ✅ src/services/api.js

### 🔄 Faz 2: Kimlik Doğrulama
**Backend:**
- handlers/auth.go
- middleware/auth.go
- services/auth_service.go
- utils/jwt.go

**Frontend:**
- pages/Login.jsx (implement)
- pages/Register.jsx (implement)
- context/AuthContext.jsx
- hooks/useAuth.js
- components/ProtectedRoute.jsx
- utils/storage.js

### 🔄 Faz 3: SSH Bağlantı Yönetimi
**Backend:**
- handlers/ssh.go
- services/ssh_service.go
- services/encryption_service.go
- utils/encryption.go

**Frontend:**
- pages/Dashboard.jsx
- components/SSHConnectionCard.jsx
- components/SSHConnectionForm.jsx
- context/SSHContext.jsx

### 🔄 Faz 4: SSH Terminal
**Backend:**
- handlers/websocket.go
- services/terminal_service.go

**Frontend:**
- pages/TerminalPage.jsx
- components/Terminal.jsx
- services/websocket.js
- hooks/useWebSocket.js

## 📊 Dosya İstatistikleri

### Mevcut Durum (Faz 1)
```
Backend:  13 dosya
Frontend: 11 dosya
Toplam:   24 dosya
```

### Tahmin Edilen Final
```
Backend:  ~20 dosya
Frontend: ~20 dosya
Toplam:   ~40 dosya
```

## 🎯 Önemli Notlar

1. **Modüler Yapı**: Her faz bağımsız olarak geliştirilebilir
2. **Separation of Concerns**: Her klasör spesifik bir sorumluluğa sahip
3. **Scalability**: Yeni özellikler kolayca eklenebilir
4. **Maintainability**: Kod organizasyonu temiz ve anlaşılır
5. **Best Practices**: Go ve React best practice'lerine uygun

## 🔗 Bağımlılıklar

### Backend Dependencies (go.mod)
- gorilla/mux - HTTP routing
- gorilla/websocket - WebSocket support
- golang-jwt/jwt - JWT authentication
- mattn/go-sqlite3 - SQLite driver
- golang.org/x/crypto - Encryption & SSH
- joho/godotenv - Environment variables
- rs/cors - CORS handling
- golang.org/x/oauth2 - Google OAuth

### Frontend Dependencies (package.json)
- react - UI framework
- react-router-dom - Routing
- axios - HTTP client
- @xterm/xterm - Terminal emulator
- tailwindcss - CSS framework
- vite - Build tool
