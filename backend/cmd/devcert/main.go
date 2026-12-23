package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"log"
	"math/big"
	"net"
	"os"
	"time"
)

func check(e error) {
	if e != nil {
		log.Fatal(e)
	}
}
func main() {
	key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	check(e)
	now := time.Now()
	t := &x509.Certificate{SerialNumber: big.NewInt(now.UnixNano()), NotBefore: now.Add(-time.Minute), NotAfter: now.AddDate(0, 1, 0), IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	cert, e := x509.CreateCertificate(rand.Reader, t, t, &key.PublicKey, key)
	check(e)
	der, e := x509.MarshalECPrivateKey(key)
	check(e)
	f, e := os.OpenFile("relay.key", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	check(e)
	check(pem.Encode(f, &pem.Block{Type: "EC PRIVATE KEY", Bytes: der}))
	check(f.Close())
	check(os.WriteFile("relay.pem", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert}), 0644))
}
