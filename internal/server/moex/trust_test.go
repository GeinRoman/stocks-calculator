package moex

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/require"
)

func TestEmbeddedMOEXRootFingerprint(t *testing.T) {
	data, err := embeddedAuthorities.ReadFile("certs/russian-trusted-root-ca.pem")
	require.NoError(t, err)
	block, rest := pem.Decode(data)
	require.NotNil(t, block)
	require.Empty(t, rest)
	sum := sha256.Sum256(block.Bytes)
	require.Equal(t, "d26d2d0231b7c39f92cc738512ba54103519e4405d68b5bd703e9788ca8ecf31", hex.EncodeToString(sum[:]))
}

func testAuthority(t *testing.T) (*x509.Certificate, *ecdsa.PrivateKey, []byte) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test CA"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	require.NoError(t, err)
	cert, err := x509.ParseCertificate(der)
	require.NoError(t, err)
	return cert, key, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}

func TestTrustRootsAndTLSVerification(t *testing.T) {
	ca, key, caPEM := testAuthority(t)
	systemCA, _, _ := testAuthority(t)
	system := x509.NewCertPool()
	system.AddCert(systemCA)
	files := fstest.MapFS{"certs/test.pem": {Data: caPEM}}
	roots, err := trustRoots(system, files)
	require.NoError(t, err)
	require.Len(t, system.Subjects(), 1)
	require.Len(t, roots.Subjects(), 2)

	leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	leaf := &x509.Certificate{SerialNumber: big.NewInt(2), NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		DNSNames: []string{"localhost"}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	leafDER, err := x509.CreateCertificate(rand.Reader, leaf, ca, &leafKey.PublicKey, key)
	require.NoError(t, err)
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	server.TLS = &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{leafDER}, PrivateKey: leafKey}}}
	server.StartTLS()
	t.Cleanup(server.Close)
	_, port, err := net.SplitHostPort(server.Listener.Addr().String())
	require.NoError(t, err)
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}}}
	resp, err := client.Get("https://localhost:" + port)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	_, err = client.Get(server.URL) // Certificate is for localhost, not 127.0.0.1.
	require.ErrorContains(t, err, "certificate")
	untrusted := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: system}}}
	_, err = untrusted.Get("https://localhost:" + port)
	require.ErrorContains(t, err, "unknown authority")
}

func TestTrustRootsRejectsMalformedCertificates(t *testing.T) {
	_, err := trustRoots(nil, fstest.MapFS{})
	require.Error(t, err)
	for _, contents := range []string{"", "not a certificate", "-----BEGIN PRIVATE KEY-----\nYWJj\n-----END PRIVATE KEY-----"} {
		_, err := trustRoots(x509.NewCertPool(), fstest.MapFS{"certs/test.pem": {Data: []byte(contents)}})
		require.Error(t, err)
	}
}

func TestMOEXRedirectPolicy(t *testing.T) {
	for _, tc := range []struct {
		target string
		ok     bool
	}{
		{"https://iss.moex.com/iss/securities.json", true},
		{"https://iss.moex.com:443/iss/", true},
		{"http://iss.moex.com/iss/", false},
		{"https://iss.moex.com:444/iss/", false},
		{"https://iss.moex.com.evil.example/", false},
		{"https://user@iss.moex.com/", false},
	} {
		t.Run(tc.target, func(t *testing.T) {
			u, err := url.Parse(tc.target)
			require.NoError(t, err)
			err = checkMOEXRedirect(&http.Request{URL: u}, []*http.Request{{}})
			if tc.ok {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
	u, err := url.Parse("https://iss.moex.com/")
	require.NoError(t, err)
	require.Error(t, checkMOEXRedirect(&http.Request{URL: u}, make([]*http.Request, 10)))
}
