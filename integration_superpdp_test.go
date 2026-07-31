//go:build integration

package facturx

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	pdfcpuapi "github.com/pdfcpu/pdfcpu/pkg/api"
	pdfcpupkg "github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
)

// Test d'intégration : envoie un PDF post-processé par Attach() au validator
// SuperPDP (POST /v1.beta/validation_reports). Vérifie que la spec passe le
// check basique « fichier factur-x.xml trouvé ».
//
// Skippé sans les 3 env vars :
//   SUPERPDP_CLIENT_ID
//   SUPERPDP_CLIENT_SECRET
//   SUPERPDP_ENDPOINT (optionnel, défaut https://api.superpdp.tech)
//
// Exécution : `go test -tags=integration ./...`
func TestIntegration_SuperPDPValidator(t *testing.T) {
	clientID := os.Getenv("SUPERPDP_CLIENT_ID")
	clientSecret := os.Getenv("SUPERPDP_CLIENT_SECRET")
	if clientID == "" || clientSecret == "" {
		t.Skip("SUPERPDP_CLIENT_ID/_SECRET absents — test intégration skippé")
	}
	endpoint := os.Getenv("SUPERPDP_ENDPOINT")
	if endpoint == "" {
		endpoint = "https://api.superpdp.tech"
	}

	// 1. Génère un PDF de base via pdfcpu.
	xRef, err := pdfcpupkg.CreateResourceDictInheritanceDemoXRef()
	if err != nil {
		t.Fatalf("create demo xref: %v", err)
	}
	tmp := t.TempDir() + "/base.pdf"
	if err := pdfcpuapi.CreatePDFFile(xRef, tmp, nil); err != nil {
		t.Fatalf("create pdf: %v", err)
	}
	pdfBytes, err := os.ReadFile(tmp)
	if err != nil {
		t.Fatalf("read base pdf: %v", err)
	}

	// 2. Génère un CII conforme EN 16931 via Generate() puis Attach() dans le PDF.
	xmlBytes, err := Generate(sampleInvoice())
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	out, err := Attach(pdfBytes, xmlBytes, AttachOptions{})
	if err != nil {
		t.Fatalf("Attach: %v", err)
	}

	// 3. Auth OAuth2.
	token, err := getSuperPDPToken(endpoint, clientID, clientSecret)
	if err != nil {
		t.Fatalf("oauth: %v", err)
	}

	// 4. POST vers /v1.beta/validation_reports.
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("file", "facturx.pdf")
	part.Write(out)
	writer.Close()
	req, _ := http.NewRequest("POST", endpoint+"/v1.beta/validation_reports", body)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		t.Fatalf("validate request: %v", err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		t.Fatalf("HTTP %d: %s", resp.StatusCode, string(respBody))
	}

	// 5. Parse & vérifie le rapport.
	var report struct {
		Data []struct {
			IsValid bool   `json:"is_valid"`
			Format  string `json:"format"`
			Error   string `json:"error"`
		} `json:"data"`
	}
	if err := json.Unmarshal(respBody, &report); err != nil {
		t.Fatalf("parse report: %v: %s", err, string(respBody))
	}
	if len(report.Data) == 0 {
		t.Fatal("rapport vide")
	}
	r := report.Data[0]
	t.Logf("SuperPDP report: is_valid=%v format=%s error=%q", r.IsValid, r.Format, r.Error)

	// Critère de succès v0.1.0 : SuperPDP a bien trouvé le factur-x.xml
	// embarqué. Si l'erreur ne mentionne PLUS le nom de fichier absent, on a
	// franchi le check basique. Les erreurs suivantes (détection format,
	// validation XSD/Schematron) portent sur le CONTENU du XML — pas sur
	// notre lib d'embed. Elles seront testables quand v0.4.0 (Generate()) sera
	// livré avec un vrai CII conforme EN 16931.
	if strings.Contains(r.Error, "factur-x.xml") || strings.Contains(r.Error, "xrechnung.xml") {
		t.Errorf("SuperPDP ne trouve toujours pas le XML embarqué : %s", r.Error)
	}
}

func getSuperPDPToken(endpoint, clientID, clientSecret string) (string, error) {
	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("client_id", clientID)
	form.Set("client_secret", clientSecret)
	req, _ := http.NewRequest("POST", endpoint+"/oauth2/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("oauth http %d: %s", resp.StatusCode, string(b))
	}
	var r struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return "", err
	}
	return r.AccessToken, nil
}
