# go-task-service

## Запуск
1. Склонировать репозиторий с помощью:
``` bash
git clone https://github.com/englandrecoil/go-task-service.git
```
2. Перейти в склонированный репозиторий:
``` bash
cd go-task-service
```
3. Собрать Docker-образ:
```bash
docker build -t task-service . 
```
4. Запустить контейнер 
```bash
docker run -p 8080:8080 task-service
```

После запуска сервис будет доступен по адресу http://localhost:8080

### Дополнительно
- Добавлен Dockerfile
- Добавлен эндпоинт PATCH /todos/{id} для обновления части информации о задаче
- Добавлен контекст с таймаутом и поддержкой отмены для всех методов хранилища и хендлеров
- Все основные кейсы покрыты unit-тестами (запуск тестов `go test -v --cover ./...`)
