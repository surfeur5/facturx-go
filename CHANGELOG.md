# Changelog

Format inspiré de [Keep a Changelog](https://keepachangelog.com/), versionning [semver](https://semver.org/).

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
