// Package kheavyhash implements the kHeavyHash proof-of-work algorithm used by
// Zorkcoin and Kaspa networks. It provides a reference implementation for
// validating mining work.
//
// The kHeavyHash algorithm is a memory-hard proof-of-work that combines
// cSHAKE256 (customizable SHAKE256), xoShiRo256++ PRNG, and matrix
// multiplication over GF(16).
//
// The main function is KHeavyHash, which takes an 80-byte input and produces
// a 32-byte hash output. The input format is:
//   - PrePowHash (32 bytes)
//   - Timestamp (8 bytes, little-endian)
//   - Padding (32 bytes, zeros)
//   - Nonce (8 bytes, little-endian)
//
// Example usage:
//
//	var workOrder [80]byte
//	// ... populate workOrder ...
//	hash := kheavyhash.KHeavyHash(workOrder[:])
package kheavyhash

import (
	"github.com/pkg/errors"
	"golang.org/x/crypto/sha3"
)

const (
	proofOfWorkDomain = "ProofOfWorkHash"
	heavyHashDomain   = "HeavyHash"

	// domainHashSize is the size in bytes of a hash array (32 bytes = 256 bits).
	domainHashSize = 32
)

// domainHash represents a 32-byte hash value used internally in the kHeavyHash algorithm.
// It provides methods to access the hash as either a byte array or slice.
type domainHash struct {
	hashArray [domainHashSize]byte
}

// byteArray returns the bytes in this hash represented as a byte array.
// The hash bytes are cloned, therefore it is safe to modify the resulting array.
func (hash *domainHash) byteArray() *[domainHashSize]byte {
	arrayClone := hash.hashArray
	return &arrayClone
}

// byteSlice returns the bytes in this hash represented as a byte slice.
// The hash bytes are cloned, therefore it is safe to modify the resulting slice.
func (hash *domainHash) byteSlice() []byte {
	return hash.byteArray()[:]
}

// newDomainHashFromByteArray constructs a new domainHash out of a byte array.
// This is an internal helper and is not part of the public API.
func newDomainHashFromByteArray(hashBytes *[domainHashSize]byte) *domainHash {
	return &domainHash{
		hashArray: *hashBytes,
	}
}

// shakeHashWriter wraps a sha3.ShakeHash to provide a convenient interface
// for writing data and finalizing the hash. It is used internally for both
// the ProofOfWorkHash and HeavyHash domain hashing operations.
type shakeHashWriter struct {
	sha3.ShakeHash
}

// InfallibleWrite is just like write but doesn't return anything
func (h *shakeHashWriter) InfallibleWrite(p []byte) {
	// This write can never return an error, this is part of the hash.Hash interface contract.
	_, err := h.Write(p)
	if err != nil {
		panic(errors.Wrap(err, "this should never happen. sha3.ShakeHash interface promises to not return errors."))
	}
}

// Finalize returns the resulting hash
func (h *shakeHashWriter) Finalize() *domainHash {
	var sum [domainHashSize]byte
	// This should prevent `Sum` for allocating an output buffer, by using the domainHash buffer. we still copy because we don't want to rely on that.
	_, err := h.Read(sum[:])
	if err != nil {
		panic(errors.Wrap(err, "this should never happen. sha3.ShakeHash interface promises to not return errors."))
	}
	h.ShakeHash = nil // prevent double reading as it will return a different hash
	return newDomainHashFromByteArray(&sum)
}

// newPoWHashWriter returns a new HashWriter used for the PoW function.
// This is an internal helper and is not part of the public API.
func newPoWHashWriter() shakeHashWriter {
	shake256 := sha3.NewCShake256(nil, []byte(proofOfWorkDomain))
	return shakeHashWriter{shake256}
}

// newHeavyHashWriter returns a new HashWriter used for the HeavyHash function.
// This is an internal helper and is not part of the public API.
func newHeavyHashWriter() shakeHashWriter {
	shake256 := sha3.NewCShake256(nil, []byte(heavyHashDomain))
	return shakeHashWriter{shake256}
}
