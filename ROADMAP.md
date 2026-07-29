# Roadmap facturx-go

## v0.1.0 — MVP « Attach » (post-processing)

- [ ] `Attach()` : ajouter les markers `/AF` (catalog) + `/AFRelationship` (filespec) à un PDF ayant déjà un attachment classique
- [ ] Passage du check basique SuperPDP « factur-x.xml trouvé » sur un PDF gofpdf post-processé
- [ ] Tests unitaires avec un PDF fixture minimal
- [ ] Documentation d'usage dans README

## v0.2.0 — `Extract()` + `Validate()`

- [ ] `Extract()` : lecture de l'`/AF` du catalog, extraction du stream XML
- [ ] `Validate()` structure — validators pluggables (XSD, EN16931 Schematron, BR-FR)
- [ ] Bundling des schémas XSD Cross-Industry Invoice D22B en assets embarqués
- [ ] Support XPath pour reporter la localisation des erreurs

## v0.3.0 — PDF/A-3 stricte

- [ ] Metadata XMP `<fx:DocumentType>INVOICE</fx:DocumentType>` + `<fx:ConformanceLevel>`
- [ ] `PDF/A-3` conformance level dans les metadata XMP `pdfaid:conformance` = A/B/U
- [ ] OutputIntent avec ICC profile embarqué
- [ ] Fonts entièrement embarquées

## v0.4.0 — `Generate()` — construction du XML CII

- [ ] Types Go typés pour la structure EN 16931 : `Invoice`, `Seller`, `Buyer`, `Line`, `Totals`, `VATBreakdown`…
- [ ] Serializer XML CII conforme
- [ ] Options niveau : MINIMUM / BASIC / BASIC_WL / EN16931 / EXTENDED
- [ ] Support des cas français : franchise en base (Art. 293 B CGI), autoliquidation

## v0.5.0+ — Roadmap ouverte

- [ ] Support ZUGFeRD 2.x (variante allemande)
- [ ] Support XRechnung
- [ ] Support Peppol BIS Billing 3.0
- [ ] CLI compagnon (`facturx-cli attach/extract/validate`)
- [ ] Générateur de factures PDF from-scratch en pur Go (aujourd'hui : appelant fournit son PDF)

## Non-goals

- Ne pas devenir un moteur PDF général — on se concentre sur Factur-X. Utiliser `gofpdf`, `unipdf`, `chromedp`, wkhtmltopdf pour générer le visuel.
- Ne pas embarquer d'appel réseau (validation locale uniquement — SuperPDP et autres PDPs proposent des APIs REST pour ça).
- Ne pas gérer la transmission PDP/Peppol — c'est le job des connecteurs métier.
