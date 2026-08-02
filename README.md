# facturx-go

[![Go Reference](https://pkg.go.dev/badge/github.com/surfeur5/facturx-go.svg)](https://pkg.go.dev/github.com/surfeur5/facturx-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/surfeur5/facturx-go)](https://goreportcard.com/report/github.com/surfeur5/facturx-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

Bibliothèque Go pour manipuler des factures **Factur-X** (norme franco-allemande de facturation électronique hybride, PDF/A-3 avec XML CII embarqué, EN 16931).

> **Status : v0.3.0** — `Attach()` et `Generate()` opérationnels. Le pipeline complet produit un PDF Factur-X **pleinement conforme** : `is_valid: true` sur les 3 validateurs SuperPDP (XSD Cross-Industry Invoice, Schematron EN 16931, règles BR-FR-Flux2). `Extract()` et `Validate()` restent à faire.

## Contexte

La réforme française de la facturation électronique (obligation généralisée dès septembre 2026 pour la réception, septembre 2027 pour l'émission PME) impose l'utilisation de formats structurés pour les échanges B2B. **Factur-X** est le format hybride le plus répandu en France : un PDF humainement lisible avec un XML CII (Cross Industry Invoice) embarqué comme fichier associé (AssociatedFile).

À la différence de Python (`akretion/factur-x`), Node (`jslno/node-zugferd`) ou PHP (`atgp/factur-x`), **il n'existe pas de bibliothèque Go mature** pour Factur-X. Cette lib comble ce manque.

## Objectifs

- Prendre un PDF classique (généré par `gofpdf`, `unipdf`, `chromedp`, etc.) et y embarquer un XML CII en tant que fichier associé (`/AF`, `/AFRelationship`)
- Générer un XML CII conforme EN 16931 à partir d'une struct Go simple
- Valider un Factur-X existant contre les règles XSD + EN16931 + BR-FR
- Extraire le XML depuis un Factur-X reçu

## Installation

```bash
go get github.com/surfeur5/facturx-go
```

## Usage

### Attacher un XML CII à un PDF existant

```go
import "github.com/surfeur5/facturx-go"

// Ton PDF de base + le XML CII conforme EN 16931
pdfBytes := ...   // bytes du PDF de base (gofpdf, etc.)
xmlBytes := ...   // XML CII généré par ton code

// Attacher en tant que fichier associé Factur-X
facturxPDF, err := facturx.Attach(pdfBytes, xmlBytes, facturx.AttachOptions{
    Filename:       "factur-x.xml",
    Relationship:   facturx.RelationshipAlternative,
    ConformanceLevel: facturx.LevelEN16931,
})
```

### Extraire le XML d'un Factur-X reçu

```go
xmlBytes, err := facturx.Extract(pdfBytes)
```

### Valider un Factur-X

```go
report, err := facturx.Validate(pdfBytes)
if !report.IsValid {
    for _, f := range report.Failures {
        fmt.Println(f.Message)
    }
}
```

## Niveaux de conformité Factur-X

| Niveau | Description |
|---|---|
| `MINIMUM` | Champs minimaux (facture simplifiée) |
| `BASIC_WL` | Basic sans lignes de facture (WL = Without Lines) |
| `BASIC` | Basic avec lignes |
| `EN16931` | Conforme EN 16931 (norme européenne) — **niveau visé par défaut** |
| `EXTENDED` | Extension française avec champs additionnels |

## Statut d'implémentation

- [x] **v0.1.0** `Attach()` — MVP : ajout de `/AF` + `/AFRelationship` sur PDF existant, testé contre le validator SuperPDP
- [x] **v0.2.0** `Generate()` — génération XML CII depuis struct Go typée (ordre XSD garanti par les types)
- [ ] v0.3.0 `Extract()` — extraction du XML embarqué
- [ ] v0.3.0 `Validate()` — validation XSD + EN16931 + BR-FR
- [ ] v0.4.0 Conformité PDF/A-3 stricte (metadata XMP, OutputIntent, fonts embarqués)

## Contexte de création

Extrait du projet [ev2c](https://github.com/surfeur5) (plateforme e-commerce EV2C — Maison EV2C, Sotteville-les-Rouen). L'audit du générateur Factur-X interne (basé sur `gofpdf`) contre le validator [SuperPDP](https://superpdp.tech) a révélé l'absence des markers `/AF` requis par la spec. Cette lib est le fix propre, open-sourcé.

## License

MIT — voir [LICENSE](LICENSE).

## Références

- [Spec Factur-X 1.0.7 (FNFE-MPE)](https://fnfe-mpe.org/factur-x/)
- [EN 16931-1:2017 (norme européenne)](https://www.cen.eu/)
- [Guide externe utilisateur PPF](https://www.impots.gouv.fr/)
- [SuperPDP API](https://superpdp.tech/documentation)
