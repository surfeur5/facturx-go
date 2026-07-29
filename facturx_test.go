package facturx

import (
	"errors"
	"testing"
)

// TestAttachOptionsDefaults vérifie que les valeurs par défaut sont bien
// alignées sur la spec Factur-X (nom de fichier attendu, relation Alternative,
// profil EN 16931, mime type XML).
func TestAttachOptionsDefaults(t *testing.T) {
	var o AttachOptions
	o.defaults()

	if o.Filename != "factur-x.xml" {
		t.Errorf("filename par défaut: attendu factur-x.xml, obtenu %q", o.Filename)
	}
	if o.Relationship != RelationshipAlternative {
		t.Errorf("relationship par défaut: attendu Alternative, obtenu %q", o.Relationship)
	}
	if o.ConformanceLevel != LevelEN16931 {
		t.Errorf("conformance par défaut: attendu EN 16931, obtenu %q", o.ConformanceLevel)
	}
	if o.MimeType != "application/xml" {
		t.Errorf("mime par défaut: attendu application/xml, obtenu %q", o.MimeType)
	}
}

// TestNotYetImplemented documente que les fonctions publiques retournent
// ErrNotImplemented tant que le MVP n'est pas livré. Ce test sera modifié
// au fur et à mesure de l'implémentation.
func TestNotYetImplemented(t *testing.T) {
	if _, err := Attach(nil, nil, AttachOptions{}); !errors.Is(err, ErrNotImplemented) {
		t.Errorf("Attach: attendu ErrNotImplemented, obtenu %v", err)
	}
	if _, err := Extract(nil); !errors.Is(err, ErrNotImplemented) {
		t.Errorf("Extract: attendu ErrNotImplemented, obtenu %v", err)
	}
	if _, err := Validate(nil); !errors.Is(err, ErrNotImplemented) {
		t.Errorf("Validate: attendu ErrNotImplemented, obtenu %v", err)
	}
}
