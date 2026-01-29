# 🔐 Google OAuth Kurulumu - Adım Adım Rehber

## 1. Google Cloud Console'da Proje Oluşturma

### Adım 1: Google Cloud Console'a Git
1. [Google Cloud Console](https://console.cloud.google.com/) açın
2. Google hesabınızla giriş yapın

### Adım 2: Yeni Proje Oluştur
1. Sol üst köşede proje seçiciye tıklayın
2. "NEW PROJECT" butonuna tıklayın
3. Proje adı girin: `SSH Terminal App`
4. "CREATE" tıklayın
5. Proje oluşturulmasını bekleyin (30-60 saniye)

## 2. OAuth Consent Screen Ayarlama

### Adım 1: OAuth Consent Screen'e Git
1. Sol menüden **APIs & Services** > **OAuth consent screen** seçin

### Adım 2: User Type Seçin
1. **External** seçin (public kullanıcılar için)
2. "CREATE" tıklayın

### Adım 3: App Information Doldurun

**App information:**
- App name: `SSH Terminal`
- User support email: `your-email@gmail.com` (kendi emailiniz)
- App logo: (opsiyonel)

**App Domain:**
- Application home page: `http://localhost:3000` (development için)
- Privacy policy link: (boş bırakabilirsiniz development'ta)
- Terms of service: (boş bırakabilirsiniz development'ta)

**Authorized domains:**
- Development için boş bırakabilirsiniz
- Production'da domain'inizi ekleyin (örn: `yourdomain.com`)

**Developer contact information:**
- Email: `your-email@gmail.com`

"SAVE AND CONTINUE" tıklayın

### Adım 4: Scopes Ekleyin
1. "ADD OR REMOVE SCOPES" tıklayın
2. Şu scope'ları seçin:
   - `.../auth/userinfo.email`
   - `.../auth/userinfo.profile`
3. "UPDATE" tıklayın
4. "SAVE AND CONTINUE" tıklayın

### Adım 5: Test Users (Development için)
1. "ADD USERS" tıklayın
2. Test etmek istediğiniz Gmail adreslerini ekleyin
3. "ADD" tıklayın
4. "SAVE AND CONTINUE" tıklayın

## 3. OAuth Client Credentials Oluşturma

### Adım 1: Credentials Sayfasına Git
1. Sol menüden **APIs & Services** > **Credentials** seçin

### Adım 2: OAuth Client ID Oluştur
1. "CREATE CREDENTIALS" tıklayın
2. "OAuth client ID" seçin

### Adım 3: Application Type
1. **Application type:** "Web application" seçin
2. **Name:** `SSH Terminal Web Client`

### Adım 4: Authorized JavaScript Origins
**Development için:**
```
http://localhost:3000
http://localhost:8080
```

**Production için (domain'iniz ile):**
```
https://yourdomain.com
https://api.yourdomain.com
```

### Adım 5: Authorized Redirect URIs
**Development için:**
```
http://localhost:8080/api/auth/google/callback
```

**Production için:**
```
https://yourdomain.com/api/auth/google/callback
```

veya

```
https://api.yourdomain.com/api/auth/google/callback
```

6. "CREATE" tıklayın

### Adım 6: Credentials'ı Kaydet
1. Açılan popup'ta:
   - **Client ID:** `xxx.apps.googleusercontent.com`
   - **Client Secret:** `GOCSPX-xxx`
2. Bu bilgileri kopyalayın ✅
3. "DOWNLOAD JSON" ile de indirebilirsiniz (yedek)

## 4. Backend .env Konfigürasyonu

Backend `.env` dosyanızı açın:

```bash
cd backend
nano .env
```

Google credentials'ları ekleyin:

```env
# Google OAuth
GOOGLE_CLIENT_ID=YOUR_CLIENT_ID.apps.googleusercontent.com
GOOGLE_CLIENT_SECRET=GOCSPX-YOUR_CLIENT_SECRET
GOOGLE_REDIRECT_URL=http://localhost:8080/api/auth/google/callback
```

**Örnek:**
```env
GOOGLE_CLIENT_ID=123456789-abcdef.apps.googleusercontent.com
GOOGLE_CLIENT_SECRET=GOCSPX-AbCdEf123456
GOOGLE_REDIRECT_URL=http://localhost:8080/api/auth/google/callback
```

Kaydedin ve çıkın.

## 5. Backend'i Yeniden Başlatın

```bash
cd backend
make run
```

Görmelisiniz:
```
Google OAuth initialized ✅
```

## 6. Test Edin!

### Adım 1: Login Sayfasına Git
```
http://localhost:3000/login
```

### Adım 2: "Sign in with Google" Tıklayın

### Adım 3: Google Hesabı Seçin
1. Test user olarak eklediğiniz Gmail hesabını seçin
2. İzinleri onaylayın

### Adım 4: Dashboard'a Yönlendirilmelisiniz
✅ Başarılı! Google OAuth çalışıyor!

## 🐛 Sorun Giderme

### Hata: "redirect_uri_mismatch"

**Neden:** Redirect URI eşleşmiyor

**Çözüm:**
1. Google Cloud Console > Credentials
2. OAuth Client ID'nizi düzenleyin
3. "Authorized redirect URIs" kontrol edin:
   ```
   http://localhost:8080/api/auth/google/callback
   ```
4. Kaydedin ve tekrar deneyin

### Hata: "Access blocked: This app's request is invalid"

**Neden:** OAuth consent screen yapılandırılmamış

**Çözüm:**
1. OAuth consent screen'i yukarıdaki adımlarla tamamlayın
2. Test user ekleyin
3. Tekrar deneyin

### Hata: "Google OAuth not configured" (Backend)

**Neden:** `.env` dosyasında credentials yok

**Çözüm:**
```bash
cd backend
cat .env | grep GOOGLE
```

Boş ise credentials'ları ekleyin ve backend'i yeniden başlatın.

### Hata: "Warning: This app isn't verified"

**Neden:** Google verification süreci tamamlanmamış

**Çözüm (Development):**
1. "Advanced" tıklayın
2. "Go to SSH Terminal (unsafe)" tıklayın
3. İzinleri onaylayın
4. Bu normal development sürecinde!

**Çözüm (Production):**
1. Google verification sürecine başvurun
2. Bu birkaç gün sürebilir

## 📝 Production Checklist

Production'a çıkmadan önce:

- [ ] OAuth consent screen production'a uygun
- [ ] Redirect URI production domain'i ile güncellendi
- [ ] JavaScript origins production domain'i ile güncellendi
- [ ] Privacy Policy ve Terms of Service linkleri eklendi
- [ ] App logo eklendi
- [ ] Google verification tamamlandı (önemli!)

## 🔐 Güvenlik Notları

1. **Client Secret'ı ASLA commit etmeyin**
   - `.env` dosyası `.gitignore`'da olmalı

2. **Production'da environment variables kullanın**
   - Hosting platformunuzda environment variables ayarlayın
   - `.env` dosyası production'da olmamalı

3. **HTTPS zorunlu**
   - Production'da mutlaka HTTPS kullanın
   - HTTP redirect URI'ler production'da çalışmaz

4. **Domain verification**
   - Production domain'inizi Google'da verify edin

## ✅ Test Checklist

- [ ] Google Console'da proje oluşturuldu
- [ ] OAuth consent screen yapılandırıldı
- [ ] OAuth Client ID oluşturuldu
- [ ] Client ID ve Secret kopyalandı
- [ ] Backend `.env`'ye eklendi
- [ ] Backend yeniden başlatıldı
- [ ] "Google OAuth initialized" görüldü
- [ ] Login sayfasında "Sign in with Google" butonu var
- [ ] Butona tıklayınca Google'a yönleniyor
- [ ] Giriş başarılı
- [ ] Dashboard'a yönlendiriliyor
- [ ] User bilgileri doğru görünüyor

## 🎉 Başarılı!

Google OAuth entegrasyonu tamamlandı!

Artık kullanıcılar hem email/password hem de Google hesabı ile giriş yapabilir!
