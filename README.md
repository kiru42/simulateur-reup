# Simulateur Re-Up

[![CI](https://github.com/kiru42/simulateur-reup/actions/workflows/ci.yml/badge.svg)](https://github.com/kiru42/simulateur-reup/actions/workflows/ci.yml)
[![Licence MIT](https://img.shields.io/badge/licence-MIT-blue.svg)](LICENSE)

Simule le [programme Re-Up d'Altaroc](https://www.altaroc.pe/private-equity/re-up)
dans une holding : engager le même montant chaque année dans un nouveau
millésime de private equity, et laisser les distributions des anciens payer les
appels de fonds des nouveaux.

> Projet indépendant, sans lien avec Altaroc. Les résultats sont des
> projections, pas des promesses ni un conseil en investissement : le private
> equity présente un risque de perte en capital.

![Le simulateur : les hypothèses à gauche, la trésorerie de la holding et les graphiques à droite](docs/capture.png)

## Ce qu'il calcule

- **Le programme** : appels de fonds, distributions, effort maximal, année où il s'autofinance, valeur estimée des parts.
- **La trésorerie de la holding** : dividendes reçus, avec une date de fin si besoin, et somme qui manque au départ.
- **Le dividende que vous vous versez** : à partir d'une année choisie, ou dès que la trésorerie peut le tenir jusqu'au bout.
- **Les millésimes supplémentaires** : un de plus par an ou le maximum, en gardant la part de cash que vous fixez.
- **Un scénario moins favorable** : multiple plus bas, distributions en retard de 1 à 3 ans.

Chaque simulation a son adresse, à garder ou à partager. Avec un compte, vous
enregistrez des scénarios et les comparez.

## Lancer

Il faut Go 1.27, Node, pnpm, `make` et `openssl`.

```bash
git clone https://github.com/kiru42/simulateur-reup.git
cd simulateur-reup
make setup
make dev
```

Puis ouvrir http://127.0.0.1:8080. Le simulateur est public ; un compte sert
seulement à enregistrer des scénarios. Les données restent sur votre machine,
dans `data/`.

Avec Docker :

```bash
echo "SESSION_SECRET=$(openssl rand -hex 32)" > .env
docker compose up --build
```

## Le calcul

| Élément | Valeur par défaut | Origine |
| --- | --- | --- |
| Appels de fonds d'un millésime | 20 % par an, années 1 à 5 | Altaroc, [vidéo de présentation](https://www.altaroc.pe/en/resources/video-articles/presentation-re-up) |
| Multiple de l'engagement | 1,7 | Altaroc, même page |
| Flux nets du programme, pour 100 k€ par an | -20, -40, -60, -70, -80, -40, 0, 25, 50, puis 70 k€ | Altaroc, [illustration du Re-Up](https://www.altaroc.pe/private-equity/re-up) |
| Distributions d'un millésime, années 4 à 10 | 10, 10, 40, 40, 25, 25, 20 % | Déduit des flux ci-dessus |
| Autre multiple | change chaque distribution dans la même proportion | Hypothèse |
| Retard | décale toutes les distributions | Hypothèse |
| Dividendes de la holding | 50 000 € par an dès l'année 1, sans fin ou jusqu'à une année choisie, trésorerie vide au départ | Hypothèse |
| Dividende versé par la holding, en option | chaque année jusqu'à la fin, dès l'année choisie ou dès que la trésorerie projetée peut le tenir ; passe avant les millésimes supplémentaires | Hypothèse |
| Trésorerie à garder, en option | part du cash dans cash + valeur estimée des parts, respectée par les millésimes supplémentaires et le début automatique du dividende versé | Hypothèse |
| Millésimes supplémentaires, en option | un de plus ou le maximum, tant que la trésorerie projetée ne passe pas sous zéro jusqu'au dernier appel | Hypothèse |
| Valeur des parts | flux capitalisés au rendement annuel du millésime | Hypothèse |

Le code est dans `internal/domain/plan.go` et `simulation.go`. Un test vérifie
que les 20 flux annuels publiés par Altaroc sont retrouvés.

### Limites

- Les flux sont avant impôt, et les dividendes reçus sont supposés nets.
- La trésorerie n'est pas placée : elle ne rapporte rien.
- La holding est supposée pouvoir distribuer son cash. En réalité, seuls les bénéfices et réserves distribuables le permettent.
- Les millésimes supplémentaires comptent sur des distributions futures, qui ne sont pas garanties.
- Le calendrier d'un millésime est déduit d'une illustration, pas de données réelles.

## Développer

`make help` liste les commandes, `make check` lance toutes les vérifications.
Les consignes sont dans [AGENTS.md](AGENTS.md), l'architecture dans
[docs/architecture.md](docs/architecture.md). Créé à partir de
[go-htmx-starter](https://github.com/kiru42/go-htmx-starter).

Les corrections et les idées sont bienvenues, en
[issue](https://github.com/kiru42/simulateur-reup/issues) ou en pull request.

## Licence

[MIT](LICENSE). Altaroc et Re-Up sont des noms de leur propriétaire, cités ici
pour désigner le programme simulé.
