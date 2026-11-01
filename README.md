# Boutique NaturaEssence

Une boutique de produits naturels qui s'utilise depuis le terminal, écrite en Go.

Projet réalisé par Chaimaa Faris et Farid Gouirah.

## Installation

Pour lancer le projet, vous devez avoir installé Go (version 1.27 ou supérieure) et Docker.

Démarrer la base de données :

```bash
docker compose up -d db
```

La base PostgreSQL utilise le port 5434.

Lancer les tests :

```bash
go test ./...
```

## Lancer le serveur

Une fois la base de données démarrée :

```bash
go run ./cmd/server
```

Le serveur tourne sur le port 8080. Au premier lancement, il crée un compte admin (`admin@naturaessence.local` / `admin123`) et quelques produits.

Les codes de confirmation ne sont pas envoyés par email : ils s'affichent dans le terminal du serveur.

Pour lancer la base et le serveur ensemble avec Docker :

```bash
docker compose --profile full up --build
```

## Lancer l'application client

Avec le serveur démarré, dans un autre terminal :

```bash
go run ./cmd/client
```

On peut créer un compte, chercher des produits, remplir son panier, payer et suivre ses commandes. Pour le paiement, la carte de test `4242 4242 4242 4242` fonctionne avec une date d'expiration future et n'importe quel CVC à 3 chiffres.

## Lancer l'application admin

Avec le serveur démarré, dans un autre terminal :

```bash
go run ./cmd/admin
```

Connectez-vous avec le compte admin. L'administrateur gère les commandes (changer le statut, en créer une pour un client), les utilisateurs et les produits.

## Accès par SSH

Avec le serveur démarré, dans un autre terminal :

```bash
go run ./cmd/ssh
```

Pour ouvrir l'application client :

```bash
ssh -p 2222 client@localhost
```

Pour ouvrir l'application admin :

```bash
ssh -p 2222 admin@localhost
```

À la première connexion, répondez `yes`. Si un mot de passe est demandé, tapez ce que vous voulez : on se connecte ensuite dans l'application.

## Contenu du projet

- `cmd/server` : le serveur HTTP à lancer
- `cmd/client` : l'application client
- `cmd/admin` : l'application admin
- `cmd/ssh` : l'accès par SSH
- `internal/model` : les produits, paniers, commandes et utilisateurs
- `internal/ref` : les références comme `PDT-7D2K8N` et les codes de confirmation
- `internal/auth` : les mots de passe et les sessions
- `internal/store` : les requêtes vers PostgreSQL
- `internal/paiement` : la vérification des cartes bancaires
- `internal/api` : les données échangées avec le serveur
- `internal/server` : le serveur HTTP
- `internal/apiclient` : les appels au serveur depuis les applications
- `internal/tui/ui` : les éléments d'interface communs (styles, menu, tableaux, formulaires)
- `internal/tui/client` : les écrans de l'application client
- `internal/tui/admin` : les écrans de l'application admin
