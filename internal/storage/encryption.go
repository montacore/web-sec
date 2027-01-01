package storage

import (
	"fmt"
	"crypto/rand"
	"crypto/aes"
	"crypto/cipher"
)

type EncryptedPayload struct {
	Nonce 			[]byte
	AuthTag			[]byte
	Ciphertext		[]byte
}

func Encrypt(plaintext []byte, key [32]byte) (EncryptedPayload, error) {
	aead, err := newGCM(key)
	if err != nil {
		return EncryptedPayload{}, err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return EncryptedPayload{}, err
	}

	sealed := aead.Seal(nil, nonce, plaintext, nil)
	split := len(sealed) - 16
	return EncryptedPayload{
		Nonce: nonce,
		AuthTag: sealed[split:],
		Ciphertext: sealed[:split], 
	}, nil
}

func Decrypt(payload EncryptedPayload, key [32]byte) ([]byte, error) {
	aead, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	if len(payload.Nonce) != 12 || len(payload.AuthTag) != aead.Overhead() {
		return nil, fmt.Errorf("payload requires 12-byte nonce and 16 byte authentication tag")
	}
	merged := make([]byte, 0, len(payload.AuthTag) + len(payload.Ciphertext))

	merged = append(merged, payload.Ciphertext...)
	merged = append(merged, payload.AuthTag...) 
	plain, err := aead.Open(nil, payload.Nonce, merged, nil)
	if err != nil {
		return nil, err
	}
	return plain, nil
}

func newGCM(key [32]byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}

	return cipher.NewGCM(block)
}
