// Package facturx manipule des factures Factur-X — le format hybride
// franco-allemand de facturation électronique (PDF/A-3 avec XML CII embarqué
// comme fichier associé, conforme EN 16931).
//
// Cette bibliothèque comble l'absence de lib Go mature pour Factur-X (les
// implémentations de référence sont en Python, Node, PHP et .NET).
//
// Statut : WIP. Ne pas utiliser en production tant qu'une release n'est pas
// taggée sur https://github.com/surfeur5/facturx-go.
package facturx

import "errors"

// Relationship est le type de relation entre le PDF et le fichier associé
// (attribut /AFRelationship du filespec dans le catalog PDF).
// Voir ISO 14289-1 (PDF/A-3) et FNFE-MPE Factur-X spec.
type Relationship string

const (
	// RelationshipAlternative — le fichier associé est une représentation
	// alternative du contenu (cas normal pour Factur-X : le XML CII et le PDF
	// représentent la même facture).
	RelationshipAlternative Relationship = "Alternative"

	// RelationshipData — le fichier contient des données référencées par le PDF.
	RelationshipData Relationship = "Data"

	// RelationshipSource — le fichier est la source à partir de laquelle le PDF
	// a été généré.
	RelationshipSource Relationship = "Source"

	// RelationshipSupplement — le fichier complète le contenu du PDF.
	RelationshipSupplement Relationship = "Supplement"

	// RelationshipUnspecified — relation non spécifiée.
	RelationshipUnspecified Relationship = "Unspecified"
)

// ConformanceLevel indique le profil Factur-X du XML CII embarqué.
// Voir FNFE-MPE Factur-X spec §2.2.
type ConformanceLevel string

const (
	// LevelMinimum — profil minimal (comptable simplifié, non EN 16931).
	LevelMinimum ConformanceLevel = "MINIMUM"

	// LevelBasicWL — Basic sans lignes (WL = Without Lines).
	LevelBasicWL ConformanceLevel = "BASIC WL"

	// LevelBasic — Basic avec lignes (subset EN 16931).
	LevelBasic ConformanceLevel = "BASIC"

	// LevelEN16931 — conforme EN 16931 (norme européenne). Niveau visé par
	// défaut pour la facturation électronique française B2B.
	LevelEN16931 ConformanceLevel = "EN 16931"

	// LevelExtended — EN 16931 + extensions françaises.
	LevelExtended ConformanceLevel = "EXTENDED"
)

// AttachOptions paramètre l'opération Attach.
type AttachOptions struct {
	// Filename du fichier embarqué. Défaut : "factur-x.xml".
	Filename string

	// Description humaine de l'attachment. Défaut : "Factur-X invoice".
	Description string

	// Relationship = /AFRelationship du filespec. Défaut : Alternative
	// (recommandation Factur-X : le XML et le PDF sont équivalents).
	Relationship Relationship

	// ConformanceLevel du XML CII. Utilisé pour les métadonnées XMP quand
	// PDF/A-3 sera pleinement supporté (roadmap). Défaut : LevelEN16931.
	ConformanceLevel ConformanceLevel

	// MimeType du fichier. Défaut : "application/xml" (Factur-X exige text/xml
	// ou application/xml selon les versions).
	MimeType string
}

// defaults remplit les valeurs par défaut manquantes.
func (o *AttachOptions) defaults() {
	if o.Filename == "" {
		o.Filename = "factur-x.xml"
	}
	if o.Description == "" {
		o.Description = "Factur-X invoice"
	}
	if o.Relationship == "" {
		o.Relationship = RelationshipAlternative
	}
	if o.ConformanceLevel == "" {
		o.ConformanceLevel = LevelEN16931
	}
	if o.MimeType == "" {
		o.MimeType = "application/xml"
	}
}

// ErrNotImplemented indique qu'une fonction n'est pas encore implémentée
// dans la version actuelle. Suivre la roadmap dans README.md.
var ErrNotImplemented = errors.New("facturx: not implemented yet — see roadmap")

// Attach embarque un XML CII dans un PDF existant en tant que fichier associé
// Factur-X. Le PDF de sortie contient les markers /AF (catalog) et
// /AFRelationship (filespec) requis par la spec.
//
// pdfBytes : bytes du PDF de base (généré par gofpdf, unipdf, chromedp…).
// xmlBytes : XML CII conforme EN 16931 (généré par l'appelant).
//
// Retourne les bytes du Factur-X. Si le PDF de base contient déjà un
// attachment du même nom, il est remplacé.
//
// Statut : WIP.
func Attach(pdfBytes, xmlBytes []byte, opts AttachOptions) ([]byte, error) {
	opts.defaults()
	_ = pdfBytes
	_ = xmlBytes
	return nil, ErrNotImplemented
}

// Extract retourne le XML CII embarqué dans un Factur-X. Cherche d'abord un
// fichier associé avec /AFRelationship, puis fallback sur l'attachment nommé
// "factur-x.xml" ou "xrechnung.xml".
//
// Statut : WIP.
func Extract(pdfBytes []byte) ([]byte, error) {
	_ = pdfBytes
	return nil, ErrNotImplemented
}

// ValidationReport est le résultat d'une validation Factur-X.
type ValidationReport struct {
	IsValid  bool
	Format   string // ex: "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100"
	Failures []ValidationFailure
	Messages []ValidationMessage
}

// ValidationFailure est un échec de validation (règle non respectée).
type ValidationFailure struct {
	Validator string // nom du validator (XSD, EN16931, BR-FR)
	Location  string // XPath ou emplacement dans le document
	Message   string
	Raw       string
}

// ValidationMessage est un message informatif (warning, info).
type ValidationMessage = ValidationFailure

// Validate vérifie qu'un Factur-X est conforme :
//  1. XSD Cross-Industry Invoice
//  2. Schematron EN 16931
//  3. Règles françaises BR-FR (PPF/Flux2)
//
// Statut : WIP.
func Validate(pdfBytes []byte) (*ValidationReport, error) {
	_ = pdfBytes
	return nil, ErrNotImplemented
}
