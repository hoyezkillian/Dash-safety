# Dash-safety

Un dashboard sur la cybersécurité de ton réseau, de ta machine et bien plus.

Tout-en-un et auto-hébergé : sécurité, gestion de serveur (Home Manager), et bientôt Twitch et gaming.

> 🚧 Étape 1 : l'interface tourne avec des **données fictives**. L'agent Go qui lira les vraies données arrive à l'étape 2.

## Contenu du dépôt

| Dossier | Contenu |
|---|---|
| [`web/`](web/) | L'interface (React + TypeScript). Voir [web/README.md](web/README.md) pour la lancer. |
| `agent/` | *(étape 2)* L'agent Go qui collecte les métriques et expose l'API. |

## Démarrage rapide

```bash
cd web
npm install
npm run dev
```

Puis ouvre http://localhost:5173.
