# AES GCM Encryption & Decryption in Go

This is a basic Go code snippet for performing AES-GCM (Galois/Counter Mode) encryption and decryption. This code can be used by users to encrypt their text with an automatically-generated AES encryption key and then decrypt it back to the original text.

## Features
- It creates a random 16-byte AES key every time you run your program.
- Encrypts the input data using AES with GCM mode.
- Decrypts the ciphertext to produce the plaintext message.
- It prints out the cipher key, hex values, and decrypted string.

## Dependencies
- Go 1.20 or later

## Notes ANSWER
- The key is randomly generated each time the program is run. To use the same key for several sessions, you have to work with the program such that it reads the key either from the input or a file.
- AES-GCM is an authenticated encryption mode of operation that enforces both the confidentiality and integrity of the data.
