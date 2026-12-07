# Dash-safety

Un dashboard sur la cybersécurité de ton réseau, de ta machine et bien plus.

Tout-en-un et auto-hébergé : sécurité, gestion de serveur (Home Manager), et bientôt Twitch et gaming.

> 🚧 Étape 2 : l'agent Go lit le CPU, la RAM et les disques de ta machine. Services, événements de sécurité et sauvegardes sont encore fictifs.
>
> Démo en ligne (données fictives) : https://hoyezkillian.github.io/Dash-safety/

## Contenu du dépôt

| Dossier | Contenu |
|---|---|
| [`web/`](web/) | L'interface (React + TypeScript). Voir [web/README.md](web/README.md) pour la lancer. |
| [`agent/`](agent/) | L'agent Go qui mesure la machine et expose l'API. Voir [agent/README.md](agent/README.md). |

## Démarrage rapide

```bash
cd web
npm install
npm run dev
```

Puis ouvre http://localhost:5173.
