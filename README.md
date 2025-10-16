# Simple wget

Упрощенная реализация утилиты wget на Go для скачивания веб-страниц со всеми ресурсами (миррор сайта).

## Структура проекта

```azure
├── cmd
│   └── main.go
├── go.mod
├── go.sum
├── internal
│   ├── config
│   │   └── config.go
│   ├── downloader
│   │   ├── downloader.go
│   │   ├── downloader_test.go
│   │   └── task.go
│   ├── parser
│   │   ├── parser.go
│   │   └── parser_test.go
│   ├── storage
│   │   ├── storage.go
│   │   └── storage_test.go
│   └── urlresolver
│       ├── urlresolver.go
│       └── urlresolver_test.go
└── README.md
```

## Использование
```azure
// Скачать только главную страницу
./wget http://example.com

// Скачать с глубиной 1 (главная + страницы первого уровня)
./wget http://example.com 1

// Скачать с глубиной 2
./wget http://example.com 2
```

### Сборка
`make build`
### Запуск
`make run`
