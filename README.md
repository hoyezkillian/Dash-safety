# Dash-safety

Un dashboard sur la cybersécurité de ton réseau, de ta machine et bien plus.
Tout-en-un et auto-hébergé : sécurité, gestion de serveur (Home Manager), et bientôt Twitch et gaming.

## Utiliser Dash-safety (sans rien installer)

1. Va sur la page [**Releases**](https://github.com/hoyezkillian/Dash-safety/releases/latest).
2. Télécharge le fichier de ton système (Windows : `dash-safety-windows-amd64.exe`).
3. Double-clique dessus : une petite fenêtre te demande comment l'ouvrir.
   - **Application** : le dashboard s'ouvre dans sa propre fenêtre, comme un logiciel.
   - **Navigateur** : il s'ouvre dans un onglet de ton navigateur habituel.

Laisse la petite fenêtre ouverte tant que tu utilises le dashboard. Windows peut afficher « Windows a protégé votre ordinateur » la première fois (le fichier n'est pas signé) : clique sur *Informations complémentaires* puis *Exécuter quand même*.

Démo en ligne (données fictives) : https://hoyezkillian.github.io/Dash-safety/

> 🚧 Pour l'instant, le CPU, la RAM, les disques et l'uptime sont réels. Services, événements de sécurité et sauvegardes sont encore fictifs (marqués « démo »).

## Sur un serveur Linux

Pour faire tourner l'agent en continu sur un serveur (service systemd, accès par tunnel SSH) :
[docs/serveur-linux-mint.md](docs/serveur-linux-mint.md), du vieux portable jusqu'au dashboard,
et le script [scripts/install-linux.sh](scripts/install-linux.sh).

## Développer

| Dossier | Contenu |
|---|---|
| [`web/`](web/) | L'interface (React + TypeScript). Voir [web/README.md](web/README.md). |
| [`agent/`](agent/) | L'agent Go : mesure la machine, expose l'API et sert l'interface. Voir [agent/README.md](agent/README.md). |
| `scripts/build.sh` | Construit l'interface, l'embarque dans l'agent et produit les binaires dans `dist/`. |

Publier une nouvelle version : sur GitHub, *Actions > Release > Run workflow* avec le numéro (ex. `v0.2.0`), ou `git tag v0.2.0 && git push origin v0.2.0`. La CI construit et publie les binaires.
