# Ouvrir le dashboard à distance (HTTPS + mot de passe)

Par défaut, l'agent n'écoute que sur `127.0.0.1:8484` : seule la machine elle-même peut ouvrir le dashboard. C'est voulu, car la page servie contient le jeton secret de l'API.

Pour l'ouvrir depuis ton téléphone ou un autre PC, il faut trois choses :

1. **un mot de passe** : la page ne contient alors plus le jeton, il faut se connecter ;
2. **du HTTPS** : le mot de passe et le cookie de session voyagent chiffrés ;
3. **un proxy** devant l'agent : il reçoit les visiteurs en HTTPS et transmet à `127.0.0.1:8484`.

Deux façons de faire le proxy. Choisis-en une.

| | Tailscale Serve (conseillé) | Caddy dans Docker |
|---|---|---|
| Qui peut ouvrir la page | tes appareils connectés à ton réseau Tailscale | tout Internet (protégé par le mot de passe) |
| Port à ouvrir sur la box | aucun | 80 et 443 |
| Nom de domaine | fourni : `machine.tailXXXX.ts.net` | le tien, ex. `dash.exemple.me` |
| Certificat HTTPS | automatique | automatique (Let's Encrypt) |

Tailscale est plus sûr : la page n'est même pas visible depuis Internet. Caddy sert si tu veux une vraie adresse publique.

## 1. Le mot de passe

Le plus simple : relancer le script d'installation en donnant le nom de domaine. Il ajoute les réglages au service et te demande le mot de passe (12 caractères minimum, il ne s'affiche pas quand tu tapes).

```bash
sudo DASH_ALLOWED_HOSTS=machine.tailXXXX.ts.net bash install-linux.sh
```

`DASH_ALLOWED_HOSTS` est le nom par lequel on ouvrira la page. L'agent refuse tout autre nom : c'est une protection contre le *DNS rebinding*, une attaque où un site piégé se fait passer pour ton serveur.

Pour changer le mot de passe plus tard :

```bash
sudo -u dash-safety DASH_TOKEN_FILE=/var/lib/dash-safety/token /usr/local/bin/dash-safety -set-password
sudo systemctl restart dash-safety
```

Ce que fait l'agent :

- il ne garde que l'**empreinte bcrypt** du mot de passe (`/var/lib/dash-safety/auth.json`, lisible par le service seul), jamais le mot de passe lui-même ;
- une connexion réussie donne un **cookie de session** de 12 h, illisible par JavaScript (`HttpOnly`) et jamais envoyé par un autre site (`SameSite=Strict`) ;
- après **5 mauvais mots de passe en 15 min**, l'adresse est bloquée 15 min. Chaque échec apparaît dans l'historique de la page Sécurité, et le blocage part sur Discord si les alertes sont branchées ;
- il **refuse de démarrer** s'il est joignable par le réseau sans mot de passe.

## 2a. Tailscale Serve (conseillé)

Tailscale doit déjà être installé sur le serveur et sur ton téléphone ([tailscale.com/download](https://tailscale.com/download)).

```bash
# une seule fois : autoriser les certificats HTTPS dans la console Tailscale
#   https://login.tailscale.com/admin/dns  >  HTTPS Certificates  >  Enable
sudo tailscale serve --bg --https=443 http://127.0.0.1:8484
tailscale serve status        # affiche l'adresse https://machine.tailXXXX.ts.net
```

Ouvre cette adresse sur ton téléphone (Tailscale allumé) : l'écran de connexion s'affiche.

## 2b. Caddy dans Docker (adresse publique)

Il te faut un sous-domaine qui pointe vers l'IP publique de ta box (enregistrement DNS `A`), et les ports 80 et 443 redirigés vers le serveur.

```bash
sudo DASH_ALLOWED_HOSTS=dash.exemple.me bash install-linux.sh   # si pas déjà fait
cd deploy
cp .env.example .env && nano .env     # ton domaine et ton e-mail
docker compose up -d
docker compose logs -f caddy          # attendre « certificate obtained successfully »
```

Pourquoi l'agent n'est pas lui-même dans Docker : il doit voir la vraie machine (processus, connexions, journal système, `systemctl`), ce qu'un conteneur lui cache. Docker sert ici à Caddy seul, qui n'a besoin de rien d'autre que du réseau.

Le conteneur Caddy est durci : système de fichiers en lecture seule, aucun droit Linux sauf ouvrir les ports 80 et 443, pas d'élévation de privilèges.

## Vérifier

```bash
curl -I https://dash.exemple.me/            # 200, avec Strict-Transport-Security
curl https://dash.exemple.me/api/metrics    # {"error":"unauthorized"} : bien protégé
```
