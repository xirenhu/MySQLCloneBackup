package common

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"os"
)

func RSAEncrypto(text string) (string, error) {
	// 读取公钥
	publicKeyPEM, err := os.ReadFile("public.pem")
	if err != nil {
		return "", err
	}

	// 解码PEM格式的公钥
	block, _ := pem.Decode(publicKeyPEM)
	if block == nil || block.Type != "RSA PUBLIC KEY" {
		return "", errors.New("failed to decode PEM block containing public key")
	}

	// 解析公钥
	pub, err := x509.ParsePKCS1PublicKey(block.Bytes)
	//pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return "", err
	}

	// 类型断言为RSA公钥
	//rsaPub, ok := pub.(*rsa.PublicKey)
	//if !ok {
	//	return "", errors.New("not an RSA public key")
	//}

	// 要加密的数据text
	// 使用PKCS#1 v1.5填充方案加密
	ciphertext, err := rsa.EncryptPKCS1v15(rand.Reader, pub, []byte(text))
	if err != nil {
		return "", err
	}

	// 将加密后的数据编码为Base64
	encodedCiphertext := base64.StdEncoding.EncodeToString(ciphertext)
	return encodedCiphertext, nil
}

func RSADecrypto(encodedCiphertext string) (string, error) {
	// 读取私钥
	privateKeyPEM, err := os.ReadFile("private.pem")
	if err != nil {
		return "", err
	}

	// 解码PEM格式的私钥
	block, _ := pem.Decode(privateKeyPEM)
	if block == nil || block.Type != "RSA PRIVATE KEY" {
		return "", errors.New("failed to decode PEM block containing private key")
	}

	// 解析私钥
	priv, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return "", err
	}

	ciphertext, err := base64.StdEncoding.DecodeString(encodedCiphertext)
	if err != nil {
		return "", err
	}

	plaintext, err := rsa.DecryptPKCS1v15(rand.Reader, priv, ciphertext)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}
