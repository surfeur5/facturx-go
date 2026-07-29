package facturx

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	pdfcpuapi "github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// Attach embarque un XML CII dans un PDF existant en tant que fichier associé
// Factur-X. Le PDF de sortie contient les markers /AF (catalog) et
// /AFRelationship (filespec) requis par la spec PDF/A-3 § 6.8.
//
// pdfBytes : bytes du PDF de base (généré par gofpdf, unipdf, chromedp…).
// xmlBytes : XML CII conforme EN 16931 (généré par l'appelant).
//
// Si le PDF de base contient déjà un attachment du même nom, il est remplacé.
// Le PDF résultant n'est pas garanti PDF/A-3 stricte (XMP metadata,
// OutputIntent, fonts embarquées) — c'est la roadmap v0.3.0.
func Attach(pdfBytes, xmlBytes []byte, opts AttachOptions) ([]byte, error) {
	opts.defaults()
	if len(pdfBytes) == 0 {
		return nil, fmt.Errorf("facturx: empty pdf input")
	}
	if len(xmlBytes) == 0 {
		return nil, fmt.Errorf("facturx: empty xml input")
	}

	ctx, err := pdfcpuapi.ReadContext(bytes.NewReader(pdfBytes), nil)
	if err != nil {
		return nil, fmt.Errorf("facturx: read pdf: %w", err)
	}

	// Idempotence : nettoie toute référence /AF existante pointant sur un
	// filespec avec ce nom AVANT de supprimer l'attachment (sinon la ref /AF
	// pointerait sur un objet fantôme après RemoveAttachment).
	removeStaleAFRef(ctx.XRefTable, opts.Filename)

	// Supprime toute pièce jointe préexistante avec le même nom (idempotence).
	// L'erreur est ignorée — si aucun attachment ne match, tant mieux.
	_, _ = ctx.RemoveAttachment(model.Attachment{ID: opts.Filename})

	// Embed le XML via l'API standard pdfcpu. Ça crée le filespec + le stream
	// embarqué + l'entrée dans /Names/EmbeddedFiles. Il manquera juste /AF
	// dans le catalog et /AFRelationship sur le filespec.
	now := time.Now()
	attachment := model.Attachment{
		Reader:   bytes.NewReader(xmlBytes),
		ID:       opts.Filename,
		FileName: opts.Filename,
		Desc:     opts.Description,
		ModTime:  &now,
	}
	if err := ctx.AddAttachment(attachment, false); err != nil {
		return nil, fmt.Errorf("facturx: add attachment: %w", err)
	}

	// Retrouve la référence indirecte au filespec fraîchement inséré.
	filespecRef, filespecDict, err := findFilespec(ctx, opts.Filename)
	if err != nil {
		return nil, fmt.Errorf("facturx: locate filespec: %w", err)
	}

	// /AFRelationship sur le filespec (§ 6.8.4 PDF/A-3).
	filespecDict.Update("AFRelationship", types.Name(string(opts.Relationship)))

	// /Subtype sur l'embedded file stream (§ 6.8.3 PDF/A-3).
	// Le MIME type est encodé avec les slashes échappés en hex (#2F pour /).
	subtypeMIME := strings.ReplaceAll(opts.MimeType, "/", "#2F")
	if ef, found := filespecDict.Find("EF"); found {
		efDict, ok := ef.(types.Dict)
		if ok {
			for _, key := range []string{"F", "UF"} {
				ref, found := efDict.Find(key)
				if !found {
					continue
				}
				if err := setStreamSubtype(ctx.XRefTable, ref, subtypeMIME); err != nil {
					return nil, fmt.Errorf("facturx: set stream subtype: %w", err)
				}
			}
		}
	}

	// /AF sur le catalog (§ 6.8.5 PDF/A-3).
	rootDict := ctx.XRefTable.RootDict
	var afArray types.Array
	if existing, found := rootDict.Find("AF"); found {
		if arr, ok := existing.(types.Array); ok {
			afArray = arr
		}
	}
	// Idempotence : ne pas dupliquer si la référence est déjà présente.
	alreadyPresent := false
	for _, o := range afArray {
		if ref, ok := o.(types.IndirectRef); ok {
			if ref.ObjectNumber == filespecRef.ObjectNumber &&
				ref.GenerationNumber == filespecRef.GenerationNumber {
				alreadyPresent = true
				break
			}
		}
	}
	if !alreadyPresent {
		afArray = append(afArray, filespecRef)
	}
	rootDict.Update("AF", afArray)

	var out bytes.Buffer
	if err := pdfcpuapi.WriteContext(ctx, &out); err != nil {
		return nil, fmt.Errorf("facturx: write pdf: %w", err)
	}
	return out.Bytes(), nil
}

// findFilespec retourne la référence indirecte et le dict du filespec
// correspondant au fichier dont le nom (ID name tree) est filename.
func findFilespec(ctx *model.Context, filename string) (types.IndirectRef, types.Dict, error) {
	_, obj, err := ctx.SearchEmbeddedFilesNameTreeNodeByContent(filename)
	if err != nil {
		return types.IndirectRef{}, nil, err
	}
	if obj == nil {
		return types.IndirectRef{}, nil, fmt.Errorf("filespec %q not found", filename)
	}
	ref, ok := obj.(types.IndirectRef)
	if !ok {
		return types.IndirectRef{}, nil, fmt.Errorf("filespec %q is not an indirect reference (got %T)", filename, obj)
	}
	dict, err := ctx.XRefTable.DereferenceDict(ref)
	if err != nil {
		return types.IndirectRef{}, nil, fmt.Errorf("dereference filespec: %w", err)
	}
	return ref, dict, nil
}

// removeStaleAFRef supprime du tableau /AF du catalog toute référence indirecte
// pointant sur un filespec dont /UF ou /F correspond à filename. Utile pour
// garder /AF cohérent quand un attachment est remplacé.
func removeStaleAFRef(xt *model.XRefTable, filename string) {
	if xt == nil || xt.RootDict == nil {
		return
	}
	existing, found := xt.RootDict.Find("AF")
	if !found {
		return
	}
	arr, ok := existing.(types.Array)
	if !ok {
		return
	}
	kept := make(types.Array, 0, len(arr))
	for _, o := range arr {
		ref, ok := o.(types.IndirectRef)
		if !ok {
			kept = append(kept, o)
			continue
		}
		d, err := xt.DereferenceDict(ref)
		if err != nil || d == nil {
			// Ref cassée : on jette.
			continue
		}
		if filespecNameMatches(d, filename) {
			continue
		}
		kept = append(kept, o)
	}
	if len(kept) == 0 {
		xt.RootDict.Delete("AF")
		return
	}
	xt.RootDict.Update("AF", kept)
}

// filespecNameMatches teste si le filespec référence filename via /UF ou /F.
// Les strings PDF peuvent être en UTF-16BE (BOM \xfe\xff) ou PDFDocEncoding.
func filespecNameMatches(d types.Dict, filename string) bool {
	for _, key := range []string{"UF", "F"} {
		p := d.StringEntry(key)
		if p == nil {
			continue
		}
		if decodePDFString(*p) == filename {
			return true
		}
	}
	return false
}

// decodePDFString retourne la représentation Go d'une string PDF, décodant
// l'UTF-16BE si le BOM est présent.
func decodePDFString(s string) string {
	if decoded, err := types.DecodeUTF16String(s); err == nil {
		return decoded
	}
	return s
}

// setStreamSubtype pose l'entrée /Subtype (mime type encodé) sur le stream
// dictionnaire pointé par ref. Requis par PDF/A-3 § 6.8.3.
func setStreamSubtype(xt *model.XRefTable, ref types.Object, subtype string) error {
	sd, _, err := xt.DereferenceStreamDict(ref)
	if err != nil {
		return err
	}
	if sd == nil {
		return nil
	}
	sd.Dict.Update("Subtype", types.Name(subtype))
	return nil
}
