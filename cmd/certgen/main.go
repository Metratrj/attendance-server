package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"flag"
	"log"
	"math/big"
	"net"
	"os"
	"time"
)

func main() {
	var (
		host     = flag.String("host", "localhost", "Comma-separated hostnames and IPs to generate a certificate for")
		validFrom = flag.String("start-date", "", "Creation date formatted as Jan 1 15:04:05 2006")
		validFor = flag.Duration("duration", 365*24*time.Hour, "Duration that certificate is valid for")
		outCert = flag.String("out-cert", "certs/server.crt", "Output file for certificate")
		outKey  = flag.String("out-key", "certs/server.key", "Output file for key")
	)
	flag.Parse()

	if _, err := os.Stat("certs"); os.IsNotExist(err) {
		os.Mkdir("certs", 0755)
	}

	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		log.Fatalf("Failed to generate private key: %v", err)
	}

	notBefore := time.Now()
	if len(*validFrom) > 0 {
		notBefore, err = time.Parse("Jan 1 15:04:05 2006", *validFrom)
		if err != nil {
			log.Fatalf("Failed to parse creation date: %v", err)
		}
	}
	notAfter := notBefore.Add(*validFor)

	serialNumberLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serialNumber, err := rand.Int(rand.Reader, serialNumberLimit)
	if err != nil {
		log.Fatalf("Failed to generate serial number: %v", err)
	}

	template := x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			Organization: []string{"Acme Co"},
		},
		NotBefore: notBefore,
		NotAfter:  notAfter,

		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}

	hosts := []string{*host}
	for _, h := range hosts {
		if ip := net.ParseIP(h); ip != nil {
			template.IPAddresses = append(template.IPAddresses, ip)
		} else {
			template.DNSNames = append(template.DNSNames, h)
		}
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, &template, &template, &priv.PublicKey, priv)
	if err != nil {
		log.Fatalf("Failed to create certificate: %v", err)
	}

	certOut, err := os.Create(*outCert)
	if err != nil {
		log.Fatalf("Failed to open %s for writing: %v", *outCert, err)
	}
	if err := pem.Encode(certOut, &pem.Block{Type: "CERTIFICATE", Bytes: derBytes}); err != nil {
		log.Fatalf("Failed to write data to %s: %v", *outCert, err)
	}
	if err := certOut.Close(); err != nil {
		log.Fatalf("Error closing %s: %v", *outCert, err)
	}
	log.Printf("wrote %s\n", *outCert)

	keyOut, err := os.OpenFile(*outKey, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		log.Fatalf("Failed to open %s for writing: %v", *outKey, err)
	}
	privBytes := x509.MarshalPKCS1PrivateKey(priv)
	if err := pem.Encode(keyOut, &pem.Block{Type: "RSA PRIVATE KEY", Bytes: privBytes}); err != nil {
		log.Fatalf("Failed to write data to %s: %v", *outKey, err)
	}
	if err := keyOut.Close(); err != nil {
		log.Fatalf("Error closing %s: %v", *outKey, err)
	}
	log.Printf("wrote %s\n", *outKey)
}
