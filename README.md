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

Les codes de confirmation ne sont pas envoyés par email : ils s'affichent dans le terminal du serveur. Un code est valable 15 minutes et 5 essais ; pour un compte non confirmé, se connecter après ce délai envoie un nouveau code.

Pour lancer la base et le serveur ensemble avec Docker :

```bash
docker compose --profile full up --build
```

## Lancer l'application client

Avec le serveur démarré, dans un autre terminal :

```bash
go run ./cmd/client
```

On peut créer un compte, chercher des produits, remplir son panier, payer et suivre ses commandes. Un même produit peut être ajouté jusqu'à 999 fois. Pour le paiement, la carte de test `4242 4242 4242 4242` fonctionne avec une date d'expiration future et n'importe quel CVC à 3 chiffres.

### Payer avec Stripe

Sans configuration, le paiement est simulé. Pour payer avec Stripe en mode test, donnez une clé secrète de test (`sk_test_...`) avant de lancer le serveur :

```bash
export STRIPE_SECRET_KEY=sk_test_...
go run ./cmd/server
```

Aucun argent n'est débité. Les paiements apparaissent dans le tableau de bord Stripe. Cartes de test :

- `4242 4242 4242 4242` (Visa) et `5555 5555 5555 4444` (Mastercard) : paiement accepté
- `4000 0000 0000 0002` : carte refusée
- `4000 0000 0000 9995` : solde insuffisant

## Lancer l'application admin

Avec le serveur démarré, dans un autre terminal :

```bash
go run ./cmd/admin
```

Connectez-vous avec le compte admin. L'administrateur gère les commandes (changer le statut, en créer une pour un client), les utilisateurs et les produits. À l'ajout d'un produit, la catégorie se choisit dans une liste.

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

## Version en ligne

La boutique tourne aussi sur un serveur Azure. Pas besoin d'installer quoi que ce soit, il suffit d'un terminal.

Pour ouvrir l'application client :

```bash
ssh client@naturaessence.chailas.dev
```

Pour ouvrir l'application admin :

```bash
ssh admin@naturaessence.chailas.dev
```

Comme en local, répondez `yes` à la première connexion et tapez ce que vous voulez si un mot de passe SSH est demandé.

### Mettre en ligne sur un serveur

Sur un serveur Linux avec Docker, copiez le projet puis créez le fichier `.env` à partir de l'exemple, avec vos propres mots de passe :

```bash
cp .env.example .env
```

Puis lancez la base, le serveur et l'accès SSH :

```bash
docker compose -f compose.vps.yaml up -d --build
```

L'application répond sur le port 22, le port SSH par défaut : pas besoin d'ajouter `-p`. L'accès d'administration du serveur passe donc par un autre port. La base de données et le serveur HTTP restent accessibles uniquement à l'intérieur du serveur.

## Contenu du projet

- `cmd/server` : le serveur HTTP à lancer
- `cmd/client` : l'application client
- `cmd/admin` : l'application admin
- `cmd/ssh` : l'accès par SSH
- `internal/model` : les produits, paniers, commandes et utilisateurs
- `internal/ref` : les références comme `PDT-7D2K8N` et les codes de confirmation
- `internal/auth` : les mots de passe et les sessions
- `internal/store` : les requêtes vers PostgreSQL
- `internal/paiement` : la vérification des cartes et le paiement (Stripe ou simulé)
- `internal/api` : les données échangées avec le serveur
- `internal/server` : le serveur HTTP
- `internal/apiclient` : les appels au serveur depuis les applications
- `internal/tui/ui` : les éléments d'interface communs (styles, menu, tableaux, formulaires)
- `internal/tui/client` : les écrans de l'application client
- `internal/tui/admin` : les écrans de l'application admin
