// Package roots gives Envoy the certificate authorities that this system trusts.
package roots

import (
	"crypto/x509"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// files are the places where systems keep the list.
var files = []string{
	"/etc/ssl/certs/ca-certificates.crt",                // Debian, Alpine and the images of F12
	"/etc/pki/tls/certs/ca-bundle.crt",                  // older Red Hat
	"/etc/pki/ca-trust/extracted/pem/tls-ca-bundle.pem", // Red Hat
	"/etc/ssl/cert.pem",                                 // macOS
}

// File is what Envoy reads. The settings name it, so it is the same on every host.
func File(runDir string) string { return filepath.Join(runDir, "authorities.pem") }

// Place copies the list to File, which must happen before Envoy gets settings that name it.
func Place(runDir string) error {
	pem, err := find()
	if err != nil {
		return err
	}
	next := File(runDir) + ".new"
	if err := os.WriteFile(next, pem, 0o600); err != nil {
		return err
	}
	return os.Rename(next, File(runDir))
}

// find returns the list as PEM. SSL_CERT_FILE names another file, as for most programs.
func find() ([]byte, error) {
	if own := os.Getenv("SSL_CERT_FILE"); own != "" {
		return read(own)
	}
	for _, f := range files {
		if pem, err := read(f); !errors.Is(err, fs.ErrNotExist) {
			return pem, err
		}
	}
	return nil, errors.New("this system has no list of trusted certificate authorities; set SSL_CERT_FILE to one")
}

// read makes sure that there is something in the file: with an unusable list, Envoy refuses the settings.
func read(file string) ([]byte, error) {
	pem, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	if !x509.NewCertPool().AppendCertsFromPEM(pem) {
		return nil, errors.New(file + " contains no certificate")
	}
	return pem, nil
}
