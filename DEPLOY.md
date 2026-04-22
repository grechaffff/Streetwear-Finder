# Деплой и обновление сервера

## Данные сервера

| Параметр | Значение |
|----------|----------|
| IP | 193.233.202.125 |
| Пользователь | root |
| Папка проекта | /opt/streetfinder |
| Домен | streetwearfinder.su |

---

## Подключение к серверу

```bash
ssh root@193.233.202.125
```

---

## Как внести изменения

### 1. Меняешь код локально

Редактируешь файлы в `C:/Users/Rocket/StreetFinder/`

### 2. Пушишь на GitHub

```bash
git add .
git commit -m "описание что изменил"
git push
```

### 3. Деплоишь на сервер

```bash
ssh root@193.233.202.125 "bash /opt/streetfinder/deploy.sh"
```

Скрипт автоматически:
- Скачает изменения с GitHub (`git pull`)
- Пересоберёт фронтенд (`npm run build`)
- Перезапустит Go-сервер и Nginx

Занимает ~2-3 минуты.

---

## Что делает deploy.sh

```bash
git pull origin main          # скачать изменения
npm install && npm run build  # пересобрать фронтенд
docker compose up -d --build app nginx  # перезапустить контейнеры
```

---

## Полезные команды на сервере

### Статус контейнеров
```bash
cd /opt/streetfinder && docker compose ps
```

### Логи Go-сервера (в реальном времени)
```bash
cd /opt/streetfinder && docker compose logs -f app
```

### Логи Nginx
```bash
cd /opt/streetfinder && docker compose logs -f nginx
```

### Перезапустить всё
```bash
cd /opt/streetfinder && docker compose restart
```

### Перезапустить только сервер
```bash
cd /opt/streetfinder && docker compose restart app
```

### Остановить всё
```bash
cd /opt/streetfinder && docker compose down
```

### Запустить всё
```bash
cd /opt/streetfinder && docker compose up -d
```

---

## Изменение переменных окружения

Если нужно поменять токен бота, API ключ и т.д.:

```bash
ssh root@193.233.202.125
nano /opt/streetfinder/.env
```

После сохранения перезапусти сервер:

```bash
cd /opt/streetfinder && docker compose up -d --force-recreate app
```

---

## Только бэкенд изменился (без фронтенда)

```bash
ssh root@193.233.202.125 "cd /opt/streetfinder && git pull && docker compose up -d --build app"
```

---

## Только фронтенд изменился

```bash
ssh root@193.233.202.125 "cd /opt/streetfinder/web && git pull && npm install && npm run build && docker compose restart nginx"
```

---

## Настройка HTTPS (когда домен активируется)

### 1. Убедись что DNS записи добавлены
- A запись: `@` → `193.233.202.125`
- A запись: `www` → `193.233.202.125`

### 2. Установи Certbot на сервере
```bash
apt install certbot python3-certbot-nginx -y
```

### 3. Получи сертификат
```bash
certbot --nginx -d streetwearfinder.su -d www.streetwearfinder.su
```

### 4. Автообновление сертификата (уже настроено Certbot автоматически)
```bash
certbot renew --dry-run
```

---

## Проверка работы

```bash
# Health check
curl http://193.233.202.125/health

# API test
curl -X POST http://193.233.202.125/api/v1/auth/dev
```
