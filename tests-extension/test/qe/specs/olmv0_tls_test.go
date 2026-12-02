package specs

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

func TestIntermediateTLS12Profile(t *testing.T) {
	t.Parallel()

	profile, err := intermediateTLS12Profile()
	if err != nil {
		t.Fatalf("unexpected mapping error: %v", err)
	}

	expected := map[string]uint16{
		"ECDHE-ECDSA-AES128-GCM-SHA256": tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
		"ECDHE-RSA-AES128-GCM-SHA256":   tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
		"ECDHE-ECDSA-AES256-GCM-SHA384": tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
		"ECDHE-RSA-AES256-GCM-SHA384":   tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
		"ECDHE-ECDSA-CHACHA20-POLY1305": tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256,
		"ECDHE-RSA-CHACHA20-POLY1305":   tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256,
	}
	if len(profile.ids) != len(expected) {
		t.Fatalf("got %d TLS 1.2 cipher IDs, want %d: %v", len(profile.ids), len(expected), profile.ids)
	}
	for cipherName, cipherID := range expected {
		if gotName := profile.namesByID[cipherID]; gotName != cipherName {
			t.Errorf("cipher ID %#04x maps to %q, want %q", cipherID, gotName, cipherName)
		}
		if !slices.Contains(profile.ids, cipherID) {
			t.Errorf("cipher ID %#04x for %q is missing from configured IDs", cipherID, cipherName)
		}
	}
}

func TestMapTLS12CipherProfileRejectsUnknownCipher(t *testing.T) {
	t.Parallel()

	_, err := mapTLS12CipherProfile([]string{
		"TLS_AES_128_GCM_SHA256",
		"ECDHE-RSA-AES128-GCM-SHA256",
		"UNKNOWN-TLS12-CIPHER",
	})
	if err == nil {
		t.Fatal("expected unknown TLS 1.2 cipher to fail closed")
	}
}

func TestValidateIntermediateTLS12(t *testing.T) {
	t.Parallel()

	profile, err := intermediateTLS12Profile()
	if err != nil {
		t.Fatalf("unexpected mapping error: %v", err)
	}

	tests := []struct {
		name    string
		state   tls.ConnectionState
		wantErr bool
	}{
		{
			name: "valid",
			state: tls.ConnectionState{
				HandshakeComplete: true,
				Version:           tls.VersionTLS12,
				CipherSuite:       tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
			},
		},
		{
			name:    "incomplete handshake",
			state:   tls.ConnectionState{},
			wantErr: true,
		},
		{
			name: "wrong protocol",
			state: tls.ConnectionState{
				HandshakeComplete: true,
				Version:           tls.VersionTLS13,
				CipherSuite:       tls.TLS_AES_128_GCM_SHA256,
			},
			wantErr: true,
		},
		{
			name: "off-profile cipher",
			state: tls.ConnectionState{
				HandshakeComplete: true,
				Version:           tls.VersionTLS12,
				CipherSuite:       tls.TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA,
			},
			wantErr: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateIntermediateTLS12(test.state, profile)
			if (err != nil) != test.wantErr {
				t.Fatalf("validateIntermediateTLS12() error = %v, wantErr %t", err, test.wantErr)
			}
		})
	}
}

func TestProbeTLSConnectionClassifiesModernProtocolRejection(t *testing.T) {
	t.Parallel()

	serverName := "route.example.test"
	seenServerName := make(chan string, 1)
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.TLS = &tls.Config{
		MinVersion: tls.VersionTLS13,
		MaxVersion: tls.VersionTLS13,
		GetConfigForClient: func(hello *tls.ClientHelloInfo) (*tls.Config, error) {
			select {
			case seenServerName <- hello.ServerName:
			default:
			}
			return nil, nil
		},
	}
	server.StartTLS()
	defer server.Close()

	tls13State, err := probeTLSConnection(
		context.Background(),
		server.Listener.Addr().String(),
		serverName,
		tls.VersionTLS13,
		tls.VersionTLS13,
		nil,
		nil,
		time.Second,
	)
	if err != nil {
		t.Fatalf("TLS 1.3 readiness probe failed: %v", err)
	}
	if tls13State.Version != tls.VersionTLS13 {
		t.Fatalf("negotiated version = %s, want TLS 1.3", tls.VersionName(tls13State.Version))
	}
	select {
	case gotServerName := <-seenServerName:
		if gotServerName != serverName {
			t.Fatalf("SNI = %q, want %q", gotServerName, serverName)
		}
	case <-time.After(time.Second):
		t.Fatal("server did not observe client SNI")
	}

	_, err = probeTLSConnection(
		context.Background(),
		server.Listener.Addr().String(),
		serverName,
		tls.VersionTLS12,
		tls.VersionTLS12,
		supportedTLS12CipherIDs(),
		nil,
		time.Second,
	)
	if !isTLSProtocolVersionRejection(err) {
		t.Fatalf("TLS 1.2 error = %v, want handshake-stage protocol rejection", err)
	}
}

func TestProbeTLSConnectionUsesOptionalClientCertificate(t *testing.T) {
	t.Parallel()

	server := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.TLS = &tls.Config{
		MinVersion: tls.VersionTLS12,
		MaxVersion: tls.VersionTLS12,
		ClientAuth: tls.RequireAnyClientCert,
	}
	server.StartTLS()
	defer server.Close()

	_, err := probeTLSConnection(
		context.Background(),
		server.Listener.Addr().String(),
		"route.example.test",
		tls.VersionTLS12,
		tls.VersionTLS12,
		supportedTLS12CipherIDs(),
		nil,
		time.Second,
	)
	if err == nil {
		t.Fatal("expected certificate-less TLS handshake to fail")
	}

	clientCertificate := newTestClientCertificate(t)
	state, err := probeTLSConnection(
		context.Background(),
		server.Listener.Addr().String(),
		"route.example.test",
		tls.VersionTLS12,
		tls.VersionTLS12,
		supportedTLS12CipherIDs(),
		&clientCertificate,
		time.Second,
	)
	if err != nil {
		t.Fatalf("TLS handshake with client certificate failed: %v", err)
	}
	if !state.HandshakeComplete || state.Version != tls.VersionTLS12 {
		t.Fatalf("connection state = %+v, want completed TLS 1.2 handshake", state)
	}
}

func newTestClientCertificate(t *testing.T) tls.Certificate {
	t.Helper()

	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate client key: %v", err)
	}
	now := time.Now()
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		NotBefore:    now.Add(-time.Minute),
		NotAfter:     now.Add(time.Minute),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	certificateDER, err := x509.CreateCertificate(rand.Reader, template, template, &privateKey.PublicKey, privateKey)
	if err != nil {
		t.Fatalf("create client certificate: %v", err)
	}
	return tls.Certificate{
		Certificate: [][]byte{certificateDER},
		PrivateKey:  privateKey,
	}
}

func TestDoesNotClassifyOtherTLSAlertAsProtocolVersionRejection(t *testing.T) {
	t.Parallel()

	err := &tlsProbeError{
		stage: tlsProbeStageHandshake,
		err: &net.OpError{
			Op:  "remote error",
			Err: tls.AlertError(40), // handshake_failure
		},
	}
	if isTLSProtocolVersionRejection(err) {
		t.Fatalf("non-protocol TLS alert was incorrectly classified as a protocol-version rejection: %v", err)
	}
}

func TestProbeTLSConnectionDoesNotClassifyTCPFailureAsRejection(t *testing.T) {
	t.Parallel()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatalf("close listener: %v", err)
	}

	_, err = probeTLSConnection(
		context.Background(),
		address,
		"route.example.test",
		tls.VersionTLS12,
		tls.VersionTLS12,
		supportedTLS12CipherIDs(),
		nil,
		time.Second,
	)
	if err == nil {
		t.Fatal("expected TCP connection failure")
	}
	if isTLSProtocolVersionRejection(err) {
		t.Fatalf("TCP failure was incorrectly classified as TLS rejection: %v", err)
	}
	var probeErr *tlsProbeError
	if !errors.As(err, &probeErr) || probeErr.stage != tlsProbeStageTCP {
		t.Fatalf("probe error = %v, want TCP stage", err)
	}
}

func TestProbeTLSConnectionDoesNotClassifyAbruptCloseAsRejection(t *testing.T) {
	t.Parallel()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer func() { _ = listener.Close() }()

	accepted := make(chan struct{})
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr == nil {
			_ = conn.Close()
			close(accepted)
		}
	}()

	_, err = probeTLSConnection(
		context.Background(),
		listener.Addr().String(),
		"route.example.test",
		tls.VersionTLS12,
		tls.VersionTLS12,
		supportedTLS12CipherIDs(),
		nil,
		time.Second,
	)
	select {
	case <-accepted:
	case <-time.After(time.Second):
		t.Fatal("server did not accept probe connection")
	}
	if err == nil {
		t.Fatal("expected abrupt TLS handshake close")
	}
	if isTLSProtocolVersionRejection(err) {
		t.Fatalf("abrupt close was incorrectly classified as server TLS rejection: %v", err)
	}
	var probeErr *tlsProbeError
	if !errors.As(err, &probeErr) || probeErr.stage != tlsProbeStageHandshake {
		t.Fatalf("probe error = %v, want handshake stage", err)
	}
}

func TestProbeTLSConnectionDoesNotClassifyTimeoutAsRejection(t *testing.T) {
	t.Parallel()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer func() { _ = listener.Close() }()

	accepted := make(chan net.Conn, 1)
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr == nil {
			accepted <- conn
		}
	}()

	_, err = probeTLSConnection(
		context.Background(),
		listener.Addr().String(),
		"route.example.test",
		tls.VersionTLS12,
		tls.VersionTLS12,
		supportedTLS12CipherIDs(),
		nil,
		50*time.Millisecond,
	)
	select {
	case conn := <-accepted:
		_ = conn.Close()
	case <-time.After(time.Second):
		t.Fatal("server did not accept probe connection")
	}
	if err == nil {
		t.Fatal("expected TLS handshake timeout")
	}
	if isTLSProtocolVersionRejection(err) {
		t.Fatalf("timeout was incorrectly classified as TLS rejection: %v", err)
	}
	var probeErr *tlsProbeError
	if !errors.As(err, &probeErr) || probeErr.stage != tlsProbeStageTimeout {
		t.Fatalf("probe error = %v, want timeout stage", err)
	}
}
