package main

import (
	"crypto/tls"
	"log"
	"os"
	"sync"
	"time"
)

// certReloader 在证书文件更新时自动重新加载 TLS 证书，
// 使得 Let's Encrypt 自动续期后无需重启进程即可生效。
type certReloader struct {
	certFile string
	keyFile  string

	mu          sync.Mutex
	cert        *tls.Certificate
	certModTime time.Time
	keyModTime  time.Time

	lastFailCertMod time.Time
	lastFailKeyMod  time.Time
}

// newCertReloader 加载初始证书并返回 reloader。
func newCertReloader(certFile, keyFile string) (*certReloader, error) {
	r := &certReloader{certFile: certFile, keyFile: keyFile}
	if _, err := r.load(); err != nil {
		return nil, err
	}
	return r, nil
}

// GetCertificate 实现 tls.Config.GetCertificate：每次 TLS 握手时检查证书文件
// 是否更新（Let's Encrypt 续期会替换文件），有变化则重新加载；
// 加载失败时沿用旧证书，避免服务中断。
func (r *certReloader) GetCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	certInfo, err := os.Stat(r.certFile)
	if err != nil {
		return r.cert, nil
	}
	keyInfo, err := os.Stat(r.keyFile)
	if err != nil {
		return r.cert, nil
	}

	if certInfo.ModTime().Equal(r.certModTime) && keyInfo.ModTime().Equal(r.keyModTime) {
		return r.cert, nil
	}

	if cert, loadErr := r.load(); loadErr == nil {
		log.Printf("[cert] reloaded certificate: %s", r.certFile)
		return cert, nil
	} else if !certInfo.ModTime().Equal(r.lastFailCertMod) || !keyInfo.ModTime().Equal(r.lastFailKeyMod) {
		// 同一组文件只报一次错，避免续期原子替换的短暂窗口期内刷屏
		log.Printf("[cert] certificate reload failed, keeping the old one: %v", loadErr)
		r.lastFailCertMod = certInfo.ModTime()
		r.lastFailKeyMod = keyInfo.ModTime()
	}
	return r.cert, nil
}

func (r *certReloader) load() (*tls.Certificate, error) {
	cert, err := tls.LoadX509KeyPair(r.certFile, r.keyFile)
	if err != nil {
		return nil, err
	}
	r.cert = &cert
	if info, err := os.Stat(r.certFile); err == nil {
		r.certModTime = info.ModTime()
	}
	if info, err := os.Stat(r.keyFile); err == nil {
		r.keyModTime = info.ModTime()
	}
	return r.cert, nil
}
