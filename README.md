# Yavuzlar-TodoV2 Projesi

V1 ile aynı kutusal ve eğlenceli tasarıma sahip, JWT kimlik doğrulamalı, Go ve PostgreSQL kullanılmış, Docker üzerinde çalışan tam teşekküllü bir To-Do uygulaması yapılmıştır.

## Teknik Mimari

Proje, birbirine entegre edilmiş üç ana bileşenden oluşur:
- **Backend:** Golang ile geliştirilmiş REST API (GORM & JWT).
- **Frontend:** Nginx ile servis edilen HTML, CSS ve JavaScript dosyaları.
- **Database:** Kalıcı verilerin tutulduğu PostgreSQL veritabanı.

## Gereksinimler

- Docker Desktop
- Docker Compose

## Kurulum ve Çalıştırma

Projenin kök dizinindeyken terminali açın ve aşağıdaki komutu çalıştırın:

```bash
docker-compose up --build
```
Konteynerler ayağa kalktıktan sonra uygulamaya tarayıcınızdan şu adresten erişebilirsiniz:
```http://localhost```
