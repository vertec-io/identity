package identity

import (
	"crypto/tls"
	"crypto/x509"
	"sync"
	"testing"
)

// GetConfigForClient runs on every server handshake against the one shared listener config,
// while other goroutines clone that config. It must hand back the current CA pool without
// writing the shared config (go test -race reports the write otherwise).
func TestGetConfigForClientDoesNotWriteSharedConfig(t *testing.T) {
	pool := x509.NewCertPool()
	id := &ID{ca: pool}
	shared := &tls.Config{}
	shared.GetConfigForClient = func(info *tls.ClientHelloInfo) (*tls.Config, error) {
		return id.GetConfigForClient(shared, info)
	}

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			cfg, err := shared.GetConfigForClient(&tls.ClientHelloInfo{})
			if err != nil {
				t.Error(err)
				return
			}
			if cfg == shared {
				t.Error("returned the shared config")
			}
			if cfg.RootCAs != pool {
				t.Error("returned config does not carry the identity CA pool")
			}
		}()
		go func() {
			defer wg.Done()
			_ = shared.Clone()
		}()
	}
	wg.Wait()

	if shared.RootCAs != nil {
		t.Error("shared config was written")
	}
}
