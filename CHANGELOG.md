# Changelog

Format inspiré de [Keep a Changelog](https://keepachangelog.com/), versionning [semver](https://semver.org/).

## v0.3.0 — 2026-08-02

**Conformité Factur-X complète.** Le pipeline `Generate()` + `Attach()` produit
maintenant un PDF qui passe **is_valid: true** sur les 3 validateurs SuperPDP
(XSD Cross-Industry Invoice, Schematron EN 16931, règles BR-FR-Flux2).

### Breaking changes

- **`GuidelineFacturXEN16931`** : la valeur passe de `urn:cen.eu:en16931:2017#conformant#urn:factur-x.eu:1p0:en16931` à `urn:cen.eu:en16931:2017` (URI pur EN 16931, attendu par PPF/SuperPDP pour appliquer le Schematron). L'ancienne valeur pointait vers un profil « conformant extension » non standardisé.

### Added

- Constantes de guideline : `GuidelineFacturXBasic`, `GuidelineFacturXBasicWL`, `GuidelineFacturXMinimum`, `GuidelineFacturXExtended`.
- Champs `Party.ElectronicAddress` + `Party.ElectronicAddressScheme` (BT-34/BT-49) — obligatoires selon BR-FR-12/13 pour la conformité française.
- Le SIREN passe maintenant dans `SpecifiedLegalOrganization` (BT-30/BT-47) au lieu de `SpecifiedTaxRegistration` — les validateurs BR-FR-10 cherchaient au bon endroit.
- `BusinessProcess` par défaut = `"M1"` (facturation commerciale) si non renseigné — requis par BR-FR-08.
- `ApplicableHeaderTradeDelivery` contient maintenant `ActualDeliverySupplyChainEvent` avec la date d'émission par défaut (BT-72) — évite le warning `PEPPOL-EN16931-R008 empty element`.

### Fixed

- Ordre XSD strict : `SpecifiedLegalOrganization` avant `PostalTradeAddress`, `URIUniversalCommunication` entre l'adresse et `SpecifiedTaxRegistration`.

## v0.2.0 — 2026-07-31

Génération XML CII typée.

### Added

- `Generate(inv Invoice) ([]byte, error)` : sérialise un `Invoice` (modèle sémantique EN 16931) en XML CrossIndustryInvoice D22B. L'ordre des éléments XML est **garanti conforme au schéma XSD** par la structure des types internes (fix pour l'erreur `SellerAssignedID: This element is not expected` remontée par les validateurs sur les XML naïfs).
- Types métier publics : `Invoice`, `Party`, `Address`, `Line`, `VATBreakdown`, `Totals`, `Note`.
- Constantes typées : `InvoiceTypeCommercial` (380), `InvoiceTypeCreditNote` (381), `GuidelineFacturXEN16931`.
- Validation locale des champs obligatoires EN 16931 avant sérialisation (numéro, dates, parties, lignes, VAT).
- Test d'intégration mis à jour pour utiliser `Generate() + Attach()` — le PDF résultant passe la détection de format SuperPDP sans erreur XSD.

### Known limitations

- Couvre le sous-ensemble EN 16931 utilisé pour les factures B2B commerciales simples. Cas avancés à venir : allowances/charges, additional supporting documents, mandates, delivery terms.
- Pas encore de `Marshal(Invoice) ([]byte, error)` pour le format UBL (uniquement CII).


## v0.1.0 — 2026-07-29

Premier release fonctionnel.

### Added

- `Attach(pdfBytes, xmlBytes, opts) ([]byte, error)` : embarque un XML CII dans un PDF existant avec les markers Factur-X (`/AF` catalog, `/AFRelationship` filespec, `/Subtype` embedded file stream). Testé contre le validator SuperPDP (`POST /v1.beta/validation_reports`) — le PDF post-processé passe le check basique « factur-x.xml trouvé ».
- Types publics : `AttachOptions`, `Relationship` (Alternative/Data/Source/Supplement/Unspecified), `ConformanceLevel` (MINIMUM/BASIC_WL/BASIC/EN16931/EXTENDED).
- Idempotence : re-appeler `Attach()` avec le même filename remplace l'attachment existant (pas de doublons dans `/AF`).
- Test d'intégration `TestIntegration_SuperPDPValidator` gated par le build tag `integration` et les env vars `SUPERPDP_CLIENT_ID` / `SUPERPDP_CLIENT_SECRET`.

### Known limitations

- `Extract()` et `Validate()` retournent encore `ErrNotImplemented` (roadmap v0.2.0).
- Le PDF résultant n'est pas garanti PDF/A-3 stricte : pas de metadata XMP `<fx:>`, pas d'OutputIntent ICC, fonts pas forcément embarquées. La détection du profil Factur-X côté SuperPDP échoue tant que le XML ne contient pas les guideline_id EN16931 (out of scope v0.1.0 — c'est le rôle de v0.4.0 `Generate()`).
