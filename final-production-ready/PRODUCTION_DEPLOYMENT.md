# 🚀 Production Deployment Rehberi

Projenizi canlıya almak için birkaç ücretsiz seçenek var. En basit ve ücretsiz olanlarını göstereceğim.

## Seçenek 1: Railway.app (ÖNERİLEN - En Kolay)

Railway hem backend hem frontend için mükemmel ve çok kolay!

### Backend Deployment (Railway)

#### 1. Railway Hesabı Oluştur
1. [railway.app](https://railway.app) git
2. GitHub ile giriş yap

#### 2. Yeni Proje Oluştur
1. "New Project" tıkla
2. "Deploy from GitHub repo" seç
3. GitHub repo'nuzu seç (projeyi GitHub'a push etmiş olmalısınız)

#### 3. Backend Servisi
1. "Add Service" tıkla
2. GitHub repo'nuzu seç
3. Root directory: `backend`
4. Build command: `go build -o main cmd/server/main.go`
5. Start command: `./main`

#### 4. Environment Variables Ekle
Variables tab'ına git ve ekle:

```env
PORT=8080
ENVIRONMENT=production
DB_PATH=/app/data/ssh_terminal.db
JWT_SECRET=SUPER-GUVENLI-PRODUCTION-SECRET-BURAYA-32-KARAKTER
JWT_EXPIRATION=24h
REFRESH_TOKEN_EXPIRATION=168h
GOOGLE_CLIENT_ID=your-google-client-id
GOOGLE_CLIENT_SECRET=your-google-client-secret
GOOGLE_REDIRECT_URL=https://your-backend-url.railway.app/api/auth/google/callback
FRONTEND_URL=https://your-frontend-url.vercel.app
ENCRYPTION_KEY=tam-32-karakter-buraya-12345678
```

#### 5. Deploy Et
1. "Deploy" tıkla
2. Backend deploy edilecek
3. URL'i kopyala (örn: `https://ssh-terminal-backend.railway.app`)

### Frontend Deployment (Vercel)

#### 1. Vercel Hesabı
1. [vercel.com](https://vercel.com) git
2. GitHub ile giriş yap

#### 2. Yeni Proje
1. "Add New..." > "Project"
2. GitHub repo'nuzu seç
3. Framework: React
4. Root Directory: `frontend`
5. Build Command: `npm run build`
6. Output Directory: `dist`

#### 3. Environment Variables
```env
VITE_API_URL=https://your-backend-url.railway.app/api
```

#### 4. Deploy
1. "Deploy" tıkla
2. Frontend deploy edilecek
3. URL'i al (örn: `https://ssh-terminal.vercel.app`)

#### 5. Backend URL'i Güncelle
Railway'deki backend environment variables'a dön:
```env
FRONTEND_URL=https://ssh-terminal.vercel.app
```

---

## Seçenek 2: Render.com (Tümü Bir Yerde)

Render.com ile hem backend hem frontend aynı yerde!

### Backend (Render Web Service)

#### 1. Render Hesabı
1. [render.com](https://render.com) git
2. GitHub ile giriş yap

#### 2. New Web Service
1. "New +" > "Web Service"
2. GitHub repo'nuzu bağla
3. Name: `ssh-terminal-backend`
4. Region: Frankfurt (Avrupa için)
5. Branch: `main`
6. Root Directory: `backend`
7. Runtime: `Go`
8. Build Command:
   ```bash
   go build -o main cmd/server/main.go
   ```
9. Start Command:
   ```bash
   ./main
   ```
10. Instance Type: `Free`

#### 3. Environment Variables
"Environment" tab'ında ekle:
```env
PORT=8080
ENVIRONMENT=production
DB_PATH=/var/data/ssh_terminal.db
JWT_SECRET=super-guvenli-secret-32-karakter
ENCRYPTION_KEY=32-karakter-encryption-key-12345
GOOGLE_CLIENT_ID=your-client-id
GOOGLE_CLIENT_SECRET=your-client-secret
GOOGLE_REDIRECT_URL=https://ssh-terminal-backend.onrender.com/api/auth/google/callback
FRONTEND_URL=https://ssh-terminal-frontend.onrender.com
```

#### 4. Deploy
"Create Web Service" tıkla!

### Frontend (Render Static Site)

#### 1. New Static Site
1. "New +" > "Static Site"
2. Repo seç
3. Name: `ssh-terminal-frontend`
4. Branch: `main`
5. Root Directory: `frontend`
6. Build Command:
   ```bash
   npm install && npm run build
   ```
7. Publish Directory: `dist`

#### 2. Environment Variables
```env
VITE_API_URL=https://ssh-terminal-backend.onrender.com/api
```

#### 3. Deploy
"Create Static Site" tıkla!

---

## Seçenek 3: Fly.io (Docker ile)

Daha gelişmiş ama güçlü seçenek.

### Dockerfile'lar Oluştur

**backend/Dockerfile:**
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o main cmd/server/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/main .
COPY .env.example .env
EXPOSE 8080
CMD ["./main"]
```

**frontend/Dockerfile:**
```dockerfile
FROM node:18-alpine AS builder
WORKDIR /app
COPY package*.json ./
RUN npm install
COPY . .
RUN npm run build

FROM nginx:alpine
COPY --from=builder /app/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/conf.d/default.conf
EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
```

**frontend/nginx.conf:**
```nginx
server {
    listen 80;
    server_name _;
    root /usr/share/nginx/html;
    index index.html;
    
    location / {
        try_files $uri $uri/ /index.html;
    }
}
```

### Fly.io Deploy
```bash
# Fly CLI kur
curl -L https://fly.io/install.sh | sh

# Login
fly auth login

# Backend deploy
cd backend
fly launch --name ssh-terminal-backend
fly deploy

# Frontend deploy
cd ../frontend
fly launch --name ssh-terminal-frontend
fly deploy
```

---

## 📝 Deployment Sonrası Yapılacaklar

### 1. Google OAuth Güncelle

Google Cloud Console'da:
1. Credentials > OAuth Client ID'nizi düzenleyin
2. **Authorized JavaScript origins:**
   ```
   https://your-frontend-url.vercel.app
   ```
3. **Authorized redirect URIs:**
   ```
   https://your-backend-url.railway.app/api/auth/google/callback
   ```

### 2. Environment Variables Test Et

Backend URL'e git:
```
https://your-backend-url.railway.app/api/health
```

Görmelisiniz:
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

### 3. Frontend Test Et

```
https://your-frontend-url.vercel.app
```

- Register yapın
- Login olun
- SSH connection ekleyin
- Terminal'e bağlanın

### 4. Database Persistence

**Railway:** Otomatik persistent volume
**Render:** Volume eklemek gerekebilir
**Fly.io:** Volume oluşturun:
```bash
fly volumes create ssh_data --size 1
```

---

## 🔐 Production Güvenlik Checklist

- [ ] JWT_SECRET değiştirildi (güçlü, 32+ karakter)
- [ ] ENCRYPTION_KEY değiştirildi (tam 32 karakter)
- [ ] Google OAuth production URL'leri güncellendi
- [ ] HTTPS kullanılıyor (HTTP yok!)
- [ ] CORS frontend domain'e kısıtlandı
- [ ] Database yedekleme stratejisi var
- [ ] Environment variables güvende (.env commit edilmemiş)
- [ ] SSH host key verification production'da aktif
- [ ] Rate limiting eklenmiş (opsiyonel)

---

## 📊 Monitoring ve Logs

### Railway
1. Project > Deployments > Logs
2. Real-time log stream

### Render
1. Dashboard > Logs tab
2. Real-time görüntüleme

### Vercel
1. Project > Deployments > Function Logs

---

## 💰 Maliyet

### Ücretsiz Limitler

**Railway:**
- $5/ay ücretsiz kredi
- 500 saat/ay
- ✅ Bu proje için yeterli

**Render:**
- Free tier: 750 saat/ay
- Otomatik sleep (15 dk inaktivite)
- ✅ Yeterli ama yavaş başlatma

**Vercel:**
- Unlimited deployments
- 100GB bandwidth
- ✅ Frontend için mükemmel

**Fly.io:**
- 3 VM ücretsiz
- 160GB transfer
- ✅ İyi performans

---

## 🎯 Önerilen Kombinasyon

**EN İYİ:**
- Backend: Railway.app
- Frontend: Vercel
- Database: Railway (persistent volume)

**NEDEN:**
- ✅ Kolay setup
- ✅ Ücretsiz
- ✅ İyi performans
- ✅ Auto-scaling
- ✅ Güvenilir

---

## 🚀 Hızlı Deploy (Railway + Vercel)

### 1. GitHub'a Push
```bash
git init
git add .
git commit -m "Initial commit"
git remote add origin your-repo-url
git push -u origin main
```

### 2. Railway Backend (5 dakika)
1. railway.app > New Project > GitHub repo
2. Root: `backend`
3. Environment variables ekle
4. Deploy!
5. URL'i kopyala

### 3. Vercel Frontend (3 dakika)
1. vercel.com > New Project > GitHub repo
2. Root: `frontend`
3. VITE_API_URL ekle
4. Deploy!

### 4. Test (2 dakika)
1. Frontend URL'e git
2. Register yap
3. ✅ CANLI!

**Toplam: 10 dakika!** 🎉

---

## 📝 Final Checklist

- [ ] GitHub'a push edildi
- [ ] Railway backend deploy edildi
- [ ] Vercel frontend deploy edildi
- [ ] Environment variables ayarlandı
- [ ] Google OAuth güncellendi
- [ ] Health check çalışıyor
- [ ] Frontend açılıyor
- [ ] Register/Login çalışıyor
- [ ] SSH connection eklenebiliyor
- [ ] Terminal açılıyor
- [ ] ✅ PROJE CANLI!

---

## 🎉 TEBRİKLER!

Projeniz artık canlıda!

**URL'iniz:** `https://your-app.vercel.app`

Bunu iş başvurusunda paylaşabilirsiniz! 🚀
