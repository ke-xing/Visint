package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// writeTestCert 生成一张自签名证书并写入 dir，返回证书和私钥路径。
func writeTestCert(t *testing.T, dir string, cn string, serial int64) (string, string) {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(serial),
		Subject:      pkix.Name{CommonName: cn},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}

	certFile := filepath.Join(dir, "cert.pem")
	keyFile := filepath.Join(dir, "key.pem")
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	if err := os.WriteFile(certFile, certPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyFile, keyPEM, 0o600); err != nil {
		t.Fatal(err)
	}

	// 把 mtime 设到未来，保证“文件被替换”能被确定性地检测到
	future := time.Now().Add(2 * time.Second)
	_ = os.Chtimes(certFile, future, future)
	_ = os.Chtimes(keyFile, future, future)
	return certFile, keyFile
}

func leafSerial(t *testing.T, cert *x509.Certificate) int64 {
	t.Helper()
	if cert == nil {
		t.Fatal("nil certificate")
	}
	return cert.SerialNumber.Int64()
}

func TestCertReloaderPicksUpRenewedCert(t *testing.T) {
	dir := t.TempDir()
	certFile, keyFile := writeTestCert(t, dir, "old", 1)

	r, err := newCertReloader(certFile, keyFile)
	if err != nil {
		t.Fatal(err)
	}
	old, err := r.GetCertificate(nil)
	if err != nil {
		t.Fatal(err)
	}
	oldLeaf, err := x509.ParseCertificate(old.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	if got := leafSerial(t, oldLeaf); got != 1 {
		t.Fatalf("initial serial = %d, want 1", got)
	}

	// 模拟续期：覆盖证书文件，重新握手应加载新证书
	writeTestCert(t, dir, "new", 2)
	updated, err := r.GetCertificate(nil)
	if err != nil {
		t.Fatal(err)
	}
	newLeaf, err := x509.ParseCertificate(updated.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	if got := leafSerial(t, newLeaf); got != 2 {
		t.Fatalf("renewed serial = %d, want 2", got)
	}
}

func TestCertReloaderKeepsOldCertOnBrokenFiles(t *testing.T) {
	dir := t.TempDir()
	certFile, keyFile := writeTestCert(t, dir, "old", 1)

	r, err := newCertReloader(certFile, keyFile)
	if err != nil {
		t.Fatal(err)
	}
	old, err := r.GetCertificate(nil)
	if err != nil {
		t.Fatal(err)
	}
	oldLeaf, err := x509.ParseCertificate(old.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}

	// 证书文件损坏时，应继续使用旧证书而不是返回错误
	if err := os.WriteFile(certFile, []byte("broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(2 * time.Second)
	_ = os.Chtimes(certFile, future, future)

	got, err := r.GetCertificate(nil)
	if err != nil {
		t.Fatal(err)
	}
	gotLeaf, err := x509.ParseCertificate(got.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	if serial := leafSerial(t, gotLeaf); serial != leafSerial(t, oldLeaf) {
		t.Fatalf("cert changed to serial %d after broken write, want %d", serial, leafSerial(t, oldLeaf))
	}
}

// TestCertReloaderLiveTLS 通过真实 TLS 握手验证：替换证书文件后，
// 新连接拿到的是新证书（覆盖 tls.NewListener + GetCertificate 整条链路）。
func TestCertReloaderLiveTLS(t *testing.T) {
	dir := t.TempDir()
	certFile, keyFile := writeTestCert(t, dir, "first", 1)

	r, err := newCertReloader(certFile, keyFile)
	if err != nil {
		t.Fatal(err)
	}

	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
		GetCertificate: r.GetCertificate,
		MinVersion:     tls.VersionTLS12,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	served := make(chan error, 1)
	serveOnce := func() {
		conn, err := ln.Accept()
		if err == nil {
			defer conn.Close()
			_, err = conn.Write([]byte("ok"))
		}
		served <- err
	}
	// 第一次握手：应拿到 serial=1
	go serveOnce()
	conn, err := tls.Dial("tcp", ln.Addr().String(), &tls.Config{InsecureSkipVerify: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := <-served; err != nil {
		t.Fatal(err)
	}
	firstSerial := leafSerial(t, conn.ConnectionState().PeerCertificates[0])
	conn.Close()
	if firstSerial != 1 {
		t.Fatalf("first handshake serial = %d, want 1", firstSerial)
	}

	// 模拟续期：覆盖证书文件，再次握手应拿到 serial=2
	writeTestCert(t, dir, "second", 2)
	go serveOnce()
	conn, err = tls.Dial("tcp", ln.Addr().String(), &tls.Config{InsecureSkipVerify: true})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := <-served; err != nil {
		t.Fatal(err)
	}
	secondSerial := leafSerial(t, conn.ConnectionState().PeerCertificates[0])
	if secondSerial != 2 {
		t.Fatalf("second handshake serial = %d, want 2", secondSerial)
	}
}
