# 🧪 DeepFlow Test Senaryosu

Bu dosya, DeepFlow'un tüm özelliklerini test etmek için adım adım rehberdir.

## ✅ Test Checklist

### 1. Daemon Başlatma
```bash
sudo ./bin/deepflowd
```

**Beklenen Çıktı:**
```
2026/02/25 XX:XX:XX Running database migrations...
2026/02/25 XX:XX:XX Database connected at /Users/.../deepflow.db
2026/02/25 XX:XX:XX Starting server on port 9876...
2026/02/25 XX:XX:XX Web UI available at http://localhost:9876
```

- [ ] Daemon başarıyla başladı
- [ ] Port 9876 dinleniyor
- [ ] Veritabanı oluşturuldu

---

### 2. Web UI Testi

**Adres:** http://localhost:9876

#### Dashboard
- [ ] Sayfa yüklendi
- [ ] Sidebar görünüyor
- [ ] Dashboard sekmesi aktif
- [ ] İstatistik kartları görünüyor

#### Focus Timer
- [ ] Focus Timer sekmesine geçiş yapıldı
- [ ] Timer kontrolleri görünüyor
- [ ] Work/Break butonları çalışıyor

#### Site Blocker
- [ ] Site Blocker sekmesine geçiş yapıldı
- [ ] Site ekleme formu görünüyor
- [ ] Site listesi görünüyor

---

### 3. Site Engelleme Testi

```bash
# Site ekle
./bin/deepflow block add instagram.com
```

**Beklenen:** ✓ Blocked instagram.com successfully

```bash
# Listeyi gör
./bin/deepflow block list
```

**Beklenen:** Renkli tablo ile instagram.com görünmeli

```bash
# Tarayıcıda test et
open https://instagram.com
```

**Beklenen:** Site açılmamalı (connection refused)

```bash
# Bypass aktif et
./bin/deepflow block bypass instagram.com --duration 5
```

**Beklenen:** ⏰ Bypass active until XX:XX

```bash
# Tekrar dene
open https://instagram.com
```

**Beklenen:** Site açılmalı (5 dakika boyunca)

```bash
# Engeli kaldır
./bin/deepflow block remove instagram.com
```

**Beklenen:** ✓ Removed site successfully

**Test Sonuçları:**
- [ ] Site ekleme çalışıyor
- [ ] Site listeleme çalışıyor
- [ ] Engelleme aktif
- [ ] Bypass çalışıyor
- [ ] Silme çalışıyor

---

### 4. Pomodoro Testi

```bash
# Pomodoro başlat
./bin/deepflow pomodoro start work
```

**Beklenen:** 🍅 Pomodoro started: work

```bash
# Durumu kontrol et
./bin/deepflow pomodoro status
```

**Beklenen:**
```
⏱  Pomodoro Status

State: work
Remaining: XXXX seconds
```

```bash
# Durdur
./bin/deepflow pomodoro stop
```

**Beklenen:** ✓ Pomodoro stopped

**Test Sonuçları:**
- [ ] Pomodoro başlatma çalışıyor
- [ ] Durum görüntüleme çalışıyor
- [ ] Durdurma çalışıyor

---

### 5. İstatistik Testi

```bash
./bin/deepflow stats
```

**Beklenen:**
```
📊 Stats for 2026-02-25

Total Time: Xh Xm
✓ Productive: Xh Xm (XX.X%)
✗ Distracted: Xh Xm (XX.X%)
○ Neutral:    Xh Xm (XX.X%)

📱 Top Apps:
Application                    Duration
--------------------------------------------------
...
```

**Test Sonuçları:**
- [ ] İstatistikler görüntüleniyor
- [ ] Renkli çıktı çalışıyor
- [ ] Uygulama listesi görünüyor

---

### 6. API Testi

```bash
# Health check
curl http://localhost:9876/api/health

# Status
curl http://localhost:9876/api/status

# Blocked sites
curl http://localhost:9876/api/blocker

# Stats
curl http://localhost:9876/api/stats

# Pomodoro status
curl http://localhost:9876/api/pomodoro/status
```

**Test Sonuçları:**
- [ ] Tüm endpoint'ler yanıt veriyor
- [ ] JSON formatı doğru

---

### 7. Hata Durumları

```bash
# Daemon olmadan CLI kullan
pkill -f deepflowd
./bin/deepflow stats
```

**Beklenen:** ✗ Error connecting to daemon

```bash
# Geçersiz domain
sudo ./bin/deepflowd &
./bin/deepflow block add "invalid domain with spaces"
```

**Beklenen:** Hata mesajı

**Test Sonuçları:**
- [ ] Hata mesajları anlaşılır
- [ ] Renkli hata çıktıları çalışıyor

---

## 📊 Test Özeti

**Toplam Test:** 25+  
**Başarılı:** ___  
**Başarısız:** ___  

**Notlar:**
- 
- 
- 

---

## 🐛 Bilinen Sorunlar

1. 
2. 
3. 

---

**Test Tarihi:** ___________  
**Test Eden:** ___________  
**Versiyon:** 1.0.0
