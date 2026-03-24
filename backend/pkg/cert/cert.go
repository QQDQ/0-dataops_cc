package cert

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
)

// TlsConfigurationOptions TLS 配置选项
type TlsConfigurationOptions struct {
	SkipCertVerify   bool   `json:"insecureSkipVerify"`
	CertificationRaw string `json:"certificationRaw"`
	PrivateKeyRaw    string `json:"privateKeyRaw"`
	RootCARaw        string `json:"rootCARaw"`

	rawCABytes   []byte
	rawCertBytes []byte
	rawKeyBytes  []byte
}

// GenTLSConfig 生成 TLS 配置
func GenTLSConfig(opts *TlsConfigurationOptions) (*tls.Config, error) {
	if opts == nil {
		return nil, nil
	}

	err := genTlsConfigurationOptions(opts)
	if err != nil {
		return nil, err
	}

	tc, err := generateTLSForClient(opts)
	if err != nil {
		return nil, err
	}
	return tc, nil
}

// genTlsConfigurationOptions 解码 Base64 编码的证书
func genTlsConfigurationOptions(opts *TlsConfigurationOptions) error {
	var err error
	if len(opts.CertificationRaw) < 1 && len(opts.PrivateKeyRaw) < 1 && len(opts.RootCARaw) < 1 {
		return nil
	}
	if len(opts.RootCARaw) > 0 {
		opts.rawCABytes, err = base64.StdEncoding.DecodeString(opts.RootCARaw)
		if err != nil {
			return err
		}
	}
	if len(opts.CertificationRaw) > 0 {
		opts.rawCertBytes, err = base64.StdEncoding.DecodeString(opts.CertificationRaw)
		if err != nil {
			return err
		}
	}
	if len(opts.PrivateKeyRaw) > 0 {
		opts.rawKeyBytes, err = base64.StdEncoding.DecodeString(opts.PrivateKeyRaw)
		if err != nil {
			return err
		}
	}
	return nil
}

// isCertDefined 检查是否定义了证书
func isCertDefined(opts *TlsConfigurationOptions) bool {
	if len(opts.CertificationRaw) == 0 && len(opts.PrivateKeyRaw) == 0 {
		return false
	}
	return true
}

// generateTLSForClient 生成客户端 TLS 配置
func generateTLSForClient(opts *TlsConfigurationOptions) (*tls.Config, error) {
	tlsConfig := &tls.Config{
		InsecureSkipVerify: opts.SkipCertVerify,
		Renegotiation:      tls.RenegotiateFreelyAsClient,
		MinVersion:         tls.VersionTLS12,
	}

	// 如果跳过证书验证，直接返回
	if tlsConfig.InsecureSkipVerify {
		return tlsConfig, nil
	}

	// 构建客户端证书
	if !isCertDefined(opts) {
		tlsConfig.Certificates = nil
	} else {
		cert, err := buildCert(opts)
		if err != nil {
			return nil, err
		}
		tlsConfig.Certificates = []tls.Certificate{cert}
	}

	// 构建 CA 证书
	if err := buildCA(opts, tlsConfig); err != nil {
		// 如果没有提供 CA，使用系统默认 CA
		if len(opts.RootCARaw) == 0 {
			tlsConfig.RootCAs = nil
		} else {
			return nil, err
		}
	}

	return tlsConfig, nil
}

// buildCert 构建客户端证书
func buildCert(opts *TlsConfigurationOptions) (tls.Certificate, error) {
	return tls.X509KeyPair(opts.rawCertBytes, opts.rawKeyBytes)
}

// buildCA 构建 CA 证书池
func buildCA(opts *TlsConfigurationOptions, tlsConfig *tls.Config) error {
	if len(opts.RootCARaw) > 0 {
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(opts.rawCABytes) {
			return errors.New("failed to parse root CA certificate")
		}
		tlsConfig.RootCAs = pool
	}
	return nil
}

