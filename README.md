# Imperika

Une flotte en exil depuis des générations retourne vers son origine, la Terre. Jeu en 3D dans le
navigateur, dont le monde vit sur un serveur, même quand personne ne regarde.

**État** : un monde qui avance seul et survit aux redémarrages, douze humains et vingt-quatre robots qui vont de pièce en
pièce, la Veille qui protège l'arche en l'absence des joueurs, et une page d'observation avec l'équipage, le journal, les
interventions et un bac à sable. Le jeu en 3D montre chacun sur le pont ; un clic dit qui c'est.

## Essayer en cinq minutes

Il faut Go 1.27 et Node 22.

```sh
make setup    # télécharge les dépendances, met go.mod et go.sum à jour (à commiter)
make check    # à faire passer avant chaque commit
make demo     # http://localhost:8090, mot de passe affiché dans le terminal
```

- `/` : le jeu. L'ouvrir fait partir la Veille.
- `/admin` : l'observation. Elle ne compte pas comme une présence.
- `/_/` : l'interface de PocketBase, avec le journal et les comptes.

## Développer

```sh
make dev       # http://localhost:5173, page et serveur rechargés à chaque modification
make contract  # après un changement de type envoyé aux pages
pre-commit install
```

Sans `.env`, `make dev` tourne en mode démo. Son monde est dans `dev_data/` : supprimer ce dossier pour repartir de zéro.
Il crée aussi, à chaque démarrage, un compte pour l'interface de PocketBase, http://localhost:8090/_/ : son adresse et son mot de
passe sont ceux de `DEV_SUPERUSER`, dans le `Makefile`.

## Installer

1. `cp .env.example .env`, puis le remplir. La connexion passe par une application SaaS OIDC de Cloudflare Access, avec PKCE et
   ces URL de redirection : `https://<votre-domaine>/auth/callback` et, pour le développement,
   `http://localhost:5173/auth/callback` et `http://localhost:8090/auth/callback`.
2. `APP_VERSION=$(scripts/version.sh) docker compose up -d --build`
3. Créer le compte administrateur de PocketBase :
   `docker compose exec imperika imperika --dir /data superuser upsert vous@example.com <mot-de-passe>`

- **À sauvegarder** : le volume `imperika-data`.
- **Les technologies** : tout ce que l'arche sait fabriquer et apprendre est dans `config/technologies.yaml`, inclus dans le binaire. Pour en changer
  sans reconstruire, en monter un autre, par exemple depuis une ConfigMap, et le nommer dans `TECHNOLOGIES_FILE`. Il est lu au démarrage : une erreur
  arrête le serveur, en disant à quelle ligne. Un id déjà joué ne change jamais.
- **Les systèmes** : les étoiles où l'arche peut aller, leurs planètes, ce qu'on y collecte et leur aspect sont dans `config/systems.yaml`, de la même façon,
  avec `SYSTEMS_FILE`. Un nouveau système, ou un autre lieu dans le ciel, demande aussi son fichier d'étoiles : `node assets/sky/make.mjs`, puis reconstruire
  ([assets/sky](assets/sky/README.md)).
- `version`, dans ces deux fichiers, est leur forme et non leur contenu : on n'y touche pas en changeant une valeur.
- **Une seule instance par monde.** Dans Kubernetes : un replica, stratégie `Recreate`, un volume sur `/data`.
- Si le jeu est public, réserver `/_/` au réseau interne dans le reverse proxy.

## Structure

```
AGENTS.md            <- règles des agents de code (source unique), CLAUDE.md l'importe
main.go              <- assemblage
config/
  technologies.yaml  <- ce que l'arche sait fabriquer et apprendre : matières, recettes, technologies
  systems.yaml       <- où elle peut aller : étoiles, planètes, ce qu'on y collecte, leur aspect
internal/
  domain/            <- le monde et ses règles (sans E/S, sans horloge, sans hasard extérieur)
  application/       <- le monde vivant, le bac à sable, ce que reçoivent les pages
  infrastructure/    <- cœur, routes, PocketBase, contrat TypeScript, fichiers de config/, réglages, verrou
  architecture/      <- test qui fait respecter les couches
migrations/          <- schéma des collections
web/src/
  api/               <- liaison en direct, connexion, contract.ts (généré)
  render/            <- Three.js
  screens/           <- jeu, observation, connexion
docs/
  vision.md          <- où va le jeu, et ce qui reste à décider
  specs/             <- ce que fait le jeu aujourd'hui
  decisions/         <- ADR courts, jamais modifiés, seulement remplacés
  changes/           <- une fiche par itération en cours
```

Un ADR « proposed » s'applique, mais attend votre accord : passez-le en « accepted » ou corrigez-le.

## Boucle d'itération

1. Écrire la fiche dans `docs/changes/` : but, specs touchées, critères d'acceptation, hors
   périmètre. Dix lignes suffisent.
2. L'agent la lit et pose ses questions avant de coder.
3. Il implémente, avec des tests tirés des critères.
4. Il met à jour `docs/specs/` avec le code. Vous jouez, relisez et commitez le tout ensemble ; la
   fiche est supprimée.
5. Une décision d'architecture donne un ADR.

Pour en lancer une : « Lis AGENTS.md puis implémente la fiche de docs/changes/.
Pose tes questions avant de coder. »

## Version et livraison

`VERSION` contient majeur.mineur, chaque commit fait avancer le correctif
([ADR 0006](docs/decisions/0006-version-by-impact.md)). `develop` alimente la recette, `main` la
production ([ADR 0009](docs/decisions/0009-delivery-with-recette.md)).
