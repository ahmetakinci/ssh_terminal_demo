# Frontend Kurulum Talimatları

## ÖNEMLİ: xterm Paketlerini Yükleyin

Terminal çalışması için xterm kütüphanelerini yüklemeniz gerekiyor:

```bash
cd frontend

# xterm ve addon'larını yükle
npm install @xterm/xterm @xterm/addon-fit @xterm/addon-web-links

# Dev server'ı başlat
npm run dev
```

## Tam Kurulum Adımları

### 1. Proje Dosyalarını Çıkarın

```bash
# Ana klasörünüzde
tar -xzf phase4-final.tar.gz
```

### 2. Backend Başlatın

```bash
cd backend
make run
```

### 3. Frontend Dependencies ve Başlatma

```bash
cd frontend

# ÖNCE xterm paketlerini yükleyin
npm install @xterm/xterm @xterm/addon-fit @xterm/addon-web-links

# Sonra başlatın
npm run dev
```

## Test

1. `http://localhost:3000/dashboard` açın
2. SSH bağlantısı oluşturun
3. "Connect" tıklayın
4. Terminal açılsın! ✅

## Eğer Hata Alırsanız

### "Cannot find module '@xterm/xterm'"

```bash
cd frontend
npm install @xterm/xterm @xterm/addon-fit @xterm/addon-web-links
```

### WebSocket bağlanamıyor

Backend çalıştığından emin olun:
```bash
cd backend
make run
```

Başarılar! 🚀
