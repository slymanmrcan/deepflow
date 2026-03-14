# 🌊 DeepFlow

DeepFlow, **Go** ile yazılmış, CLI + daemon tabanlı çok platformlu bir üretkenlik aracıdır. macOS'ta tam özellik seti hedeflenir; Windows ve Linux'ta çekirdek özellikler çalışır, OS-özel entegrasyonlar kademeli tamamlanır.

## ✨ Özellikler

*   **🛡️ Site Engelleme:** Hosts dosyasını yöneterek dikkat dağıtıcı siteleri (Instagram, Twitter, YouTube vb.) sistem seviyesinde engeller.
*   **🍅 Focus Timer:** Pomodoro tekniği ile odaklanma sürelerinizi yönetin ve molalarınızı planlayın.
*   **🖥️ Web Arayüzü:** Tüm istatistikleri ve ayarları modern bir web panelinden yönetin (React + Vite + Tailwind).
*   **📊 Aktivite Takibi:** Hangi uygulamada ne kadar vakit geçirdiğinizi otomatik olarak kaydeder. (macOS öncelikli)
*   **📈 Verimlilik Analizi:** Uygulamaları *Productive*, *Distracted* veya *Neutral* olarak kategorize eder ve günlük rapor sunar.
*   **🎨 Renkli CLI:** Terminal komutları emoji ve renklerle zenginleştirilmiş, kullanıcı dostu.
*   **🔓 Akıllı Bypass:** Acil durumlar için engelli sitelere süreli (örn: 10 dk) erişim izni.
*   **🔒 Gizlilik Odaklı:** Tüm veriler yerel veritabanında (`SQLite`) saklanır, hiçbir sunucuya gönderilmez.

## 🛠️ Teknoloji Yığını

*   **Dil:** Go (Golang) 1.21+
*   **Frontend:** React, TypeScript, Tailwind CSS, Vite, Recharts
*   **CLI:** [Cobra](https://github.com/spf13/cobra)
*   **Daemon & API:** [Fiber v2](https://github.com/gofiber/fiber)
*   **Veritabanı:** [GORM](https://gorm.io/) & SQLite
*   **Sistem:** Çok platform (macOS öncelikli AppleScript / osascript entegrasyonu)

## 🚀 Hızlı Başlangıç

Detaylı kullanım talimatları için lütfen **[QUICKSTART.md](QUICKSTART.md)** ve **[KULLANIM.md](KULLANIM.md)** dosyalarını inceleyin.

### Kurulum

```bash
# Tek komutla local başlat
make up

# Daemon'ı başlat (sudo gerekli)
make up-root

# Hosts'taki DeepFlow bloklarını temizle
make unblock-hosts

# Web arayüzünü aç
# Tarayıcıda http://localhost:9876 adresini aç
```

### Temel Komutlar

```bash
# Site engelle
./bin/deepflow block add instagram.com

# Pomodoro Başlat (25 dk çalışma)
./bin/deepflow pomodoro start work

# İstatistikleri gör
./bin/deepflow stats

# Engeli 15 dakikalığına kaldır
./bin/deepflow block bypass instagram.com --duration 15
```

## 📂 Dokümantasyon

Proje yapısı ve teknik detaylar için `docs/` klasörüne göz atabilirsiniz:

*   [Mimarisi](docs/specs/architecture.md)
*   [Veritabanı Şeması](docs/specs/database.md)
*   [API Dokümantasyonu](docs/specs/api.md)
*   [CLI Komutları](docs/specs/cli.md)

## 🤝 Katkıda Bulunma

Bu proje modüler bir yapıda tasarlanmıştır ve AI Agent'lar (veya insanlar) tarafından kolayca geliştirilebilir. Yeni bir özellik eklemek için `AGENTS.md` dosyasındaki yönergeleri takip edebilirsiniz.

## 📄 Lisans

MIT License
