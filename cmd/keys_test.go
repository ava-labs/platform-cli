package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ava-labs/avalanchego/ids"
	"github.com/ava-labs/platform-cli/pkg/wallet"
)

// Known addresses of the ewoq test key.
const (
	ewoqShortID  = "6Y3kysjF9jnHnYkdS9yGAuoHyae2eNmeV"
	ewoqPMainnet = "P-avax18jma8ppw3nhx5r4ap8clazz0dps7rv5ukulre5"
	ewoqPFuji    = "P-fuji18jma8ppw3nhx5r4ap8clazz0dps7rv5u6wmu4t"
)

func TestPrintKeySummary(t *testing.T) {
	addr, err := ids.ShortFromString(ewoqShortID)
	if err != nil {
		t.Fatalf("ids.ShortFromString() error = %v", err)
	}

	var buf bytes.Buffer
	printKeySummary(&buf, "Key generated successfully!", "mykey", addr, "0x8db97C7cEcE249c2b98bDC0226Cc4C2A57BF52FC", true, true)
	out := buf.String()

	for _, want := range []string{
		"P-Chain (mainnet):  " + ewoqPMainnet + "\n",
		"P-Chain (testnet):  " + ewoqPFuji + "\n",
		"Default:            yes\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("printKeySummary() output missing %q\noutput:\n%s", want, out)
		}
	}
	if strings.Contains(out, " "+ewoqShortID+"\n") {
		t.Errorf("printKeySummary() output contains the raw short ID\noutput:\n%s", out)
	}
}

func TestFormatStoredPChainAddresses(t *testing.T) {
	tests := []struct {
		name        string
		stored      string
		wantMainnet string
		wantTestnet string
	}{
		{name: "cb58 short ID", stored: ewoqShortID, wantMainnet: ewoqPMainnet, wantTestnet: ewoqPFuji},
		{name: "fuji bech32", stored: ewoqPFuji, wantMainnet: ewoqPMainnet, wantTestnet: ewoqPFuji},
		{name: "unparsable", stored: "garbage", wantMainnet: "garbage", wantTestnet: "garbage"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mainnet, testnet := formatStoredPChainAddresses(tt.stored)
			if mainnet != tt.wantMainnet || testnet != tt.wantTestnet {
				t.Errorf("formatStoredPChainAddresses(%q) = (%s, %s), want (%s, %s)",
					tt.stored, mainnet, testnet, tt.wantMainnet, tt.wantTestnet)
			}
		})
	}
}

func TestPrintPublicKeyAddresses(t *testing.T) {
	const compressed = "0327448e78ffa8cdb24cf19be0204ad954b1bdb4db8c51183534c1eecf2ebd094e"
	const uncompressed = "0427448e78ffa8cdb24cf19be0204ad954b1bdb4db8c51183534c1eecf2ebd094e28644a0982c69420f823dafe7a062dc9fd4d894be33d088fb02e63ab61710ccb"

	for _, input := range []string{compressed, "0x" + uncompressed} {
		pub, err := wallet.ParsePublicKey(input)
		if err != nil {
			t.Fatalf("ParsePublicKey(%q) error = %v", input, err)
		}

		var buf bytes.Buffer
		printPublicKeyAddresses(&buf, pub)
		want := "  Public key:         0x" + compressed + "\n" +
			"  P-Chain (mainnet):  " + ewoqPMainnet + "\n" +
			"  P-Chain (testnet):  " + ewoqPFuji + "\n" +
			"  EVM:                0x8db97C7cEcE249c2b98bDC0226Cc4C2A57BF52FC\n"
		if got := buf.String(); got != want {
			t.Errorf("printPublicKeyAddresses() for %q =\n%s\nwant\n%s", input, got, want)
		}
	}
}

func TestKeysAddressCmd(t *testing.T) {
	const compressed = "0327448e78ffa8cdb24cf19be0204ad954b1bdb4db8c51183534c1eecf2ebd094e"

	tests := []struct {
		name      string
		publicKey string
		args      []string
		wantOut   string
		wantErr   string
	}{
		{name: "valid key", publicKey: "0x" + compressed, wantOut: "P-Chain (mainnet):  " + ewoqPMainnet},
		{name: "missing flag", wantErr: "--public-key is required"},
		{name: "invalid key", publicKey: "0x0327448e", wantErr: "--public-key: invalid public key length"},
		{name: "positional argument", publicKey: compressed, args: []string{"extra"}, wantErr: "unknown command"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := keyPublicKey
			t.Cleanup(func() { keyPublicKey = old })
			keyPublicKey = tt.publicKey

			var buf bytes.Buffer
			keysAddressCmd.SetOut(&buf)
			t.Cleanup(func() { keysAddressCmd.SetOut(nil) })

			err := keysAddressCmd.Args(keysAddressCmd, tt.args)
			if err == nil {
				err = keysAddressCmd.RunE(keysAddressCmd, tt.args)
			}
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("keys address error = %v, want error with %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("keys address error = %v", err)
			}
			if !strings.Contains(buf.String(), tt.wantOut) {
				t.Errorf("keys address output missing %q\noutput:\n%s", tt.wantOut, buf.String())
			}
		})
	}
}
