package main

import (
	"bufio"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"os"
)

func main() {
	key := make([]byte, 16)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		panic(err)
	}
	fmt.Println(hex.EncodeToString(key))
	fmt.Println("Enter your text for encrypt and decrypt: ")
	reader := bufio.NewReader(os.Stdin)
	text, _ := reader.ReadString('\n')
	cipher, err := encrypt(key, []byte(text))
	if err != nil {
		panic(err)
	}
	fmt.Println("Encrypted text: ")
	fmt.Println(hex.EncodeToString(cipher))
	plain, err := decrypt(key, cipher)
	if err != nil {
		panic(err)
	}
	fmt.Println("Decrypted text: ")
	fmt.Printf("%s", plain)
}

func encrypt(key []byte, plaintext []byte) (encryptedText []byte, err error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aesGCM.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return aesGCM.Seal(nonce, nonce, plaintext, nil), nil
}

func decrypt(key []byte, enc []byte) (decryptedText []byte, err error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonceSize := aesGCM.NonceSize()
	nonce, cipherText := enc[:nonceSize], enc[nonceSize:]
	return aesGCM.Open(nil, nonce, cipherText, nil)
}
