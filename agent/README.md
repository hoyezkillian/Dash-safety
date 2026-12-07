# agent : le programme Go qui surveille une machine

L'agent mesure la machine où il tourne (CPU, RAM, disques, uptime) toutes les 2 secondes
et expose ces mesures en JSON. L'interface (`web/`) les affiche.

## Installer Go (une seule fois)

Windows : `winget install GoLang.Go`, puis **ferme et rouvre PowerShell**. Vérifie avec `go version`.

## Lancer l'agent

```powershell
cd agent
go run ./cmd/dash-agent
```

Au premier lancement, l'agent crée un **jeton secret** dans `agent/.dash-token` et l'affiche.
Ce fichier n'est jamais envoyé sur GitHub (il est dans `.gitignore`).

## Brancher l'interface dessus

1. Copie `web/.env.example` en `web/.env.local`.
2. Colle le jeton après `VITE_API_TOKEN=`.
3. Relance `npm run dev` dans `web/` (Vite ne relit `.env.local` qu'au démarrage).

En bas à gauche du dashboard, « Connecté à l'agent » remplace « Mode démo ».
Les cartes marquées **démo** (services, événements, sauvegardes) seront branchées aux prochaines étapes.

## Les routes de l'API

| Route | Jeton ? | Renvoie |
|---|---|---|
| `GET /api/health` | non | `{"status":"ok"}` si l'agent tourne |
| `GET /api/machines` | oui | la machine (nom, OS, IP, uptime) |
| `GET /api/metrics` | oui | CPU, RAM, disques et l'historique des 60 dernières secondes |

Le jeton s'envoie dans l'en-tête `Authorization: Bearer <jeton>`.

## Sécurité

- Par défaut l'agent n'écoute que sur `127.0.0.1` : **seul ton PC** peut le joindre.
- Toutes les routes de données exigent le jeton ; sans lui, réponse `401`.
- Seul `http://localhost:5173` (l'interface en dev) a le droit de l'appeler depuis un navigateur (CORS).

## Réglages (variables d'environnement, toutes optionnelles)

| Variable | Défaut | Rôle |
|---|---|---|
| `DASH_ADDR` | `127.0.0.1:8484` | adresse d'écoute |
| `DASH_TOKEN` | *(fichier)* | impose un jeton au lieu du fichier |
| `DASH_TOKEN_FILE` | `.dash-token` | où lire / créer le jeton |
| `DASH_ALLOWED_ORIGINS` | `http://localhost:5173` | sites autorisés, séparés par des virgules |

## Organisation du code

```
agent/
├── cmd/dash-agent/main.go     # point d'entrée : config, jeton, démarrage du serveur
└── internal/
    ├── system/                # lecture de la machine (via la librairie gopsutil)
    │   ├── collector.go       # mesure en boucle et garde la dernière mesure
    │   ├── history.go         # garde les N dernières valeurs pour les graphiques
    │   └── types.go           # forme des données (= web/src/core/types.ts)
    └── api/server.go          # routes HTTP, vérification du jeton, CORS
```

`internal/` veut dire que ces paquets ne peuvent être importés que par ce module : c'est une règle de Go.

## Tests

```powershell
go test ./...
```
