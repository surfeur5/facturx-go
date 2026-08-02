package facturx

// cii.go — Modèle Go typé pour le Cross-Industry Invoice (CII) D22B.
//
// L'ordre des champs des structs REPRODUIT l'ordre XSD `<sequence>`. Ne pas
// réordonner sans vérifier le schéma FNFE-RFE-INVOICE/CII/1xsd-CII_D22B_uncoupled.
//
// Namespaces :
//   rsm = urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100
//   ram = urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100
//   udt = urn:un:unece:uncefact:data:standard:UnqualifiedDataType:100
//   qdt = urn:un:unece:uncefact:data:standard:QualifiedDataType:100

import (
	"encoding/xml"
	"time"
)

// Invoice est le modèle sémantique EN 16931 d'une facture, agnostique de la
// représentation XML. Passer à Generate() pour obtenir le XML CII.
type Invoice struct {
	// GuidelineID identifie le profil Factur-X. Défaut = EN 16931 conformant.
	// Cf. spec Factur-X 1.0.7 § 3 / BT-24.
	GuidelineID string

	// BusinessProcess (BT-23), ex "A1". Optionnel.
	BusinessProcess string

	// BT-1 : numéro de facture.
	Number string
	// BT-3 : code type document (voir constants InvoiceType*).
	TypeCode InvoiceType
	// BT-2 : date d'émission.
	IssueDate time.Time

	// Notes rattachées à l'en-tête (BG-1). Optionnel.
	Notes []Note

	// Lignes de facture (BG-25). Ordre = ordre d'apparition.
	Lines []Line

	// Vendeur (BG-4).
	Seller Party
	// Acheteur (BG-7).
	Buyer Party

	// BT-5 : monnaie de facturation.
	Currency string
	// BT-9 : date d'échéance de paiement. Optionnel.
	DueDate *time.Time

	// Ventilation par taux TVA (BG-23). Une entrée par taux distinct.
	VATBreakdowns []VATBreakdown

	// Totaux monétaires (BG-22).
	Totals Totals
}

// InvoiceType est le code UNTDID 1001. Voir constants InvoiceType*.
type InvoiceType string

const (
	// InvoiceTypeCommercial : facture commerciale (BT-3 = 380).
	InvoiceTypeCommercial InvoiceType = "380"
	// InvoiceTypeCreditNote : avoir (BT-3 = 381).
	InvoiceTypeCreditNote InvoiceType = "381"
)

// Constantes de guideline pour l'identifiant EN 16931 / Factur-X.
// L'URI en vigueur dépend du profil visé :
//   - MINIMUM / BASIC WL / BASIC : urn:factur-x.eu:1p0:<profile>
//   - EN 16931 (pur) : urn:cen.eu:en16931:2017 — c'est celui que les validateurs
//     PPF/SuperPDP attendent pour appliquer le Schematron EN16931
//   - EXTENDED : urn:cen.eu:en16931:2017#conformant#urn:factur-x.eu:1p0:extended
//
// GuidelineFacturXEN16931 pointe sur l'URI EN 16931 pur — c'est le défaut
// utilisé si Invoice.GuidelineID est vide.
const (
	GuidelineFacturXEN16931 = "urn:cen.eu:en16931:2017"
	GuidelineFacturXBasic   = "urn:factur-x.eu:1p0:basic"
	GuidelineFacturXBasicWL = "urn:factur-x.eu:1p0:basicwl"
	GuidelineFacturXMinimum = "urn:factur-x.eu:1p0:minimum"
	GuidelineFacturXExtended = "urn:cen.eu:en16931:2017#conformant#urn:factur-x.eu:1p0:extended"
)

// Note attachée à l'en-tête.
type Note struct {
	// Content : contenu textuel (BT-22).
	Content string
	// SubjectCode : code sujet (BT-21), ex "AAB", "PMT", "PMD". Optionnel.
	SubjectCode string
}

// Party représente le vendeur ou l'acheteur.
type Party struct {
	// Name obligatoire (BT-27 / BT-44).
	Name string
	// PostalAddress obligatoire pour EN 16931.
	PostalAddress Address
	// VATID (BT-31 / BT-48), format ISO 3166 alpha-2 + n° (ex "FR12345678901").
	// Utilisé comme schemeID="VA" dans SpecifiedTaxRegistration.
	VATID string
	// LegalID (BT-30 / BT-47) — SIREN, DUNS, etc. Optionnel.
	LegalID string
	// LegalIDScheme (BT-30-1 / BT-47-1) — "0002" pour SIREN. Requis si LegalID.
	LegalIDScheme string
	// ElectronicAddress (BT-34 / BT-49) — adresse électronique universelle du
	// vendeur ou acheteur. Obligatoire pour BR-FR-12/BR-FR-13. Généralement
	// une adresse email avec le scheme "EM".
	ElectronicAddress string
	// ElectronicAddressScheme — défaut "EM" (email). Autres : "0088" (GLN),
	// "0225" (SIRET Peppol FR), etc.
	ElectronicAddressScheme string
}

// Address = PostalTradeAddress (BG-5 / BG-8).
type Address struct {
	LineOne     string // BT-35 / BT-50
	LineTwo     string // BT-36 / BT-51, optionnel
	PostCode    string // BT-38 / BT-53
	CityName    string // BT-37 / BT-52
	CountryCode string // BT-40 / BT-55 (alpha-2)
}

// Line est une ligne de facture (BG-25).
type Line struct {
	// ID : identifiant local de ligne (BT-126), ex "1", "2".
	ID string
	// SellerAssignedID (BT-155) — référence article vendeur. Optionnel.
	SellerAssignedID string
	// ProductName (BT-153) — désignation.
	ProductName string
	// UnitPrice (BT-146) — prix unitaire net HT.
	UnitPrice float64
	// Quantity (BT-129) — quantité facturée.
	Quantity float64
	// UnitCode (BT-130) — unité UN/ECE Rec 20, défaut "C62" (unité).
	UnitCode string
	// VATRate (BT-152) — taux TVA en pourcentage (20.0 = 20 %).
	VATRate float64
	// VATCategoryCode (BT-151) — S / Z / E / AE / K / G / O / L / M.
	VATCategoryCode string
	// LineTotal (BT-131) — total net HT de la ligne.
	LineTotal float64
}

// VATBreakdown est une ligne de la ventilation TVA (BG-23).
type VATBreakdown struct {
	// CalculatedAmount (BT-117) — montant TVA calculé pour la catégorie.
	CalculatedAmount float64
	// TypeCode : toujours "VAT" pour la TVA française.
	TypeCode string
	// BasisAmount (BT-116) — base HT taxée.
	BasisAmount float64
	// CategoryCode (BT-118) — S / Z / E / AE / K / G / O / L / M.
	CategoryCode string
	// RatePercent (BT-119) — taux en pourcentage.
	RatePercent float64
	// ExemptionReason (BT-120) — texte motif d'exonération (ex "Art. 293 B CGI"
	// pour la franchise en base). Optionnel.
	ExemptionReason string
}

// Totals contient les totaux monétaires (BG-22).
type Totals struct {
	// LineTotal (BT-106) — somme des LineTotal.
	LineTotal float64
	// TaxBasisTotal (BT-109) — base HT totale.
	TaxBasisTotal float64
	// TaxTotal (BT-110) — TVA totale.
	TaxTotal float64
	// GrandTotal (BT-112) — total TTC.
	GrandTotal float64
	// DuePayable (BT-115) — net à payer.
	DuePayable float64
}

// ─── Représentation XML ────────────────────────────────────────────────────────
// Les structs xml* ci-dessous sont les projections XML des types métier. Elles
// mirroir l'ordre XSD stricte du CrossIndustryInvoice D22B. Ne pas réordonner.

type xmlCII struct {
	XMLName xml.Name `xml:"rsm:CrossIndustryInvoice"`
	NSRsm   string   `xml:"xmlns:rsm,attr"`
	NSRam   string   `xml:"xmlns:ram,attr"`
	NSUdt   string   `xml:"xmlns:udt,attr"`

	Context     xmlContext     `xml:"rsm:ExchangedDocumentContext"`
	Document    xmlDocument    `xml:"rsm:ExchangedDocument"`
	Transaction xmlTransaction `xml:"rsm:SupplyChainTradeTransaction"`
}

type xmlContext struct {
	BusinessProcess *xmlIDContainer `xml:"ram:BusinessProcessSpecifiedDocumentContextParameter,omitempty"`
	Guideline       xmlIDContainer  `xml:"ram:GuidelineSpecifiedDocumentContextParameter"`
}

type xmlIDContainer struct {
	ID string `xml:"ram:ID"`
}

type xmlDocument struct {
	ID            string       `xml:"ram:ID"`
	TypeCode      string       `xml:"ram:TypeCode"`
	IssueDateTime xmlDateTime  `xml:"ram:IssueDateTime"`
	Notes         []xmlDocNote `xml:"ram:IncludedNote,omitempty"`
}

type xmlDocNote struct {
	Content     string `xml:"ram:Content"`
	SubjectCode string `xml:"ram:SubjectCode,omitempty"`
}

type xmlDateTime struct {
	DateString xmlDateString `xml:"udt:DateTimeString"`
}

type xmlDateString struct {
	Format string `xml:"format,attr"`
	Value  string `xml:",chardata"`
}

type xmlTransaction struct {
	Lines      []xmlLine  `xml:"ram:IncludedSupplyChainTradeLineItem"`
	Agreement  xmlHeaderAgreement  `xml:"ram:ApplicableHeaderTradeAgreement"`
	Delivery   xmlHeaderDelivery   `xml:"ram:ApplicableHeaderTradeDelivery"`
	Settlement xmlHeaderSettlement `xml:"ram:ApplicableHeaderTradeSettlement"`
}

type xmlLine struct {
	AssocDocument xmlAssocDoc   `xml:"ram:AssociatedDocumentLineDocument"`
	Product       xmlProduct    `xml:"ram:SpecifiedTradeProduct"`
	LineAgreement xmlLineAgreement `xml:"ram:SpecifiedLineTradeAgreement"`
	LineDelivery  xmlLineDelivery  `xml:"ram:SpecifiedLineTradeDelivery"`
	LineSettlement xmlLineSettlement `xml:"ram:SpecifiedLineTradeSettlement"`
}

type xmlAssocDoc struct {
	LineID string `xml:"ram:LineID"`
}

// xmlProduct — ORDRE XSD IMPORTANT : SellerAssignedID AVANT Name.
// Cf. TradeProductType dans CrossIndustryInvoice_100pD22B.xsd.
type xmlProduct struct {
	SellerAssignedID string `xml:"ram:SellerAssignedID,omitempty"`
	Name             string `xml:"ram:Name"`
}

type xmlLineAgreement struct {
	NetPrice xmlNetPrice `xml:"ram:NetPriceProductTradePrice"`
}

type xmlNetPrice struct {
	ChargeAmount string `xml:"ram:ChargeAmount"`
}

type xmlLineDelivery struct {
	BilledQuantity xmlQuantity `xml:"ram:BilledQuantity"`
}

type xmlQuantity struct {
	UnitCode string `xml:"unitCode,attr"`
	Value    string `xml:",chardata"`
}

type xmlLineSettlement struct {
	TradeTax      xmlLineTradeTax      `xml:"ram:ApplicableTradeTax"`
	MonetarySummation xmlLineSum       `xml:"ram:SpecifiedTradeSettlementLineMonetarySummation"`
}

type xmlLineTradeTax struct {
	TypeCode              string `xml:"ram:TypeCode"`
	CategoryCode          string `xml:"ram:CategoryCode"`
	RateApplicablePercent string `xml:"ram:RateApplicablePercent"`
}

type xmlLineSum struct {
	LineTotalAmount string `xml:"ram:LineTotalAmount"`
}

type xmlHeaderAgreement struct {
	Seller xmlParty `xml:"ram:SellerTradeParty"`
	Buyer  xmlParty `xml:"ram:BuyerTradeParty"`
}

// xmlParty — ORDRE XSD : Name, SpecifiedLegalOrganization, PostalTradeAddress,
// URIUniversalCommunication, SpecifiedTaxRegistration. SpecifiedLegalOrganization
// porte le SIREN (BT-30 / BT-47) — les validateurs BR-FR-10 vérifient qu'il y est.
// À ne pas confondre avec SpecifiedTaxRegistration qui porte l'identifiant TVA
// (BT-31 / BT-48). URIUniversalCommunication porte l'adresse électronique
// universelle (BT-34 / BT-49).
type xmlParty struct {
	Name             string             `xml:"ram:Name"`
	LegalOrg         *xmlLegalOrg       `xml:"ram:SpecifiedLegalOrganization,omitempty"`
	PostalAddress    *xmlAddress        `xml:"ram:PostalTradeAddress,omitempty"`
	URIComm          *xmlURIComm        `xml:"ram:URIUniversalCommunication,omitempty"`
	TaxRegistrations []xmlTaxReg        `xml:"ram:SpecifiedTaxRegistration,omitempty"`
}

type xmlLegalOrg struct {
	ID xmlTaxID `xml:"ram:ID"`
}

type xmlURIComm struct {
	URIID xmlTaxID `xml:"ram:URIID"`
}

type xmlAddress struct {
	PostcodeCode string `xml:"ram:PostcodeCode,omitempty"`
	LineOne      string `xml:"ram:LineOne,omitempty"`
	LineTwo      string `xml:"ram:LineTwo,omitempty"`
	CityName     string `xml:"ram:CityName,omitempty"`
	CountryID    string `xml:"ram:CountryID"`
}

type xmlTaxReg struct {
	ID xmlTaxID `xml:"ram:ID"`
}

type xmlTaxID struct {
	SchemeID string `xml:"schemeID,attr"`
	Value    string `xml:",chardata"`
}

// xmlHeaderDelivery — élément obligatoire. Contient au moins
// ActualDeliverySupplyChainEvent (BT-72 date de livraison effective) pour
// éviter le warning PEPPOL-EN16931-R008 "Document MUST not contain empty
// elements". Défaut = date d'émission de la facture.
type xmlHeaderDelivery struct {
	ActualDeliveryEvent *xmlDeliveryEvent `xml:"ram:ActualDeliverySupplyChainEvent,omitempty"`
}

type xmlDeliveryEvent struct {
	OccurrenceDateTime xmlDateTime `xml:"ram:OccurrenceDateTime"`
}

type xmlHeaderSettlement struct {
	Currency     string           `xml:"ram:InvoiceCurrencyCode"`
	TradeTaxes   []xmlHeaderTax   `xml:"ram:ApplicableTradeTax"`
	PaymentTerms *xmlPaymentTerms `xml:"ram:SpecifiedTradePaymentTerms,omitempty"`
	Summation    xmlHeaderSum     `xml:"ram:SpecifiedTradeSettlementHeaderMonetarySummation"`
}

// xmlHeaderTax — ORDRE XSD : CalculatedAmount, TypeCode, ExemptionReason,
// BasisAmount, CategoryCode, RateApplicablePercent.
type xmlHeaderTax struct {
	CalculatedAmount      string `xml:"ram:CalculatedAmount"`
	TypeCode              string `xml:"ram:TypeCode"`
	ExemptionReason       string `xml:"ram:ExemptionReason,omitempty"`
	BasisAmount           string `xml:"ram:BasisAmount"`
	CategoryCode          string `xml:"ram:CategoryCode"`
	RateApplicablePercent string `xml:"ram:RateApplicablePercent"`
}

type xmlPaymentTerms struct {
	DueDate xmlDateTime `xml:"ram:DueDateDateTime"`
}

type xmlHeaderSum struct {
	LineTotalAmount     string      `xml:"ram:LineTotalAmount"`
	TaxBasisTotalAmount string      `xml:"ram:TaxBasisTotalAmount"`
	TaxTotalAmount      xmlCurrency `xml:"ram:TaxTotalAmount"`
	GrandTotalAmount    string      `xml:"ram:GrandTotalAmount"`
	DuePayableAmount    string      `xml:"ram:DuePayableAmount"`
}

type xmlCurrency struct {
	CurrencyID string `xml:"currencyID,attr"`
	Value      string `xml:",chardata"`
}
