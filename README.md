# ecommerce-cli

Une boutique en ligne qui s'utilise depuis le terminal, écrite en Go.

Projet réalisé par Chaimaa Faris et Farid gouirah.

## Installation

Pour lancer le projet, vous devez avoir installé Go (version 1.27 ou supérieure) et Docker.

Démarrer la base de données :

```bash
docker compose up -d db
```

Lancer les tests :

```bash
go test ./...
```

## Lancer le serveur

Une fois la base de données démarrée :

```bash
go run ./cmd/server
```

Le serveur tourne sur le port 8080. Au premier lancement, il crée un compte admin (`admin@ecommerce.local` / `admin123`) et quelques produits.

Les codes de confirmation ne sont pas envoyés par email : ils s'affichent dans le terminal du serveur.

Pour lancer la base et le serveur ensemble avec Docker :

```bash
docker compose --profile full up --build
```

## Contenu du projet

- `internal/model` : les produits, paniers, commandes et utilisateurs
- `internal/ref` : les références comme `PDT-7D2K8N` et les codes de confirmation
- `internal/auth` : les mots de passe et les sessions
- `internal/store` : les requêtes vers PostgreSQL
- `internal/paiement` : la vérification des cartes bancaires
- `internal/api` : les données échangées avec le serveur
- `internal/server` : le serveur HTTP

## Avancement

- [x] Modèles
- [x] Base de données
- [x] Serveur HTTP
- [ ] Application client
- [ ] Application admin
- [ ] Accès SSH
