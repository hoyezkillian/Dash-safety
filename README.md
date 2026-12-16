# Dash-safety

Un dashboard sur la cybersécurité de ton réseau, de ta machine et bien plus.
Tout-en-un et auto-hébergé : sécurité, gestion de serveur (Home Manager), Twitch (Stream Manager) et jeux Steam (Gaming Tracker).

**Démo en ligne (données fictives) : [hoyezkillian.github.io/Dash-safety](https://hoyezkillian.github.io/Dash-safety/)**

![Vue d'ensemble personnalisable : score de sécurité, espace disque, alertes et choses à traiter](web/public/captures/overview.jpg)

| Sécurité | Home Manager |
|---|---|
| ![Page Sécurité : score de risque, force brute, ports exposés](web/public/captures/security.jpg) | ![Page Home Manager : processeur, mémoire et réseau en direct](web/public/captures/home.jpg) |

| Mode Live | Gaming Tracker |
|---|---|
| ![Mode Live : OBS, programmes gourmands, titre et catégorie du live](web/public/captures/live.jpg) | ![Gaming Tracker : sessions de jeu avec FPS, CPU et GPU](web/public/captures/gaming.jpg) |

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

Les autres modules :

- **Vue d'ensemble personnalisable** : le bouton *Personnaliser* permet de choisir ses widgets (guide « Par où commencer », brief, machines, score de sécurité, espace disque, alertes, à traiter, stream, semaine de jeu, sauvegardes, raccourcis), de les ranger et de les mettre en demi ou pleine largeur. Le choix reste dans le navigateur.
- **Réglages** : page *Réglages* en bas du menu pour choisir le thème, la taille des icônes (20, 16 ou 12 px), un texte plus grand, et couper les explications du menu, les animations ou les décors ASCII.
- **Brief du matin** : chaque jour à l'heure choisie, un résumé de tous les modules en tête de l'accueil (sécurité, disques, sauvegardes, lives prévus, dernières parties), rédigé par l'IA si elle est réglée, et envoyé sur Discord si tu veux.
- **Stream Manager** : ta chaîne Twitch (statistiques, rediffusions, planning, idées). Connecte ton compte Twitch pour changer le titre et la catégorie depuis l'outil.
- **Mode Live** (page Stream) : avant le live, vérifie OBS, propose de fermer les programmes gourmands et annonce le live sur Discord ; pendant, suit le live toutes les 5 s ; après, écrit un rapport. Dans OBS, active *Outils > Paramètres du serveur WebSocket* et colle le mot de passe dans les réglages du Mode Live.
- **Gaming Tracker** : bibliothèque Steam, objectifs, notes et tutos écrits par l'IA. Les parties sont détectées toutes seules, avec CPU, RAM, GPU et FPS (les FPS exigent le mode administrateur ; l'outil PresentMon est téléchargé depuis sa page officielle et vérifié par son empreinte).
- **IA** : réglée sur « Automatique » par défaut. Si [Ollama](https://ollama.com) est installé, Dash-safety le trouve et choisit le meilleur modèle ; sinon un bouton télécharge `qwen2.5:7b`. Claude (clé API Anthropic) ou un serveur compatible OpenAI restent possibles.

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
