package wallet

import (
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/ava-labs/avalanchego/ids"
	"github.com/ava-labs/avalanchego/utils/cb58"
	"github.com/ava-labs/avalanchego/utils/crypto/secp256k1"
	dsecp "github.com/decred/dcrd/dcrec/secp256k1/v4"
)

// ParsePublicKey parses a secp256k1 public key. It accepts a 33-byte
// compressed key or a 65-byte uncompressed key. The key can be hex, with or
// without a 0x prefix, or CB58. It returns an error if the key is not a point
// on the secp256k1 curve.
func ParsePublicKey(keyStr string) (*secp256k1.PublicKey, error) {
	keyBytes, err := decodePublicKey(keyStr)
	if err != nil {
		return nil, err
	}

	switch len(keyBytes) {
	case dsecp.PubKeyBytesLenCompressed, dsecp.PubKeyBytesLenUncompressed:
	default:
		return nil, fmt.Errorf(
			"invalid public key length: expected %d bytes (compressed) or %d bytes (uncompressed), got %d",
			dsecp.PubKeyBytesLenCompressed, dsecp.PubKeyBytesLenUncompressed, len(keyBytes),
		)
	}

	// ParsePubKey checks the format byte and that the point is on the curve.
	parsed, err := dsecp.ParsePubKey(keyBytes)
	if err != nil {
		return nil, fmt.Errorf("not a valid secp256k1 public key: %w", err)
	}

	// The avalanchego type takes only the compressed form.
	key, err := secp256k1.ToPublicKey(parsed.SerializeCompressed())
	if err != nil {
		return nil, fmt.Errorf("failed to parse public key: %w", err)
	}
	return key, nil
}

// decodePublicKey decodes a hex (with or without 0x) or CB58 public key string.
func decodePublicKey(keyStr string) ([]byte, error) {
	keyStr = strings.TrimSpace(keyStr)
	if keyStr == "" {
		return nil, fmt.Errorf("public key is empty")
	}

	if strings.HasPrefix(keyStr, "0x") || strings.HasPrefix(keyStr, "0X") {
		keyBytes, err := hex.DecodeString(keyStr[2:])
		if err != nil {
			return nil, fmt.Errorf("failed to decode hex public key: %w", err)
		}
		return keyBytes, nil
	}

	if keyBytes, err := hex.DecodeString(keyStr); err == nil {
		return keyBytes, nil
	}
	keyBytes, err := cb58.Decode(keyStr, dsecp.PubKeyBytesLenUncompressed)
	if err != nil {
		return nil, fmt.Errorf("failed to decode public key (tried hex and CB58): %w", err)
	}
	return keyBytes, nil
}

// DeriveAddressesFromPublicKey derives the P-Chain short ID and the EVM
// (C-Chain) address of a secp256k1 public key.
func DeriveAddressesFromPublicKey(key *secp256k1.PublicKey) (pAddr ids.ShortID, evmAddr string) {
	return key.Address(), key.EthAddress().Hex()
}
