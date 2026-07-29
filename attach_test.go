package facturx

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	pdfcpuapi "github.com/pdfcpu/pdfcpu/pkg/api"
	pdfcpupkg "github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// minimalCII est un XML CII squelette juste pour tester l'embed. Non conforme
// EN 16931 (pas le rôle du test — c'est Validate() qui vérifiera ça v0.2.0).
const minimalCII = `<?xml version="1.0" encoding="UTF-8"?>
<rsm:CrossIndustryInvoice xmlns:rsm="urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100">
  <rsm:ExchangedDocumentContext/>
  <rsm:ExchangedDocument/>
</rsm:CrossIndustryInvoice>`

// makeMinimalPDF génère un PDF minimal via l'API interne pdfcpu — évite de
// dépendre de gofpdf ou d'un fichier binaire dans testdata/.
func makeMinimalPDF(t *testing.T) []byte {
	t.Helper()
	// Utilise l'un des generators de PDF de test intégrés à pdfcpu (fournit
	// pages + resource dict complets — sinon writePages échoue au round-trip).
	xRef, err := pdfcpupkg.CreateResourceDictInheritanceDemoXRef()
	if err != nil {
		t.Fatalf("create demo xref: %v", err)
	}
	tmp := filepath.Join(t.TempDir(), "demo.pdf")
	if err := pdfcpuapi.CreatePDFFile(xRef, tmp, nil); err != nil {
		t.Fatalf("write demo pdf: %v", err)
	}
	b, err := os.ReadFile(tmp)
	if err != nil {
		t.Fatalf("read demo pdf: %v", err)
	}
	if len(b) < 100 {
		t.Fatalf("demo pdf trop petit: %d bytes", len(b))
	}
	return b
}

func TestAttach_AddsAFMarkers(t *testing.T) {
	pdfBytes := makeMinimalPDF(t)

	out, err := Attach(pdfBytes, []byte(minimalCII), AttachOptions{})
	if err != nil {
		t.Fatalf("Attach: %v", err)
	}
	if len(out) == 0 {
		t.Fatal("Attach a retourné 0 byte")
	}

	// Re-parse le résultat et vérifie /AF sur le catalog + /AFRelationship sur le filespec.
	ctx, err := pdfcpuapi.ReadContext(bytes.NewReader(out), nil)
	if err != nil {
		t.Fatalf("re-read output: %v", err)
	}

	// /AF présent sur le catalog ?
	af, found := ctx.XRefTable.RootDict.Find("AF")
	if !found {
		t.Fatal("/AF manquant sur le catalog")
	}
	arr, ok := af.(types.Array)
	if !ok {
		t.Fatalf("/AF n'est pas une Array : %T", af)
	}
	if len(arr) < 1 {
		t.Fatal("/AF est vide")
	}

	// Le premier element doit être une IndirectRef vers un filespec.
	ref, ok := arr[0].(types.IndirectRef)
	if !ok {
		t.Fatalf("/AF[0] n'est pas une IndirectRef : %T", arr[0])
	}
	filespecDict, err := ctx.XRefTable.DereferenceDict(ref)
	if err != nil {
		t.Fatalf("dereference /AF[0]: %v", err)
	}

	// /AFRelationship = Alternative
	afRel := filespecDict.NameEntry("AFRelationship")
	if afRel == nil {
		t.Error("/AFRelationship manquant sur le filespec")
	} else if *afRel != "Alternative" {
		t.Errorf("/AFRelationship = %q, attendu Alternative", *afRel)
	}

	// Le filespec doit référencer un fichier "factur-x.xml"
	uf := derefString(filespecDict.StringEntry("UF"))
	f := derefString(filespecDict.StringEntry("F"))
	if !strings.Contains(uf, "factur-x.xml") && !strings.Contains(f, "factur-x.xml") {
		t.Errorf("Ni /UF (%q) ni /F (%q) ne référence factur-x.xml", uf, f)
	}
}

// derefString déréférence un *string PDF et décode l'UTF-16BE si nécessaire.
// pdfcpu retourne les strings PDF telles quelles ; les strings avec BOM
// \xfe\xff sont en UTF-16BE (spec PDF 32000-1 § 7.9.2.2).
func derefString(p *string) string {
	if p == nil {
		return ""
	}
	s := *p
	if decoded, err := types.DecodeUTF16String(s); err == nil {
		return decoded
	}
	return s
}

func TestAttach_OverridesFilename(t *testing.T) {
	pdfBytes := makeMinimalPDF(t)
	out, err := Attach(pdfBytes, []byte(minimalCII), AttachOptions{
		Filename: "xrechnung.xml",
	})
	if err != nil {
		t.Fatalf("Attach: %v", err)
	}
	ctx, err := pdfcpuapi.ReadContext(bytes.NewReader(out), nil)
	if err != nil {
		t.Fatalf("re-read output: %v", err)
	}
	af, found := ctx.XRefTable.RootDict.Find("AF")
	if !found {
		t.Fatal("/AF manquant")
	}
	ref := af.(types.Array)[0].(types.IndirectRef)
	fs, _ := ctx.XRefTable.DereferenceDict(ref)
	uf := derefString(fs.StringEntry("UF"))
	f := derefString(fs.StringEntry("F"))
	if !strings.Contains(uf, "xrechnung.xml") && !strings.Contains(f, "xrechnung.xml") {
		t.Errorf("filename attendu xrechnung.xml, obtenu UF=%q F=%q", uf, f)
	}
}

func TestAttach_Idempotent(t *testing.T) {
	pdfBytes := makeMinimalPDF(t)
	out1, err := Attach(pdfBytes, []byte(minimalCII), AttachOptions{})
	if err != nil {
		t.Fatalf("first Attach: %v", err)
	}
	// Ré-attacher sur la sortie doit remplacer, pas dupliquer.
	out2, err := Attach(out1, []byte(minimalCII), AttachOptions{})
	if err != nil {
		t.Fatalf("second Attach: %v", err)
	}
	ctx, err := pdfcpuapi.ReadContext(bytes.NewReader(out2), nil)
	if err != nil {
		t.Fatalf("re-read: %v", err)
	}
	af, _ := ctx.XRefTable.RootDict.Find("AF")
	arr, _ := af.(types.Array)
	if len(arr) != 1 {
		t.Errorf("/AF doit contenir 1 entrée après 2 attach du même filename, obtenu %d", len(arr))
	}
}
