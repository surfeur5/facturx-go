package facturx

import (
	"strings"
	"testing"
	"time"
)

func sampleInvoice() Invoice {
	dueDate := time.Date(2026, 8, 30, 0, 0, 0, 0, time.UTC)
	return Invoice{
		Number:    "FAC-2026-000001",
		TypeCode:  InvoiceTypeCommercial,
		IssueDate: time.Date(2026, 7, 31, 0, 0, 0, 0, time.UTC),
		Currency:  "EUR",
		DueDate:   &dueDate,
		Seller: Party{
			Name:              "Ma Société SAS",
			VATID:             "FR12345678901",
			LegalID:           "123456789",
			LegalIDScheme:     "0002",
			ElectronicAddress: "compta@ma-societe.example",
			PostalAddress: Address{
				LineOne:     "1 rue de l'Exemple",
				PostCode:    "75001",
				CityName:    "Paris",
				CountryCode: "FR",
			},
		},
		Buyer: Party{
			Name: "Client Test SARL",
			PostalAddress: Address{
				LineOne:     "1 avenue de la République",
				PostCode:    "75011",
				CityName:    "Paris",
				CountryCode: "FR",
			},
			VATID:             "FR12345678901",
			LegalID:           "123456789",
			LegalIDScheme:     "0002",
			ElectronicAddress: "compta@client-test.fr",
		},
		Lines: []Line{
			{
				ID:               "1",
				SellerAssignedID: "BOUGIE-001",
				ProductName:      "Bougie parfumée Ambre",
				UnitPrice:        20.00,
				Quantity:         2,
				UnitCode:         "C62",
				VATRate:          20.0,
				VATCategoryCode:  "S",
				LineTotal:        40.00,
			},
		},
		VATBreakdowns: []VATBreakdown{
			{CalculatedAmount: 8.00, TypeCode: "VAT", BasisAmount: 40.00, CategoryCode: "S", RatePercent: 20.0},
		},
		Totals: Totals{
			LineTotal:     40.00,
			TaxBasisTotal: 40.00,
			TaxTotal:      8.00,
			GrandTotal:    48.00,
			DuePayable:    48.00,
		},
	}
}

func TestGenerate_ProducesValidXML(t *testing.T) {
	xml, err := Generate(sampleInvoice())
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	s := string(xml)

	// Sanity checks : structure attendue.
	must := []string{
		`<?xml version="1.0" encoding="UTF-8"?>`,
		`<rsm:CrossIndustryInvoice`,
		`xmlns:rsm="urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100"`,
		`urn:cen.eu:en16931:2017`,
		`<ram:ID>FAC-2026-000001</ram:ID>`,
		`<ram:TypeCode>380</ram:TypeCode>`,
		`<udt:DateTimeString format="102">20260731</udt:DateTimeString>`,
		// ORDRE XSD : SellerAssignedID DOIT venir avant Name.
		`<ram:SellerAssignedID>BOUGIE-001</ram:SellerAssignedID>`,
		`<ram:Name>Bougie parfumée Ambre</ram:Name>`,
	}
	for _, m := range must {
		if !strings.Contains(s, m) {
			t.Errorf("XML output ne contient pas %q\n---\n%s", m, s)
		}
	}
}

func TestGenerate_SellerAssignedIDComesBeforeName(t *testing.T) {
	xml, err := Generate(sampleInvoice())
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	s := string(xml)
	// Bug XSD classique : quand SellerAssignedID est placé APRÈS Name (au lieu
	// d'AVANT selon la sequence TradeProductType), les validateurs XSD/Schematron
	// rejettent avec "This element is not expected". Ce test verrouille l'ordre.
	sellerIdx := strings.Index(s, "<ram:SellerAssignedID>")
	nameIdx := strings.Index(s, "<ram:Name>Bougie")
	if sellerIdx < 0 || nameIdx < 0 {
		t.Fatalf("SellerAssignedID (%d) ou Name (%d) manquant", sellerIdx, nameIdx)
	}
	if sellerIdx > nameIdx {
		t.Errorf("SellerAssignedID doit précéder Name (sellerIdx=%d nameIdx=%d)", sellerIdx, nameIdx)
	}
}

func TestGenerate_RequiredFields(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*Invoice)
		wantErr string
	}{
		{"missing number", func(i *Invoice) { i.Number = "" }, "number required"},
		{"missing type", func(i *Invoice) { i.TypeCode = "" }, "type code required"},
		{"missing currency", func(i *Invoice) { i.Currency = "" }, "currency required"},
		{"missing seller name", func(i *Invoice) { i.Seller.Name = "" }, "seller name required"},
		{"missing buyer name", func(i *Invoice) { i.Buyer.Name = "" }, "buyer name required"},
		{"missing lines", func(i *Invoice) { i.Lines = nil }, "at least one line required"},
		{"missing vat breakdown", func(i *Invoice) { i.VATBreakdowns = nil }, "at least one VAT breakdown"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := sampleInvoice()
			tt.mutate(&inv)
			_, err := Generate(inv)
			if err == nil {
				t.Fatal("attendu erreur, obtenu nil")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("erreur attendue contient %q, obtenu %q", tt.wantErr, err.Error())
			}
		})
	}
}
