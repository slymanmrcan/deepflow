# 🌊 DeepFlow Kullanım Kılavuzu

DeepFlow, macOS için Go ile yazılmış bir üretkenlik aracıdır. Site engelleme, Pomodoro timer ve aktivite takibi özellikleri sunar.

## 📋 İçindekiler

- [Kurulum](#-kurulum)
- [Hızlı Başlangıç](#-hızlı-başlangıç)
- [Komutlar](#-komutlar)
- [Örnekler](#-örnekler)
- [Sorun Giderme](#-sorun-giderme)

---

## 🚀 Kurulum

### Gereksinimler

- macOS 10.15+
- Go 1.21+ (sadece geliştirme için)
- Sudo yetkisi (site engelleme için)

### Adım 1: Projeyi Derle

```bash
# Projeyi klonla veya indir
cd deepflow

# Bağımlılıkları yükle
go mod download

# Binary'leri derle
make build
```

Bu komut `bin/` klasöründe iki dosya oluşturur:
- `deepflowd` - Arka plan servisi (daemon)
- `deepflow` - Komut satırı aracı (CLI)

### Adım 2: Binary'leri Sistem Yoluna Ekle (Opsiyonel)

```bash
# Binary'leri /usr/local/bin'e kopyala
sudo cp bin/deepflow /usr/local/bin/
sudo cp bin/deepflowd /usr/local/bin/

# Artık her yerden çalıştırabilirsin
deepflow --help
```

---

## ⚡ Hızlı Başlangıç

### 1. Daemon'ı Başlat

Daemon, arka planda çalışan ve tüm özellikleri yöneten servistir. **Sudo ile başlatılmalıdır** (site engelleme için `/etc/hosts` dosyasını düzenlemek gerekir).

```bash
# Daemon'ı başlat
sudo ./bin/deepflowd

# Veya sistem yoluna eklediysen
sudo deepflowd
```

Daemon başarıyla başladığında şu mesajları göreceksin:
```
2026/02/25 00:00:00 Running database migrations...
2026/02/25 00:00:00 Database connected at /Users/kullanici/Library/Application Support/DeepFlow/deepflow.db
2026/02/25 00:00:00 Starting server on port 9876...
2026/02/25 00:00:00 Web UI available at http://localhost:9876
```

### 2. Web Arayüzünü Aç

Tarayıcında şu adresi aç:

```
http://localhost:9876
```

Modern, karanlık temalı bir arayüz göreceksin:
- 📊 **Dashboard**: Günlük istatistikler ve grafikler
- ⏱️ **Focus Timer**: Pomodoro zamanlayıcı
- 🚫 **Site Blocker**: Site engelleme yönetimi

### 3. CLI ile Kontrol Et (Opsiyonel)

Web UI'ye ek olarak, terminal komutlarını da kullanabilirsin:

```bash
./bin/deepflow stats
./bin/deepflow block list
./bin/deepflow pomodoro status
```

---

## 📚 Komutlar

### Site Engelleme

#### Site Ekle
```bash
./bin/deepflow block add instagram.com
./bin/deepflow block add twitter.com
./bin/deepflow block add youtube.com
```

#### Engellenen Siteleri Listele
```bash
./bin/deepflow block list
```

Çıktı:
```
🚫 Blocked Sites

ID         Domain                         Active   Bypass Until   
----------------------------------------------------------------------
abc12345   instagram.com                  ✓        -              
def67890   twitter.com                    ✓        -              
```

#### Site Engelini Kaldır
```bash
# Domain ile
./bin/deepflow block remove instagram.com

# Veya ID ile
./bin/deepflow block remove abc12345
```

#### Geçici Erişim (Bypass)
Acil durumlar için bir siteye geçici erişim aç:

```bash
# 10 dakikalığına (varsayılan)
./bin/deepflow block bypass instagram.com

# 30 dakikalığına
./bin/deepflow block bypass instagram.com --duration 30
```

Bypass aktifken site erişilebilir olur, süre dolunca otomatik olarak tekrar engellenir.

---

### Pomodoro Timer

#### Pomodoro Başlat

```bash
# Çalışma süresi (25 dk)
./bin/deepflow pomodoro start work

# Kısa mola (5 dk)
./bin/deepflow pomodoro start short

# Uzun mola (15 dk)
./bin/deepflow pomodoro start long
```

Çıktı:
```
🍅 Pomodoro started: work
   Use 'deepflow pomodoro status' to check progress
```

#### Pomodoro Durumunu Kontrol Et

```bash
./bin/deepflow pomodoro status
```

Çıktı:
```
⏱  Pomodoro Status

State: work
Remaining: 1234 seconds
```

#### Pomodoro'yu Durdur

```bash
./bin/deepflow pomodoro stop
```

---

### İstatistikler

Günlük aktivite istatistiklerini görüntüle:

```bash
./bin/deepflow stats
```

Çıktı:
```
📊 Stats for 2026-02-25

Total Time: 5h 30m
✓ Productive: 3h 45m (68.2%)
✗ Distracted: 1h 15m (22.7%)
○ Neutral:    0h 30m (9.1%)

📱 Top Apps:
Application                    Duration
--------------------------------------------------
Visual Studio Code             2h 15m
Chrome                         1h 30m
Terminal                       0h 45m
```

---

## 💡 Örnekler

### Örnek 1: Odaklanma Seansı

```bash
# 1. Dikkat dağıtıcı siteleri engelle
./bin/deepflow block add instagram.com
./bin/deepflow block add twitter.com
./bin/deepflow block add youtube.com

# 2. Pomodoro başlat
./bin/deepflow pomodoro start work

# 3. 25 dakika çalış, süre bitince bildirim gelir

# 4. Mola ver
./bin/deepflow pomodoro start short

# 5. Günün sonunda istatistiklere bak
./bin/deepflow stats
```

### Örnek 2: Acil Durum Erişimi

```bash
# YouTube'da bir tutorial izlemen gerekiyor
./bin/deepflow block bypass youtube.com --duration 15

# 15 dakika sonra otomatik olarak tekrar engellenir
```

### Örnek 3: Hafta Sonu Modu

```bash
# Tüm engelleri kaldır
./bin/deepflow block list  # ID'leri al
./bin/deepflow block remove <id1>
./bin/deepflow block remove <id2>

# Pazartesi tekrar ekle
./bin/deepflow block add instagram.com
```

---

## 🔧 Sorun Giderme

### Daemon Başlamıyor

**Hata:** `failed to listen: bind: address already in use`

**Çözüm:** Port 9876 zaten kullanımda. Eski daemon'ı kapat:
```bash
pkill -f deepflowd
sudo ./bin/deepflowd
```

---

### Site Engelleme Çalışmıyor

**Hata:** `WARNING: DeepFlow daemon is NOT running as root`

**Çözüm:** Daemon'ı sudo ile başlat:
```bash
sudo ./bin/deepflowd
```

---

### CLI Daemon'a Bağlanamıyor

**Hata:** `Error connecting to daemon: connection refused`

**Çözüm:** Daemon'ın çalıştığından emin ol:
```bash
# Daemon'ı kontrol et
lsof -i :9876

# Çalışmıyorsa başlat
sudo ./bin/deepflowd
```

---

### Veritabanı Hatası

**Hata:** `Failed to connect to database`

**Çözüm:** Veritabanı klasörünün var olduğundan emin ol:
```bash
mkdir -p ~/Library/Application\ Support/DeepFlow
```

---

## 🎯 İpuçları

1. **Daemon'ı Otomatik Başlat:** macOS LaunchAgent kullanarak daemon'ı sistem başlangıcında otomatik başlatabilirsin (yakında eklenecek).

2. **Alias Kullan:** `.bashrc` veya `.zshrc` dosyana ekle:
   ```bash
   alias df='./bin/deepflow'
   alias dfd='sudo ./bin/deepflowd'
   ```

3. **Hosts Dosyasını Kontrol Et:** Engellenen siteler `/etc/hosts` dosyasına eklenir:
   ```bash
   cat /etc/hosts | grep "# DeepFlow"
   ```

4. **Veritabanını Sıfırla:** Tüm verileri silmek istersen:
   ```bash
   rm ~/Library/Application\ Support/DeepFlow/deepflow.db
   sudo ./bin/deepflowd  # Yeni veritabanı oluşturulur
   ```

---

## 📊 Aktivite Kategorileri

DeepFlow, uygulamaları otomatik olarak kategorize eder:

**Productive (Üretken):**
- Visual Studio Code, Xcode, IntelliJ
- Terminal, iTerm
- Notion, Obsidian

**Distracted (Dikkat Dağıtıcı):**
- Instagram, Twitter, Facebook
- YouTube, Netflix
- Oyunlar

**Neutral (Nötr):**
- Finder, System Preferences
- Mail, Calendar
- Diğer uygulamalar

Kategorileri özelleştirmek için `internal/tracker/categorizer.go` dosyasını düzenleyebilirsin.

---

## 🔐 Gizlilik

- Tüm veriler yerel SQLite veritabanında saklanır
- Hiçbir veri internete gönderilmez
- Veritabanı konumu: `~/Library/Application Support/DeepFlow/deepflow.db`
- İstediğin zaman veritabanını silebilirsin

---

## 🆘 Yardım

Daha fazla bilgi için:

```bash
./bin/deepflow --help
./bin/deepflow block --help
./bin/deepflow pomodoro --help
```

Veya dokümantasyona göz at:
- [Mimari](docs/specs/architecture.md)
- [API Dokümantasyonu](docs/specs/api.md)
- [CLI Komutları](docs/specs/cli.md)

---

**Not:** DeepFlow aktif geliştirme aşamasında. Öneriler ve hata raporları için issue açabilirsin.
