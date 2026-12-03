package main

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha3"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
)

type Algorithm string

const (
	AlgMD5      Algorithm = "MD5"
	AlgSHA1     Algorithm = "SHA-1"
	AlgSHA224   Algorithm = "SHA-224"
	AlgSHA256   Algorithm = "SHA-256"
	AlgSHA384   Algorithm = "SHA-384"
	AlgSHA512   Algorithm = "SHA-512"
	AlgSHA3_224 Algorithm = "SHA3-224"
	AlgSHA3_256 Algorithm = "SHA3-256"
	AlgSHA3_384 Algorithm = "SHA3-384"
	AlgSHA3_512 Algorithm = "SHA3-512"
)

func getHasher(alg Algorithm, key []byte, hmacBool bool) (hash.Hash, error) {
	var base func() hash.Hash

	switch alg {
	case AlgMD5:
		base = md5.New
	case AlgSHA1:
		base = sha1.New
	case AlgSHA224:
		base = sha256.New224
	case AlgSHA256:
		base = sha256.New
	case AlgSHA384:
		base = sha512.New384
	case AlgSHA512:
		base = sha512.New
	case AlgSHA3_224:
		base = func() hash.Hash { return sha256.New224() }
	case AlgSHA3_256:
		base = func() hash.Hash { return sha3.New256() }
	case AlgSHA3_384:
		base = func() hash.Hash { return sha3.New384() }
	case AlgSHA3_512:
		base = func() hash.Hash { return sha3.New512() }
	default:
		return nil, fmt.Errorf("unsupported algorithm: %s", alg)
	}

	if hmacBool {
		return hmac.New(base, key), nil
	}

	return base(), nil
}

func ComputeHash(alg Algorithm, r io.Reader, key []byte, hmacBool bool) (string, error) {
	h, err := getHasher(alg, key, hmacBool)
	if err != nil {
		return "", err
	}

	if _, err := io.Copy(h, r); err != nil {
		return "", err
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}
