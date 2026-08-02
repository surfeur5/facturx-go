package facturx

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"strconv"
)

// Generate produit le XML CII conforme EN 16931 pour l'Invoice fournie.
// L'ordre des éléments est garanti conforme au schéma XSD par la structure
// des types internes xml*.
//
// Retourne le XML avec le prologue <?xml version="1.0" encoding="UTF-8"?>.
func Generate(inv Invoice) ([]byte, error) {
	if err := validateInvoice(inv); err != nil {
		return nil, err
	}
	doc := toXML(inv)

	var buf bytes.Buffer
	buf.WriteString(xml.Header)
	enc := xml.NewEncoder(&buf)
	enc.Indent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return nil, fmt.Errorf("facturx: marshal CII: %w", err)
	}
	if err := enc.Flush(); err != nil {
		return nil, fmt.Errorf("facturx: flush CII: %w", err)
	}
	return buf.Bytes(), nil
}

// validateInvoice vérifie les champs obligatoires EN 16931 minimum. On ne
// duplique pas la validation XSD — juste des sanity checks locaux.
func validateInvoice(inv Invoice) error {
	if inv.Number == "" {
		return fmt.Errorf("facturx: invoice number required (BT-1)")
	}
	if inv.TypeCode == "" {
		return fmt.Errorf("facturx: invoice type code required (BT-3)")
	}
	if inv.IssueDate.IsZero() {
		return fmt.Errorf("facturx: issue date required (BT-2)")
	}
	if inv.Currency == "" {
		return fmt.Errorf("facturx: currency required (BT-5)")
	}
	if inv.Seller.Name == "" {
		return fmt.Errorf("facturx: seller name required (BT-27)")
	}
	if inv.Buyer.Name == "" {
		return fmt.Errorf("facturx: buyer name required (BT-44)")
	}
	if len(inv.Lines) == 0 {
		return fmt.Errorf("facturx: at least one line required (BG-25)")
	}
	if len(inv.VATBreakdowns) == 0 {
		return fmt.Errorf("facturx: at least one VAT breakdown required (BG-23)")
	}
	return nil
}

func toXML(inv Invoice) xmlCII {
	guideline := inv.GuidelineID
	if guideline == "" {
		guideline = GuidelineFacturXEN16931
	}

	doc := xmlCII{
		NSRsm: "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100",
		NSRam: "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100",
		NSUdt: "urn:un:unece:uncefact:data:standard:UnqualifiedDataType:100",
		Context: xmlContext{
			Guideline: xmlIDContainer{ID: guideline},
		},
		Document: xmlDocument{
			ID:            inv.Number,
			TypeCode:      string(inv.TypeCode),
			IssueDateTime: xmlDateTime{DateString: xmlDateString{Format: "102", Value: inv.IssueDate.Format("20060102")}},
		},
	}
	// BusinessProcess (BT-23) — obligatoire pour BR-FR-08. Défaut "M1" =
	// facturation commerciale de biens/services (le plus courant, aligné sur
	// ce que SuperPDP émet lui-même). Valeurs acceptées : B1/S1/M1/B2/S2/M2/
	// S3/B4/S4/M4/S5/S6/B7/S7/B8/S8/M8/B9/S9/M9.
	bp := inv.BusinessProcess
	if bp == "" {
		bp = "M1"
	}
	doc.Context.BusinessProcess = &xmlIDContainer{ID: bp}
	for _, n := range inv.Notes {
		doc.Document.Notes = append(doc.Document.Notes, xmlDocNote{Content: n.Content, SubjectCode: n.SubjectCode})
	}

	// Lines
	for _, l := range inv.Lines {
		unit := l.UnitCode
		if unit == "" {
			unit = "C62"
		}
		catCode := l.VATCategoryCode
		if catCode == "" {
			catCode = "S"
		}
		doc.Transaction.Lines = append(doc.Transaction.Lines, xmlLine{
			AssocDocument: xmlAssocDoc{LineID: l.ID},
			Product: xmlProduct{
				SellerAssignedID: l.SellerAssignedID,
				Name:             l.ProductName,
			},
			LineAgreement: xmlLineAgreement{
				NetPrice: xmlNetPrice{ChargeAmount: fmtAmount6(l.UnitPrice)},
			},
			LineDelivery: xmlLineDelivery{
				BilledQuantity: xmlQuantity{UnitCode: unit, Value: fmtQty(l.Quantity)},
			},
			LineSettlement: xmlLineSettlement{
				TradeTax: xmlLineTradeTax{
					TypeCode:              "VAT",
					CategoryCode:          catCode,
					RateApplicablePercent: fmtAmount(l.VATRate),
				},
				MonetarySummation: xmlLineSum{
					LineTotalAmount: fmtAmount(l.LineTotal),
				},
			},
		})
	}

	// Seller / Buyer
	doc.Transaction.Agreement = xmlHeaderAgreement{
		Seller: partyToXML(inv.Seller),
		Buyer:  partyToXML(inv.Buyer),
	}

	// Delivery : ActualDeliverySupplyChainEvent avec la date d'émission par
	// défaut (BT-72). Évite l'élément vide et le warning PEPPOL R008.
	doc.Transaction.Delivery.ActualDeliveryEvent = &xmlDeliveryEvent{
		OccurrenceDateTime: xmlDateTime{DateString: xmlDateString{Format: "102", Value: inv.IssueDate.Format("20060102")}},
	}

	// Settlement
	doc.Transaction.Settlement = xmlHeaderSettlement{
		Currency: inv.Currency,
		Summation: xmlHeaderSum{
			LineTotalAmount:     fmtAmount(inv.Totals.LineTotal),
			TaxBasisTotalAmount: fmtAmount(inv.Totals.TaxBasisTotal),
			TaxTotalAmount:      xmlCurrency{CurrencyID: inv.Currency, Value: fmtAmount(inv.Totals.TaxTotal)},
			GrandTotalAmount:    fmtAmount(inv.Totals.GrandTotal),
			DuePayableAmount:    fmtAmount(inv.Totals.DuePayable),
		},
	}
	for _, vb := range inv.VATBreakdowns {
		typeCode := vb.TypeCode
		if typeCode == "" {
			typeCode = "VAT"
		}
		doc.Transaction.Settlement.TradeTaxes = append(doc.Transaction.Settlement.TradeTaxes, xmlHeaderTax{
			CalculatedAmount:      fmtAmount(vb.CalculatedAmount),
			TypeCode:              typeCode,
			ExemptionReason:       vb.ExemptionReason,
			BasisAmount:           fmtAmount(vb.BasisAmount),
			CategoryCode:          vb.CategoryCode,
			RateApplicablePercent: fmtAmount(vb.RatePercent),
		})
	}
	if inv.DueDate != nil {
		doc.Transaction.Settlement.PaymentTerms = &xmlPaymentTerms{
			DueDate: xmlDateTime{DateString: xmlDateString{Format: "102", Value: inv.DueDate.Format("20060102")}},
		}
	}

	return doc
}

func partyToXML(p Party) xmlParty {
	x := xmlParty{Name: p.Name}
	// SIREN / identifiant légal → SpecifiedLegalOrganization (BT-30/BT-47),
	// pas SpecifiedTaxRegistration. C'est là que les validateurs BR-FR-10
	// cherchent le SIREN.
	if p.LegalID != "" {
		scheme := p.LegalIDScheme
		if scheme == "" {
			scheme = "0002" // SIREN par défaut
		}
		x.LegalOrg = &xmlLegalOrg{ID: xmlTaxID{SchemeID: scheme, Value: p.LegalID}}
	}
	if !addressEmpty(p.PostalAddress) {
		x.PostalAddress = &xmlAddress{
			PostcodeCode: p.PostalAddress.PostCode,
			LineOne:      p.PostalAddress.LineOne,
			LineTwo:      p.PostalAddress.LineTwo,
			CityName:     p.PostalAddress.CityName,
			CountryID:    p.PostalAddress.CountryCode,
		}
	}
	// Adresse électronique universelle (BT-34/BT-49) — requis par BR-FR-12/13.
	if p.ElectronicAddress != "" {
		scheme := p.ElectronicAddressScheme
		if scheme == "" {
			scheme = "EM"
		}
		x.URIComm = &xmlURIComm{URIID: xmlTaxID{SchemeID: scheme, Value: p.ElectronicAddress}}
	}
	// Identifiant TVA (BT-31/BT-48) → SpecifiedTaxRegistration schemeID=VA.
	if p.VATID != "" {
		x.TaxRegistrations = append(x.TaxRegistrations, xmlTaxReg{ID: xmlTaxID{SchemeID: "VA", Value: p.VATID}})
	}
	return x
}

func addressEmpty(a Address) bool {
	return a.LineOne == "" && a.LineTwo == "" && a.PostCode == "" && a.CityName == "" && a.CountryCode == ""
}

func fmtAmount(v float64) string {
	return strconv.FormatFloat(v, 'f', 2, 64)
}

func fmtAmount6(v float64) string {
	return strconv.FormatFloat(v, 'f', 6, 64)
}

// fmtQty formatte une quantité — 4 décimales max, trim zéros inutiles.
func fmtQty(v float64) string {
	s := strconv.FormatFloat(v, 'f', 4, 64)
	// Trim trailing zeroes and dot.
	for len(s) > 0 && s[len(s)-1] == '0' {
		s = s[:len(s)-1]
	}
	if len(s) > 0 && s[len(s)-1] == '.' {
		s = s[:len(s)-1]
	}
	if s == "" {
		return "0"
	}
	return s
}
