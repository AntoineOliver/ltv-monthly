### LTV-Monthly – README

**Description**

Ce projet calcule la **LTV (Lifetime Value) moyenne par cohorte** sur une période définie.
Les fonctionnalités principales :

* Connexion à une base MySQL (DSN en variable d’environnement ou en paramètre).
* Chargement des premières commandes par client.
* Construction des cohortes mensuelles (`startMonth` → `endMonth`).
* Chargement des événements et des prix.
* Calcul de la revenue par client et de la LTV par cohorte.
* Logs détaillés avec horodatage et classification (INFO, WARNING, ERROR).
* Affichage d’une barre de progression pour le traitement des données.
* Possibilité de **comparer deux bases (B1 vs B2)** et d’exporter les événements manquants pour synchronisation.

### Build & Run

#### 1. Exécution de l’outil principal LTV

Depuis la racine du projet `ltv-monthly` :

```bash
go run ./cmd/ltv-monthly --dsn "amine:TestQuantic3009`&@tcp(51.159.207.196:29850)/amine_test02" --start_month 012025 --end_month 082025 --debug
```

* `--dsn` : Data Source Name MySQL (`user:pwd@tcp(host:port)/dbname`)
* `--start_month` et `--end_month` : période des cohortes (format MMYYYY)
* `--debug` : mode verbose avec logs détaillés

Cette commande génère la LTV moyenne par cohorte et affiche le résultat dans la console.

---

#### 2. Comparaison B1 / B2

Depuis la racine du projet :

```bash
go run ./cmd/compare
```

**But :** comparer les événements entre deux bases pour identifier les lignes manquantes ou divergentes.

**Affiche exemple :**

```
B1 rows: 13856
B2 rows: 13858
Rows missing in B2: 1
=== Events missing in B2 ===
CustomerID: 883847, ContentID: 28038, Quantity: 1, EventDate: 2025-08-31 13:20:12
```

* Permet de vérifier la **cohérence des données** avant d’effectuer une possible synchronisation.
* Les événements manquants sont listés à l’écran et peuvent être exportés via `sync`.

---

#### 3. Synchronisation / Export des événements manquants

Depuis la racine du projet :

```bash
go run ./cmd/sync
```

**But :** exporter tous les événements détectés comme manquants dans B2 pour permettre une correction ou synchronisation manuelle.

**Affiche exemple :**

```
2025/11/24 17:10:10 B1 rows: 2312
2025/11/24 17:10:10 B2 rows: 2314
2025/11/24 17:10:10 Rows missing in B2: 7
2025/11/24 17:10:10 Fichiers générés : missing_events.sql, missing_events.csv, missing_events_review.json
2025/11/24 17:10:10 Aucune modification n’a été faite en base.
```

**Fichiers générés et leur rôle :**

- `missing_events_review.json` : Audit et revue détaillée des événements manquants
- `missing_events.csv` : Analyse rapide et reporting
- `missing_events.sql` : Script SQL prêt à exécuter pour corriger B2

* Permet de **reconstituer exactement les événements manquants** dans B2 sans risque de modifier B1.
* Aucun changement automatique n’est fait en base par défaut, c’est un export.

### Tableaux de sortie

* Tableau obtenu pour des cohortes de 01/2025 à 08/2025 :

**1. B1**

```
month_year ; ltv_avg_gross_on_period
01/2025 ; 526.694751243780729055
02/2025 ; 399.766015228426169870
03/2025 ; 487.651447368421031570
04/2025 ; 447.372331887201085010
05/2025 ; 350.618421875000308319
06/2025 ; 357.896057201225630706
07/2025 ; 293.333362318840784155
08/2025 ; 287.890529247910990307
```

**2. B2**

```
month_year ; ltv_avg_gross_on_period
01/2025 ; 524.390771144278232896
02/2025 ; 402.116776649746213934
03/2025 ; 487.521184210525916569
04/2025 ; 448.858015184381372364
05/2025 ; 348.825750000000198270
06/2025 ; 358.909795709908053141
07/2025 ; 288.710637681159937529
08/2025 ; 289.685793871866394511
```


### Notes d’analyse

**Écarts détectés :**

* 1 événement manquant dans B2 lors de la comparaison initiale.
* 7 événements manquants lors du `sync`.

**Raison possible :**

* Données récemment modifiées sur B1 (modifications après la date du snapshot).
