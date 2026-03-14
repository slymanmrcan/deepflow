# 🚀 DeepFlow - Hızlı Başlangıç

## 3 Adımda Başla

### 0️⃣ Tek Komutla Local Başlat
```bash
make up
```
Bu komut web bağımlılıklarını kurar, backend + web build alır ve daemon'ı başlatır.

### 1️⃣ Derle
```bash
make build
```

### (Opsiyonel) DMG Paketle
```bash
make dmg
# Çıktı: dist/DeepFlow-<versiyon>.dmg
```

### (Opsiyonel) Hosts Bloklarini Temizle
```bash
make unblock-hosts
```

### 2️⃣ Daemon'ı Başlat
```bash
sudo ./bin/deepflowd
```

### 3️⃣ Web UI'yi Aç
Tarayıcında: **http://localhost:9876**

---

## 🎯 İlk Kullanım

### Web Arayüzünden:

1. **Dashboard** sekmesinde günlük istatistiklerini gör
2. **Focus Timer** ile Pomodoro başlat
3. **Site Blocker** ile dikkat dağıtıcı siteleri engelle

### Terminal'den:

```bash
# Site engelle
./bin/deepflow block add instagram.com

# Pomodoro başlat
./bin/deepflow pomodoro start work

# İstatistikleri gör
./bin/deepflow stats
```

---

## 📱 Özellikler

✅ **Site Engelleme** - Hosts dosyası tabanlı, sistem seviyesinde  
✅ **Pomodoro Timer** - 25/5/15 dakikalık çalışma/mola döngüleri  
✅ **Aktivite Takibi** - Hangi uygulamada ne kadar vakit geçirdiğini gör  
✅ **Web Arayüzü** - Modern, karanlık temalı React UI  
✅ **CLI Araçları** - Renkli, kullanıcı dostu terminal komutları  

---

## 🆘 Sorun mu var?

**Daemon başlamıyor:**
```bash
pkill -f deepflowd
sudo ./bin/deepflowd
```

**Web UI açılmıyor:**
- Daemon'ın çalıştığından emin ol: `lsof -i :9876`
- Tarayıcı cache'ini temizle

**Detaylı kullanım:** `KULLANIM.md` dosyasına bak

---

**Hazırsın! 🎉**
