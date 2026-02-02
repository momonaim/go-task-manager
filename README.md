# Go Task Manager

Une application de gestion de tâches avec API REST, interface web et interface TUI (Bubble Tea).

## Fonctionnalités

- API RESTful pour la gestion des tâches (CRUD)
- Interface web moderne (HTML/JS/CSS)
- Interface TUI (terminal) avec Bubble Tea
- Stockage en mémoire (thread-safe)

## Structure du projet

```
go-task-manager/
├── cmd/
│   ├── server/         # Serveur HTTP (API + web)
│   │   └── main.go
│   └── tui/            # Interface TUI Bubble Tea
│       └── main.go
├── internal/
│   ├── handlers/       # Handlers HTTP et middlewares
│   ├── models/         # Modèles de données
│   └── store/          # Stockage des tâches
├── static/
│   └── templates/
│       └── index.html  # Interface web
├── go.mod
└── README.md
```

## Démarrage rapide

### Prérequis

- Go 1.22 ou supérieur

### Lancer le serveur web/API

```sh
go run cmd/server/main.go
```

Ouvrir http://localhost:8080 dans votre navigateur.

### Lancer l'interface TUI

```sh
go run cmd/tui/main.go
```

## API REST

- `GET    /tasks` : Liste toutes les tâches
- `POST   /tasks` : Crée une nouvelle tâche
- `GET    /tasks/{id}` : Détail d'une tâche
- `PUT    /tasks/{id}` : Met à jour/termine une tâche
- `DELETE /tasks/{id}` : Supprime une tâche

## Dépendances principales

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) (TUI)
- [Lipgloss](https://github.com/charmbracelet/lipgloss) (TUI)
- [Go Playground Validator](https://github.com/go-playground/validator)

## Licence

MIT
