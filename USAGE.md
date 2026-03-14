# 🌊 DeepFlow Kullanım Kılavuzu

DeepFlow, macOS için geliştirilmiş, dikkatinizi korumanıza yardımcı olan bir üretkenlik aracıdır. Site engelleme ve aktivite takibi özelliklerini içerir. Web UI opsiyoneldir; tüm temel işlevler CLI üzerinden kullanılabilir.

## 🚀 Kurulum ve Başlatma

DeepFlow iki ana bileşenden oluşur:
1.  **Daemon (`deepflowd`)**: Arka planda çalışır, siteleri engeller ve istatistikleri toplar.
2.  **CLI (`deepflow`)**: Terminal üzerinden daemon'ı yönetmenizi sağlar.

### 1. Derleme (Build)
Projeyi derlemek için proje ana dizininde şu komutu çalıştırın:
```bash
make build
# Veya manuel olarak:
go build -o bin/deepflow ./cmd/deepflow
go build -o bin/deepflowd ./cmd/deepflowd
```

### 2. Daemon'ı Başlatma
Site engelleme özelliklerinin çalışması için daemon'ın **root (sudo)** yetkisiyle çalışması gerekir (`/etc/hosts` dosyasını yönetebilmek için).

```bash
sudo ./bin/deepflowd
```
Daemon çalıştıktan sonra bu terminal penceresini açık bırakabilir veya yeni bir terminal sekmesine geçebilirsiniz.

Arka planda çalıştırmak için:
```bash
sudo ./bin/deepflowd >/tmp/deepflowd.log 2>&1 &
```

Çalıştığını doğrulamak için:
```bash
curl -s http://localhost:9876/api/health
```
veya:
```bash
sudo lsof -iTCP:9876 -sTCP:LISTEN
```

### 3. macOS Izinleri (Aktivite Takibi)
Aktivite takibi (aktif pencere/app) icin macOS izinleri gerekir. Ilk calistirmadan sonra asagidaki izinleri verin:

1. System Settings -> Privacy & Security -> Automation
2. `deepflowd` icin "System Events" kontrol iznini acin.

Gerekiyorsa ek olarak:

1. System Settings -> Privacy & Security -> Accessibility
2. `deepflowd` uygulamasini ekleyip izin verin.

Not: `deepflowd` listede yoksa once `sudo ./bin/deepflowd` ile bir kez calistirin, sonra ayarlari tekrar acin.

### 4. Otomatik Baslatma (LaunchDaemon)
Site engellemenin calismasi icin daemon'in root olarak acilmasi gerekir. Bu nedenle LaunchDaemon kullanin:

```bash
# Derledikten sonra binary'i standart konuma kopyalayin
sudo cp ./bin/deepflowd /usr/local/bin/deepflowd

# LaunchDaemon plist dosyasini yukleyin
sudo cp ./scripts/com.deepflow.daemon.plist /Library/LaunchDaemons/com.deepflow.daemon.plist
sudo launchctl load -w /Library/LaunchDaemons/com.deepflow.daemon.plist
```

Durumu kontrol etmek icin:
```bash
sudo launchctl list | grep deepflow
```

Durdurmak ve kaldirmak icin:
```bash
sudo launchctl unload -w /Library/LaunchDaemons/com.deepflow.daemon.plist
sudo rm /Library/LaunchDaemons/com.deepflow.daemon.plist
```

---

## 🛡️ Site Engelleme (Blocker)

Dikkat dağıtıcı siteleri engelleyerek odaklanın.

### Web Arayüzü ile Yönetim
Tarayıcınızdan `http://localhost:5173` adresine giderek **Site Blocker** sekmesinden engelli siteleri görsel olarak yönetebilirsiniz. (Opsiyonel)

### CLI ile Yönetim
Bir siteyi engellemek için:
```bash
./bin/deepflow block add instagram.com
./bin/deepflow block add youtube.com
```

### Engellenenleri Listeleme
Hangi sitelerin engellendiğini ve bypass durumlarını görmek için:
```bash
./bin/deepflow block list
```

### Site Kaldırma
Bir siteyi engelleme listesinden çıkarmak için:
```bash
./bin/deepflow block remove instagram.com
# Veya ID ile:
./bin/deepflow block remove <site_id>
```

### Geçici İzin (Bypass)
Engelli bir siteye kısa süreliğine erişmeniz gerekiyorsa:
```bash
# 10 dakika (varsayılan) izin ver
./bin/deepflow block bypass instagram.com

# 30 dakika izin ver
./bin/deepflow block bypass instagram.com --duration 30
```

---

## 🍅 Focus Timer (Pomodoro)

DeepFlow, Pomodoro tekniği ile odaklanmanıza yardımcı olan yerleşik bir zamanlayıcıya sahiptir.

### Web Arayüzü
Tarayıcınızdan `http://localhost:5173` adresine giderek **Focus Timer** sekmesini kullanabilirsiniz. Burada görsel bir sayaç ve ilerleme durumu göreceksiniz.

### CLI Komutları

#### Oturum Başlatma
```bash
# Çalışma oturumu (25 dk) başlat
./bin/deepflow pomodoro start work

# Kısa mola (5 dk) başlat
./bin/deepflow pomodoro start short

# Uzun mola (15 dk) başlat
./bin/deepflow pomodoro start long
```

#### Durum Kontrolü
Kalan süreyi ve mevcut durumu görmek için:
```bash
./bin/deepflow pomodoro status
```

#### Durdurma
Aktif zamanlayıcıyı durdurmak için:
```bash
./bin/deepflow pomodoro stop
```

---

## 📊 İstatistikler ve Takip

DeepFlow, arka planda hangi uygulamada ne kadar vakit geçirdiğinizi takip eder.

### Web Arayüzü (Dashboard)
Tarayıcınızdan `http://localhost:5173` adresine giderek günlük verimlilik özetinizi, grafiklerle detaylı analizleri ve en çok kullanılan uygulamaları görebilirsiniz. (Opsiyonel)

### CLI Raporu
Bugünün verimlilik raporunu terminalden görmek için:
```bash
./bin/deepflow stats
```
Çıktı örneği:
```text
Stats for 2026-02-06

Total Time: 4h 12m
Productive: 3h 05m (73.4%)
Distracted: 45m (17.8%)
Neutral:    22m (8.8%)

Top Apps:
- VS Code       2h 45m
- Google Chrome 1h 10m
- iTerm2        17m
```

---

## ⚠️ Önemli Notlar

*   **Sudo Yetkisi:** Site engelleme özelliğinin çalışması için `deepflowd` kesinlikle `sudo` ile başlatılmalıdır.
*   **Tarayıcı Önbelleği:** Bir siteyi engelledikten veya engeli kaldırdıktan sonra etkisini görmek için tarayıcınızı tamamen kapatıp açmanız veya gizli sekmede denemeniz gerekebilir (DNS/Socket önbelleği nedeniyle).
*   **Veri Gizliliği:** Tüm verileriniz yerel olarak `~/Library/Application Support/DeepFlow/deepflow.db` dosyasında saklanır. Dışarıya veri gönderilmez.
