package wallet

import (
	"encoding/hex"
	"strings"
	"testing"

	"github.com/ava-labs/avalanchego/utils/cb58"
	"github.com/ava-labs/avalanchego/utils/crypto/secp256k1"
	dsecp "github.com/decred/dcrd/dcrec/secp256k1/v4"
)

// Known public key and EVM address of the ewoq test key.
const (
	ewoqPubCompressed       = "0327448e78ffa8cdb24cf19be0204ad954b1bdb4db8c51183534c1eecf2ebd094e"
	ewoqPubUncompressed     = "0427448e78ffa8cdb24cf19be0204ad954b1bdb4db8c51183534c1eecf2ebd094e28644a0982c69420f823dafe7a062dc9fd4d894be33d088fb02e63ab61710ccb"
	ewoqPubCB58             = "78XaCk8DiXr1YRrqxHPauYsVgArxr3KG7Ymosf1KKPmgzAQo6i"
	ewoqPubUncompressedCB58 = "3Q78aZXh2e5jTrmWAoGNCWPT2FgQRdQGVJRJpdBrNT7tvTZb2wBZzw5ZyDT3yiSvU6m2b8z2F8PGbAZijm3bVwBAHRmqrZ"
	ewoqEVM                 = "0x8db97C7cEcE249c2b98bDC0226Cc4C2A57BF52FC"
)

func TestParsePublicKey(t *testing.T) {
	key, err := ToPrivateKey(testKeyBytes)
	if err != nil {
		t.Fatalf("ToPrivateKey() error = %v", err)
	}
	wantPAddr, wantEVM := DeriveAddressesFromKey(key)

	// Check the vectors against the private key path.
	if wantEVM != ewoqEVM {
		t.Fatalf("ewoq EVM address = %s, want %s", wantEVM, ewoqEVM)
	}
	if got := hex.EncodeToString(key.PublicKey().Bytes()); got != ewoqPubCompressed {
		t.Fatalf("ewoq compressed public key = %s, want %s", got, ewoqPubCompressed)
	}

	// Change the last byte of the uncompressed key so the point is not on the curve.
	offCurve := ewoqPubUncompressed[:len(ewoqPubUncompressed)-2] + "cc"
	// A compressed key whose x coordinate is larger than the field prime.
	xTooLarge := "02" + strings.Repeat("ff", 32)

	tests := []struct {
		name    string
		input   string
		wantErr string
	}{
		{name: "compressed hex", input: ewoqPubCompressed},
		{name: "compressed hex with 0x", input: "0x" + ewoqPubCompressed},
		{name: "compressed hex with 0X", input: "0X" + ewoqPubCompressed},
		{name: "compressed hex upper case", input: strings.ToUpper(ewoqPubCompressed)},
		{name: "compressed hex with spaces", input: "  " + ewoqPubCompressed + "\n"},
		{name: "uncompressed hex", input: ewoqPubUncompressed},
		{name: "uncompressed hex with 0x", input: "0x" + ewoqPubUncompressed},
		{name: "compressed cb58", input: ewoqPubCB58},
		{name: "uncompressed cb58", input: ewoqPubUncompressedCB58},
		{name: "empty", input: "", wantErr: "public key is empty"},
		{name: "spaces only", input: "   ", wantErr: "public key is empty"},
		{name: "bad hex with 0x", input: "0xzz", wantErr: "failed to decode hex public key"},
		{name: "not hex and not cb58", input: "not-a-key", wantErr: "not hex"},
		{name: "odd length hex", input: ewoqPubCompressed + "a", wantErr: "odd length hex string"},
		{name: "hybrid format byte 0x06", input: "06" + ewoqPubUncompressed[2:], wantErr: "must start with 0x04, got 0x06"},
		{name: "hybrid format byte 0x07", input: "07" + ewoqPubUncompressed[2:], wantErr: "must start with 0x04, got 0x07"},
		{name: "32 bytes", input: ewoqPubCompressed[2:], wantErr: "got 32"},
		{name: "64 bytes without prefix", input: ewoqPubUncompressed[2:], wantErr: "got 64"},
		{name: "66 bytes", input: ewoqPubUncompressed + "00", wantErr: "got 66"},
		{name: "compressed with bad format byte", input: "05" + ewoqPubCompressed[2:], wantErr: "not a valid secp256k1 public key"},
		{name: "uncompressed with compressed format byte", input: "02" + ewoqPubUncompressed[2:], wantErr: "not a valid secp256k1 public key"},
		{name: "uncompressed off curve", input: offCurve, wantErr: "not a valid secp256k1 public key"},
		{name: "compressed x too large", input: xTooLarge, wantErr: "not a valid secp256k1 public key"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pub, err := ParsePublicKey(tt.input)
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("ParsePublicKey(%q) error = nil, want error with %q", tt.input, tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("ParsePublicKey(%q) error = %q, want error with %q", tt.input, err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParsePublicKey(%q) error = %v", tt.input, err)
			}

			pAddr, evmAddr := DeriveAddressesFromPublicKey(pub)
			if pAddr != wantPAddr {
				t.Errorf("P-Chain short ID = %s, want %s", pAddr, wantPAddr)
			}
			if evmAddr != wantEVM {
				t.Errorf("EVM address = %s, want %s", evmAddr, wantEVM)
			}
			mainnet, testnet := FormatPChainAddresses(pAddr)
			if mainnet != ewoqPMainnet || testnet != ewoqPFuji {
				t.Errorf("P-Chain addresses = (%s, %s), want (%s, %s)", mainnet, testnet, ewoqPMainnet, ewoqPFuji)
			}
		})
	}
}

// TestParsePublicKeyMatchesPrivateKey checks that random keys give the same
// addresses through the public key path and through the private key path.
func TestParsePublicKeyMatchesPrivateKey(t *testing.T) {
	for i := 0; i < 20; i++ {
		key, err := secp256k1.NewPrivateKey()
		if err != nil {
			t.Fatalf("NewPrivateKey() error = %v", err)
		}
		wantPAddr, wantEVM := DeriveAddressesFromKey(key)

		compressed := key.PublicKey().Bytes()
		parsed, err := dsecp.ParsePubKey(compressed)
		if err != nil {
			t.Fatalf("ParsePubKey() error = %v", err)
		}
		cb58Key, err := cb58.Encode(compressed)
		if err != nil {
			t.Fatalf("cb58.Encode() error = %v", err)
		}

		for _, input := range []string{
			hex.EncodeToString(compressed),
			"0x" + hex.EncodeToString(parsed.SerializeUncompressed()),
			cb58Key,
		} {
			pub, err := ParsePublicKey(input)
			if err != nil {
				t.Fatalf("ParsePublicKey(%q) error = %v", input, err)
			}
			pAddr, evmAddr := DeriveAddressesFromPublicKey(pub)
			if pAddr != wantPAddr || evmAddr != wantEVM {
				t.Fatalf("ParsePublicKey(%q) addresses = (%s, %s), want (%s, %s)",
					input, pAddr, evmAddr, wantPAddr, wantEVM)
			}
		}
	}
}
