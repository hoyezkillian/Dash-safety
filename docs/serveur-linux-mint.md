# Transformer le vieux portable Acer en serveur (Linux Mint Xfce)

Étape 3 de la feuille de route. À la fin, l'Acer tourne capot fermé, branché en Ethernet,
et tu l'administres depuis ton PC Windows : en SSH (terminal), avec Cockpit (interface web)
et avec Dash-safety.

**La machine** : Acer, Celeron N3350 (2 cœurs), 4 Go de RAM, eMMC 32 Go, Ethernet Realtek.
**Le système** : [Linux Mint 22.3 « Zena » édition Xfce](https://linuxmint.com/download.php),
basé sur Ubuntu 24.04, mis à jour jusqu'en 2029. Xfce est le bureau le plus léger des trois
proposés : c'est le bon choix pour 4 Go de RAM.

> Pourquoi pas Mint 23/27 ? La prochaine grande version est annoncée pour Noël 2026.
> Pour un serveur, on prend la version stable déjà sortie.

Temps total : environ 2 h, dont beaucoup d'attente.

---

## [00] Ce qu'il te faut

- Une **clé USB de 4 Go ou plus** (elle sera entièrement effacée).
- Un **câble Ethernet** entre l'Acer et ta box.
- Le **chargeur** de l'Acer branché pendant toute l'installation.
- Ton PC Windows pour préparer la clé.

## [01] Sauvegarder l'Acer ── avant tout

L'installation **efface tout Windows** et tous les fichiers de l'Acer. Il n'y a pas de retour arrière.

1. Sur l'Acer, copie sur une clé USB, un disque externe ou OneDrive ce que tu veux garder :
   `Documents`, `Bureau`, `Images`, `Téléchargements`, et les mots de passe enregistrés dans le navigateur.
2. Si une clé de licence Windows t'importe, elle est en général gravée dans la carte mère :
   elle se réactivera toute seule si un jour tu remets Windows.

## [02] Préparer la clé USB (sur ton PC Windows)

1. Télécharge l'ISO **Linux Mint 22.3 Xfce** (environ 3 Go) sur https://linuxmint.com/download.php
   (choisis un miroir en France).
2. Télécharge **Rufus** (version portable) sur https://rufus.ie.
3. Branche la clé, lance Rufus :
   - *Périphérique* : ta clé (vérifie bien la lettre et la taille !)
   - *Type de démarrage* : **Sélection** → l'ISO de Mint
   - *Schéma de partition* : **GPT** ; *Système de destination* : **UEFI**
   - **Démarrer**. Si Rufus demande le mode d'écriture, choisis **mode Image ISO** ;
     si la clé ne démarre pas ensuite, refais-la en **mode Image DD**.

> **Notion : ISO.** C'est l'image exacte d'un disque d'installation, dans un seul fichier.
> Rufus la recopie sur la clé et la rend « démarrable ».

## [03] Démarrer l'Acer sur la clé

Sur les portables Acer, le menu de démarrage (F12) est souvent désactivé par défaut.

1. Acer éteint, clé branchée. Allume et tape **F2** en boucle → tu arrives dans le **BIOS**.
2. Onglet **Main** : mets **F12 Boot Menu** sur **Enabled**.
3. Onglet **Boot** : si tu vois **Secure Boot**, laisse-le activé pour l'instant (Mint le gère).
4. **F10** pour enregistrer et redémarrer, puis tape **F12** en boucle → choisis ta clé USB.
5. Dans le menu de Mint, choisis **Start Linux Mint**. Tu arrives sur un bureau d'essai :
   rien n'est encore installé.

**Si la clé n'apparaît pas** : dans le BIOS, onglet *Boot*, désactive *Secure Boot*
(il faut parfois d'abord définir un *Supervisor Password* dans l'onglet *Security*,
qu'on peut retirer ensuite), puis réessaie.

Profite du bureau d'essai pour vérifier : réseau Ethernet connecté (icône en bas à droite),
son, écran. Si tout marche ici, tout marchera une fois installé.

## [04] Installer Linux Mint ── ça efface Windows

Double-clique sur **Install Linux Mint** sur le bureau d'essai.

| Écran | Quoi choisir |
|---|---|
| Langue | Français |
| Clavier | French (ou French – AZERTY) ; teste dans la zone de saisie |
| Codecs multimédia | Inutile pour un serveur, tu peux décocher |
| Type d'installation | **Effacer le disque et installer Linux Mint** (pas de chiffrement, pas de LVM) |
| Fuseau | Paris |
| Compte | Ton nom, nom de l'ordinateur : **`acer-serveur`**, nom d'utilisateur court en minuscules (ex. `killian`), **mot de passe solide** |

Le mot de passe compte vraiment : c'est lui qui protégera l'accès SSH et Cockpit.

À la fin : **Redémarrer**, retire la clé quand on te le demande.

> 32 Go suffisent : Mint en occupe environ 10, Docker et quelques conteneurs une dizaine de plus.

## [05] Premiers réglages (sur l'Acer, avec écran et clavier)

Ouvre un **terminal** (menu en bas à gauche → Terminal). Chaque commande commençant par
`sudo` te demande ton mot de passe : c'est normal, rien ne s'affiche quand tu le tapes.

> **Notion : sudo.** « Exécuter en tant qu'administrateur (root) ». L'équivalent du
> « Exécuter en tant qu'administrateur » de Windows, mais commande par commande.
> **apt** est le gestionnaire de paquets : il installe et met à jour les logiciels.

### Mettre à jour le système

```bash
sudo apt update && sudo apt full-upgrade -y
```

`update` récupère la liste des nouvelles versions, `full-upgrade` les installe.

### Ne jamais se mettre en veille, même capot fermé

1. Menu → **Paramètres → Gestionnaire d'alimentation** :
   - onglet *Général* : « Lorsque l'écran est rabattu » → **Éteindre l'écran** (sur secteur ET sur batterie)
   - onglet *Système* : mise en veille du système → **Jamais**
   - onglet *Écran* : tu peux éteindre l'écran après 5 min, ça ne gêne pas.
2. Puis, pour que ce soit vrai même quand personne n'est connecté :

```bash
sudo mkdir -p /etc/systemd/logind.conf.d
printf '[Login]\nHandleLidSwitch=ignore\nHandleLidSwitchExternalPower=ignore\nHandleLidSwitchDocked=ignore\n' \
  | sudo tee /etc/systemd/logind.conf.d/capot.conf
sudo systemctl mask sleep.target suspend.target hibernate.target hybrid-sleep.target
```

La première partie dit à **systemd** (le chef d'orchestre qui démarre tous les services)
d'ignorer la fermeture du capot ; `mask` interdit complètement la veille.
Ça s'applique au prochain redémarrage.

> **La batterie** : un portable qui reste branché en permanence use sa batterie.
> Ce n'est pas grave (elle sert d'onduleur en cas de coupure), mais surveille qu'elle ne gonfle pas.

## [06] Une adresse IP fixe

Ton PC doit toujours retrouver le serveur à la même adresse.

1. Note l'adresse actuelle et celle de ta box :

```bash
ip -4 addr show | grep inet      # ton IP, ex. 192.168.1.23/24
ip route | grep default          # ta box, ex. "default via 192.168.1.254"
```

2. **Méthode conseillée : dans ta box.** Dans l'interface de ta box (souvent http://192.168.1.254
   ou http://192.168.1.1), section *DHCP* ou *Réseau*, crée un **bail statique** : la box donnera
   toujours la même IP à l'Acer. Avantage : rien à changer sur Linux.
3. **Sinon, sur l'Acer** : icône réseau → *Modifier les connexions* → *Connexion filaire* →
   onglet *Paramètres IPv4* → Méthode **Manuelle** → Ajouter : adresse `192.168.1.50`,
   masque `24`, passerelle = l'adresse de ta box, DNS = l'adresse de ta box.
   Choisis une adresse hors de la plage que la box distribue (souvent `.50` est libre, vérifie).

Dans la suite, **`192.168.1.50`** désigne l'IP de ton serveur : remplace-la par la tienne.

## [07] SSH : piloter l'Acer depuis ton PC

> **Notion : SSH.** Un terminal à distance, chiffré. Tu tapes les commandes sur ton PC,
> elles s'exécutent sur l'Acer. Windows 11 a déjà le client `ssh` dans PowerShell.

Sur l'Acer :

```bash
sudo apt install -y openssh-server
sudo systemctl enable --now ssh
```

Sur ton PC Windows, dans PowerShell :

```powershell
ssh killian@192.168.1.50
```

Réponds `yes` la première fois (tu valides l'empreinte du serveur), puis ton mot de passe.
Tu es sur l'Acer. `exit` pour revenir.

### Se connecter par clé plutôt que par mot de passe (recommandé)

Une clé SSH est une paire de fichiers : la clé privée reste sur ton PC, la publique va sur le serveur.
Impossible à deviner, contrairement à un mot de passe. Sur ton PC :

```powershell
ssh-keygen -t ed25519            # Entrée 3 fois (ou mets une phrase de passe)
type $env:USERPROFILE\.ssh\id_ed25519.pub | ssh killian@192.168.1.50 "mkdir -p ~/.ssh && cat >> ~/.ssh/authorized_keys && chmod 600 ~/.ssh/authorized_keys"
ssh killian@192.168.1.50         # ne demande plus le mot de passe
```

Une fois que ça marche, interdis les mots de passe en SSH (sur l'Acer) :

```bash
printf 'PasswordAuthentication no\nPermitRootLogin no\n' | sudo tee /etc/ssh/sshd_config.d/10-cles.conf
sudo systemctl restart ssh
```

Garde une session SSH ouverte pendant que tu testes une nouvelle connexion dans une autre fenêtre :
si tu t'es trompé, tu peux encore corriger.

### Pare-feu

> **Notion : ufw.** Le pare-feu simple de Mint. On ferme tout ce qui entre, sauf SSH et Cockpit,
> et seulement depuis ton réseau local.

```bash
sudo ufw default deny incoming
sudo ufw allow from 192.168.1.0/24 to any port 22 proto tcp
sudo ufw allow from 192.168.1.0/24 to any port 9090 proto tcp
sudo ufw enable
sudo ufw status
```

(Adapte `192.168.1.0/24` si ton réseau est en `192.168.0.x`.)

## [08] Cockpit : l'administration dans le navigateur

Cockpit montre CPU, RAM, disque, services, journaux, et a un terminal intégré.

```bash
sudo apt install -y cockpit
sudo systemctl enable --now cockpit.socket
```

Sur ton PC : https://192.168.1.50:9090. Le navigateur va râler sur le certificat (il est
auto-signé) : *Paramètres avancés → Continuer*. Connecte-toi avec ton compte Linux.

## [09] Docker

> **Notion : Docker.** Lance des logiciels dans des « conteneurs » isolés, chacun avec ce dont il a
> besoin. On s'en servira pour héberger Dash-safety en HTTPS et d'autres services plus tard.

```bash
sudo apt install -y docker.io docker-compose-v2
sudo usermod -aG docker $USER     # pour utiliser docker sans sudo
```

Déconnecte-toi et reconnecte-toi (ou `exit` puis `ssh` à nouveau), puis teste :

```bash
docker run --rm hello-world
```

> Être dans le groupe `docker` équivaut à être root : ne l'ajoute que pour ton compte.

## [10] L'agent Dash-safety en service

> **Notion : service systemd.** Un programme que Linux lance au démarrage et relance s'il plante,
> sans que personne ne soit connecté. L'équivalent d'un service Windows.

Sur l'Acer (en SSH c'est plus simple, tu peux copier-coller) :

```bash
curl -fsSLO https://raw.githubusercontent.com/hoyezkillian/dash-safety/main/scripts/install-linux.sh
less install-linux.sh     # lis-le (q pour quitter) : on ne lance jamais un script root sans le lire
sudo bash install-linux.sh
```

Le script télécharge la dernière version, crée un utilisateur `dash-safety` sans droits
(il peut seulement lire le journal pour voir les connexions SSH et les `sudo`) et installe le service.

Commandes utiles :

```bash
systemctl status dash-safety            # est-ce qu'il tourne ?
journalctl -u dash-safety -f            # ses messages en direct (Ctrl + C pour sortir)
sudo systemctl restart dash-safety      # le relancer
sudo bash install-linux.sh              # mettre à jour vers la dernière release
```

### Ouvrir le dashboard du serveur depuis ton PC

L'agent n'écoute **que sur l'Acer lui-même** (127.0.0.1) : personne sur le réseau ne peut le joindre
directement. Pour le voir depuis ton PC, on passe par un **tunnel SSH**. Dans PowerShell :

```powershell
ssh -N -L 8485:127.0.0.1:8484 killian@192.168.1.50
```

Laisse la fenêtre ouverte, puis ouvre **http://127.0.0.1:8485** sur ton PC : c'est le dashboard
de l'Acer. (`8485` et pas `8484`, parce que ton .exe Windows utilise déjà `8484`.)

> **Pourquoi un tunnel ?** La page du dashboard contient le jeton d'accès. Si l'agent écoutait
> sur tout le réseau, n'importe quel appareil de ta maison pourrait l'ouvrir et lire le jeton.
> Le tunnel réutilise la sécurité de SSH (ta clé) : c'est la règle « jamais d'API sans
> authentification ». L'accès direct en HTTPS avec un vrai login viendra avec Docker et le sous-domaine.

## [11] Accès depuis l'extérieur (école, 4G) avec Tailscale

> **Notion : VPN maillé.** Tailscale relie tes appareils (Acer, PC, téléphone) dans un réseau privé
> chiffré, où qu'ils soient. Rien à ouvrir sur la box, le serveur reste invisible depuis Internet.
> Gratuit pour un usage perso. On n'ouvre **jamais** le port 22 de la box vers Internet.

Sur l'Acer :

```bash
curl -fsSL https://tailscale.com/install.sh | sh
sudo tailscale up            # affiche un lien : ouvre-le et connecte-toi (compte Google, GitHub…)
sudo ufw allow in on tailscale0
```

Sur ton PC Windows (et ton téléphone si tu veux) : installe Tailscale depuis https://tailscale.com/download
et connecte-toi avec **le même compte**. Ensuite, de n'importe où :

```powershell
ssh killian@acer-serveur
ssh -N -L 8485:127.0.0.1:8484 killian@acer-serveur     # Dash-safety sur http://127.0.0.1:8485
```

Cockpit : `https://acer-serveur:9090`. Dans la console Tailscale (https://login.tailscale.com/admin),
désactive l'expiration de la clé de l'Acer (*Disable key expiry*) pour qu'il ne se déconnecte pas tous les 6 mois.

## [12] Vérifications finales

- [ ] Capot fermé, l'Acer répond toujours à `ssh` 10 minutes plus tard.
- [ ] Après `sudo reboot`, il revient tout seul : `ssh` marche, Cockpit aussi, `systemctl status dash-safety` est vert.
- [ ] `sudo ufw status` montre seulement 22 et 9090, depuis ton réseau.
- [ ] Dans Dash-safety, la page Sécurité montre le pare-feu `ufw` actif et ta connexion SSH dans le journal.

## En cas de souci

| Problème | Piste |
|---|---|
| La clé USB n'apparaît pas au F12 | Refais-la en mode DD dans Rufus, ou désactive Secure Boot |
| Écran noir après installation | Au démarrage, maintiens Maj pour afficher GRUB, puis *Advanced options* → *recovery* |
| `ssh: connect ... timed out` | Mauvaise IP, Acer en veille, ou pare-feu : `sudo ufw status` |
| `Permission denied (publickey)` | La clé n'a pas été copiée ; réactive temporairement `PasswordAuthentication yes` en local |
| Disque plein | `df -h` ; `docker system prune` ; `sudo apt autoremove --purge` ; `sudo journalctl --vacuum-size=200M` |
