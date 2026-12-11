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

	// ParsePubKey also accepts the hybrid format (0x06 or 0x07). Accept only
	// the standard uncompressed format byte (0x04) for a 65-byte key.
	if len(keyBytes) == dsecp.PubKeyBytesLenUncompressed && keyBytes[0] != dsecp.PubKeyFormatUncompressed {
		return nil, fmt.Errorf("not a valid secp256k1 public key: a 65-byte key must start with 0x04, got 0x%02x", keyBytes[0])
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

	keyBytes, hexErr := hex.DecodeString(keyStr)
	if hexErr == nil {
		return keyBytes, nil
	}
	keyBytes, cb58Err := cb58.Decode(keyStr, dsecp.PubKeyBytesLenUncompressed)
	if cb58Err != nil {
		return nil, fmt.Errorf("failed to decode public key: not hex (%v) and not CB58: %w", hexErr, cb58Err)
	}
	return keyBytes, nil
}

// DeriveAddressesFromPublicKey derives the P-Chain short ID and the EVM
// (C-Chain) address of a secp256k1 public key.
func DeriveAddressesFromPublicKey(key *secp256k1.PublicKey) (pAddr ids.ShortID, evmAddr string) {
	return key.Address(), key.EthAddress().Hex()
}
