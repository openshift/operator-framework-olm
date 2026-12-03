package specs

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"time"

	configv1 "github.com/openshift/api/config/v1"
)

type tls12CipherProfile struct {
	ids       []uint16
	namesByID map[uint16]string
}

func mapTLS12CipherProfile(cipherNames []string) (tls12CipherProfile, error) {
	intermediateTLS13CipherNames := map[string]struct{}{
		"TLS_AES_128_GCM_SHA256":       {},
		"TLS_AES_256_GCM_SHA384":       {},
		"TLS_CHACHA20_POLY1305_SHA256": {},
	}
	intermediateTLS12CipherIDs := map[string]uint16{
		"ECDHE-ECDSA-AES128-GCM-SHA256": tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
		"ECDHE-RSA-AES128-GCM-SHA256":   tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
		"ECDHE-ECDSA-AES256-GCM-SHA384": tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
		"ECDHE-RSA-AES256-GCM-SHA384":   tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
		"ECDHE-ECDSA-CHACHA20-POLY1305": tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256,
		"ECDHE-RSA-CHACHA20-POLY1305":   tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256,
	}

	profile := tls12CipherProfile{
		ids:       make([]uint16, 0, len(cipherNames)),
		namesByID: make(map[uint16]string, len(cipherNames)),
	}
	for _, cipherName := range cipherNames {
		if _, isTLS13Only := intermediateTLS13CipherNames[cipherName]; isTLS13Only {
			continue
		}

		cipherID, ok := intermediateTLS12CipherIDs[cipherName]
		if !ok {
			return tls12CipherProfile{}, fmt.Errorf("intermediate profile contains unknown TLS 1.2 cipher %q", cipherName)
		}
		if previousName, duplicate := profile.namesByID[cipherID]; duplicate {
			return tls12CipherProfile{}, fmt.Errorf("intermediate profile ciphers %q and %q map to duplicate ID %#04x", previousName, cipherName, cipherID)
		}

		profile.ids = append(profile.ids, cipherID)
		profile.namesByID[cipherID] = cipherName
	}
	if len(profile.ids) == 0 {
		return tls12CipherProfile{}, errors.New("intermediate profile contains no supported TLS 1.2 ciphers")
	}
	return profile, nil
}

func intermediateTLS12Profile() (tls12CipherProfile, error) {
	profile, ok := configv1.TLSProfiles[configv1.TLSProfileIntermediateType]
	if !ok || profile == nil {
		return tls12CipherProfile{}, errors.New("intermediate TLS profile is missing")
	}
	return mapTLS12CipherProfile(profile.Ciphers)
}

func supportedTLS12CipherIDs() []uint16 {
	var ids []uint16
	for _, cipherSuite := range tls.CipherSuites() {
		for _, version := range cipherSuite.SupportedVersions {
			if version == tls.VersionTLS12 {
				ids = append(ids, cipherSuite.ID)
				break
			}
		}
	}
	return ids
}

type tlsProbeStage string

const (
	tlsProbeStageContext   tlsProbeStage = "context"
	tlsProbeStageTCP       tlsProbeStage = "tcp"
	tlsProbeStageHandshake tlsProbeStage = "handshake"
	tlsProbeStageTimeout   tlsProbeStage = "timeout"

	// crypto/tls exports AlertError but not the TLS alert number constants.
	tlsAlertProtocolVersion tls.AlertError = 70
)

type tlsProbeError struct {
	stage tlsProbeStage
	err   error
}

func (e *tlsProbeError) Error() string {
	return fmt.Sprintf("%s stage failed: %v", e.stage, e.err)
}

func (e *tlsProbeError) Unwrap() error {
	return e.err
}

func newTLSProbeError(ctx context.Context, stage tlsProbeStage, err error) error {
	if contextErr := ctx.Err(); contextErr != nil {
		if errors.Is(contextErr, context.DeadlineExceeded) {
			return &tlsProbeError{stage: tlsProbeStageTimeout, err: contextErr}
		}
		return &tlsProbeError{stage: tlsProbeStageContext, err: contextErr}
	}
	return &tlsProbeError{stage: stage, err: err}
}

func isTLSProtocolVersionRejection(err error) bool {
	var probeErr *tlsProbeError
	if !errors.As(err, &probeErr) || probeErr.stage != tlsProbeStageHandshake {
		return false
	}
	var networkErr *net.OpError
	if !errors.As(probeErr.err, &networkErr) || networkErr.Op != "remote error" {
		return false
	}
	// crypto/tls represents a received TCP alert with its unexported alert type,
	// so compare its canonical text with the exported AlertError equivalent.
	return networkErr.Err.Error() == tlsAlertProtocolVersion.Error()
}

func probeTLSConnection(
	ctx context.Context,
	address string,
	serverName string,
	minVersion uint16,
	maxVersion uint16,
	cipherSuites []uint16,
	clientCertificate *tls.Certificate,
	timeout time.Duration,
) (tls.ConnectionState, error) {
	probeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	rawConn, err := (&net.Dialer{}).DialContext(probeCtx, "tcp", address)
	if err != nil {
		return tls.ConnectionState{}, newTLSProbeError(probeCtx, tlsProbeStageTCP, err)
	}

	tlsConfig := &tls.Config{
		ServerName:         serverName,
		MinVersion:         minVersion,
		MaxVersion:         maxVersion,
		CipherSuites:       cipherSuites,
		InsecureSkipVerify: true, //nolint:gosec // G402: preserve the previous probe and curl -k semantics; certificate trust is outside this TLS-profile test.
	}
	if clientCertificate != nil {
		tlsConfig.Certificates = []tls.Certificate{*clientCertificate}
	}

	tlsConn := tls.Client(rawConn, tlsConfig)
	defer func() { _ = tlsConn.Close() }()

	if err := tlsConn.HandshakeContext(probeCtx); err != nil {
		return tls.ConnectionState{}, newTLSProbeError(probeCtx, tlsProbeStageHandshake, err)
	}
	return tlsConn.ConnectionState(), nil
}

func validateIntermediateTLS12(state tls.ConnectionState, profile tls12CipherProfile) error {
	if !state.HandshakeComplete {
		return errors.New("TLS handshake did not complete")
	}
	if state.Version != tls.VersionTLS12 {
		return fmt.Errorf("negotiated wrong protocol %s, expected TLS 1.2", tls.VersionName(state.Version))
	}
	if _, ok := profile.namesByID[state.CipherSuite]; !ok {
		return fmt.Errorf("negotiated cipher %s (%#04x) outside the Intermediate profile", tls.CipherSuiteName(state.CipherSuite), state.CipherSuite)
	}
	return nil
}

func tlsConnectionSummary(state tls.ConnectionState) string {
	if !state.HandshakeComplete {
		return "handshake_complete=false"
	}
	return fmt.Sprintf(
		"handshake_complete=true, protocol=%s, cipher=%s (%#04x), server_name=%q",
		tls.VersionName(state.Version),
		tls.CipherSuiteName(state.CipherSuite),
		state.CipherSuite,
		state.ServerName,
	)
}
