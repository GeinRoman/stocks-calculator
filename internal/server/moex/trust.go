package moex

import (
	"crypto/x509"
	"embed"
	"encoding/pem"
	"fmt"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed certs
var embeddedAuthorities embed.FS

// trustRoots extends a copy of the supplied system roots without changing
// system-wide trust. Invalid embedded certificates fail startup.
func trustRoots(system *x509.CertPool, files fs.FS) (*x509.CertPool, error) {
	if system == nil {
		return nil, fmt.Errorf("system certificate pool is unavailable")
	}
	pool := system.Clone()
	entries, err := fs.ReadDir(files, "certs")
	if err != nil {
		return nil, fmt.Errorf("read MOEX certificate directory: %w", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".pem") {
			continue
		}
		data, err := fs.ReadFile(files, "certs/"+entry.Name())
		if err != nil {
			return nil, fmt.Errorf("read MOEX certificate %s: %w", entry.Name(), err)
		}
		count := 0
		for len(strings.TrimSpace(string(data))) > 0 {
			block, rest := pem.Decode(data)
			if block == nil || block.Type != "CERTIFICATE" || len(block.Headers) != 0 {
				return nil, fmt.Errorf("invalid MOEX CA certificate %s", entry.Name())
			}
			cert, err := x509.ParseCertificate(block.Bytes)
			if err != nil || !cert.IsCA || cert.KeyUsage&x509.KeyUsageCertSign == 0 {
				return nil, fmt.Errorf("invalid MOEX CA certificate %s", entry.Name())
			}
			pool.AddCert(cert)
			count++
			data = rest
		}
		if count == 0 {
			return nil, fmt.Errorf("empty MOEX CA certificate %s", entry.Name())
		}
	}
	return pool, nil
}

func checkMOEXRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return fmt.Errorf("too many MOEX redirects")
	}
	if req.URL.Scheme != "https" || req.URL.Hostname() != "iss.moex.com" ||
		(req.URL.Port() != "" && req.URL.Port() != "443") || req.URL.User != nil {
		return fmt.Errorf("MOEX redirect to an untrusted destination")
	}
	return nil
}
