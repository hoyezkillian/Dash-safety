# Dash-safety

Un dashboard sur la cybersécurité de ton réseau, de ta machine et bien plus.
Tout-en-un et auto-hébergé : sécurité, gestion de serveur (Home Manager), Twitch (Stream Manager) et jeux Steam (Gaming Tracker).

**Démo en ligne (données fictives) : [hoyezkillian.github.io/Dash-safety](https://hoyezkillian.github.io/Dash-safety/)**

![Vue d'ensemble : machines, alertes récentes et points à vérifier](web/public/captures/overview.jpg)

| Sécurité | Home Manager |
|---|---|
| ![Page Sécurité : score de risque, force brute, ports exposés](web/public/captures/security.jpg) | ![Page Home Manager : processeur, mémoire et réseau en direct](web/public/captures/home.jpg) |

## Utiliser Dash-safety (sans rien installer)

1. Va sur la page [**Releases**](https://github.com/hoyezkillian/Dash-safety/releases/latest).
2. Télécharge le fichier de ton système (Windows : `Dash-safety.exe`).
3. Double-clique dessus : une petite fenêtre te demande comment l'ouvrir.
   - **Application** : le dashboard s'ouvre dans sa propre fenêtre, comme un logiciel (avec ton navigateur par défaut s'il s'agit de Chrome, Edge ou Brave, dans un profil à part, sans ton compte).
   - **Navigateur** : il s'ouvre dans un onglet de ton navigateur habituel.
4. Option, avec Chrome ou Edge : « Installer l'appli » en bas du menu en fait une appli installée, avec son icône dans la barre des tâches et une barre de titre Windows dessinée aux couleurs de l'outil.

Dash-safety tourne ensuite en arrière-plan, sans fenêtre noire : son icône (un bouclier « DS ») apparaît près de l'horloge Windows. Clic dessus pour rouvrir le dashboard, clic droit > Quitter pour l'arrêter. Windows peut afficher « Windows a protégé votre ordinateur » la première fois (le fichier n'est pas signé) : clique sur *Informations complémentaires* puis *Exécuter quand même*.

Démo en ligne (données fictives) : https://hoyezkillian.github.io/Dash-safety/

Ce que fait le module Sécurité :

- connexions, ports ouverts, pare-feu, antivirus, services importants et journal de sécurité (Windows et Linux) ;
- détection des attaques : échecs de connexion par adresse, force brute, connexions suspectes, nouveaux ports, avec un **score de risque** sur 100 ;
- **historique** des événements sur 90 jours (fichier `history.db` sur ta machine) ;
- **alertes Discord** : colle l'adresse d'un webhook de ton salon dans la carte « Alertes Discord » de la page Sécurité, puis clique sur *Tester* ;
- sous Windows, le bouton **Relancer en admin** débloque le journal de sécurité (Windows te demande de confirmer).

Le Home Manager fait de vraies sauvegardes : un dossier copié en `.zip`, à la main ou toutes les N heures, en gardant les dernières copies.

**Mises à jour** : quand une nouvelle version sort, un bouton « Mettre à jour » apparaît en bas du menu. Dash-safety la télécharge depuis la page Releases, vérifie son empreinte SHA-256, remplace le `.exe` et redémarre tout seul, même lancé en administrateur. Sur le téléphone, le dashboard s'installe comme une appli (menu du navigateur › « Ajouter à l'écran d'accueil »).

## Sur un serveur Linux

Pour surveiller un serveur ou un homelab en continu (service systemd, accès par tunnel SSH) :
[docs/relier-un-serveur.md](docs/relier-un-serveur.md), avec le script [scripts/install-linux.sh](scripts/install-linux.sh).
Pour l'ouvrir depuis ton téléphone, en HTTPS et avec un mot de passe (Tailscale Serve, ou Caddy dans Docker) :
[docs/acces-a-distance.md](docs/acces-a-distance.md).

## Développer

| Dossier | Contenu |
|---|---|
| [`web/`](web/) | L'interface (React + TypeScript). Voir [web/README.md](web/README.md). |
| [`agent/`](agent/) | L'agent Go : mesure la machine, expose l'API et sert l'interface. Voir [agent/README.md](agent/README.md). |
| `scripts/build.sh` | Construit l'interface, l'embarque dans l'agent et produit les binaires dans `dist/`. |

Publier une nouvelle version : sur GitHub, *Actions > Release > Run workflow* avec le numéro (ex. `v0.2.0`), ou `git tag v0.2.0 && git push origin v0.2.0`. La CI construit et publie les binaires.
