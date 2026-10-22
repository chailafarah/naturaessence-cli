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

## Contenu du projet

- `internal/model` : les produits, paniers, commandes et utilisateurs
- `internal/ref` : les références comme `PDT-7D2K8N` et les codes de confirmation
- `internal/auth` : les mots de passe et les sessions
- `internal/store` : les requêtes vers PostgreSQL

## Avancement

- [x] Modèles
- [x] Base de données
- [ ] Serveur HTTP
- [ ] Application client
- [ ] Application admin
- [ ] Accès SSH
