# Usage and Commands

## Ledger Hardware Wallet

Use `--ledger` with commands that require signing.

Requirements:
- Ledger device connected via USB
- Device unlocked
- Avalanche app open
- Ledger Live closed

Examples:

```bash
# Check Ledger address
platform-cli wallet address --ledger

# Check balance
platform-cli wallet balance --ledger --network fuji

# Send AVAX (requires device confirmation)
platform-cli transfer send --ledger --to <address> --amount 1.0

# Cross-chain transfer
platform-cli transfer p-to-c --ledger --amount 0.5

# Create subnet
platform-cli subnet create --ledger --network fuji

# Use a different address index (default: 0)
platform-cli wallet address --ledger --ledger-index 2
```

## Command Reference

### Key Management

```bash
platform-cli keys generate --name <name> [--encrypt]
platform-cli keys import --name <name> --private-key "PrivateKey-..."
platform-cli keys list [--show-addresses]
platform-cli keys export --name <name> --output-file <path> [--format cb58|hex]
platform-cli keys export --name <name> --unsafe-stdout [--format cb58|hex]  # discouraged
platform-cli keys delete --name <name> [--force]
platform-cli keys default [--name <name>]
platform-cli keys address --public-key <hex|cb58>
```

`keys generate` and `keys import` print the P-Chain address for mainnet and for the Fuji testnet. `keys list --show-addresses` shows the same two columns.

```text
Key generated successfully!
  Name:               mykey
  P-Chain (mainnet):  P-avax18jma8ppw3nhx5r4ap8clazz0dps7rv5ukulre5
  P-Chain (testnet):  P-fuji18jma8ppw3nhx5r4ap8clazz0dps7rv5u6wmu4t
  EVM:                0x8db97C7cEcE249c2b98bDC0226Cc4C2A57BF52FC
  Encrypted:          true
  Default:            yes
```

`keys address` shows the addresses of a secp256k1 public key. It does not use a private key, the keystore, or the network. The public key can be compressed (33 bytes) or uncompressed (65 bytes). Give it as hex, with or without `0x`, or as CB58. The EVM address is the C-Chain address.

```bash
platform-cli keys address --public-key 0x0327448e78ffa8cdb24cf19be0204ad954b1bdb4db8c51183534c1eecf2ebd094e
```

```text
  Public key:         0x0327448e78ffa8cdb24cf19be0204ad954b1bdb4db8c51183534c1eecf2ebd094e
  P-Chain (mainnet):  P-avax18jma8ppw3nhx5r4ap8clazz0dps7rv5ukulre5
  P-Chain (testnet):  P-fuji18jma8ppw3nhx5r4ap8clazz0dps7rv5u6wmu4t
  EVM:                0x8db97C7cEcE249c2b98bDC0226Cc4C2A57BF52FC
```

### Wallet

```bash
platform-cli wallet address
platform-cli wallet balance
```

### Transfers

```bash
# P-Chain to P-Chain
platform-cli transfer send --to P-fuji1... --amount <AVAX>

# Cross-chain (P <-> C)
platform-cli transfer p-to-c --amount <AVAX>
platform-cli transfer c-to-p --amount <AVAX>

# Manual export/import
platform-cli transfer export --from p --to c --amount <AVAX>
platform-cli transfer import --from p --to c
```

### Primary Network Staking

```bash
# Add validator (mainnet minimum: 2000 AVAX, 14 days)
platform-cli validator add-permissionless \
  --node-id NodeID-... \
  --bls-public-key <hex> \
  --bls-pop <hex> \
  --stake 2000 \
  --duration 336h \
  --delegation-fee 0.02

# Delegate to validator (mainnet minimum: 25 AVAX)
platform-cli validator add-permissionless-delegator \
  --node-id NodeID-... \
  --stake 100 \
  --duration 336h

# Add auto-renewed validator (ACP-236; re-stakes automatically each cycle)
platform-cli validator add-auto-renewed \
  --node-id NodeID-... \
  --bls-public-key <hex> \
  --bls-pop <hex> \
  --stake 2000 \
  --period 336h \
  --delegation-fee 0.02 \
  --auto-compound 1

# Update an auto-renewed validator's next-cycle config (--period 0 exits after the current cycle)
platform-cli validator set-auto-renewed-config \
  --tx-id <AddAutoRenewedValidatorTx-ID> \
  --node-id NodeID-... \
  --period 336h \
  --auto-compound 0.3
```

> **Breaking (v2.0.0):** command names now mirror the avalanchego transaction
> they issue, and the old names were removed (no aliases):
> `validator add` → `validator add-permissionless`,
> `validator delegate` → `validator add-permissionless-delegator`,
> `subnet convert-l1` → `subnet convert-to-l1`,
> `l1 set-weight` → `l1 set-validator-weight`,
> `l1 add-balance` → `l1 increase-validator-balance`.

`add-auto-renewed` / `set-auto-renewed-config` notes (ACP-236):
- These commands require the Helicon upgrade (active on Fuji from
  2026-07-28 15:00 UTC; not yet scheduled on Mainnet).
- An auto-renewed validator automatically re-stakes at the end of each cycle
  instead of expiring, but renewal is conditional: a validator that misses
  the uptime requirement (90% on Fuji post-Helicon) is removed at the end of
  the cycle and forfeits that cycle's reward.
- `--period` is the per-cycle duration and must fall between the Helicon
  minimum stake duration (12h on Fuji, 48h on Mainnet, 1h custom default)
  and the network's max stake duration.
- No API exposes that minimum, so the values above are built into the CLI and the
  1h custom default is only a guess. If your devnet runs a different
  `--helicon-min-stake-duration`, pass the same value to align the local check
  (the node still validates the period on its own).
- `--auto-compound` is the fraction of rewards restaked each cycle
  (`1` = 100%, `0.3` = 30%).
- BLS proof of possession comes from `--bls-public-key`/`--bls-pop` (manual,
  recommended) or is auto-fetched via `--node-endpoint`.
- `--owner-address` sets who may later update the config (default: your own
  address); `set-auto-renewed-config` signs with that authority.
- `set-auto-renewed-config` targets the original `--tx-id`; pass `--period 0`
  to stop auto-renewing and exit gracefully after the current cycle.

### Subnets

```bash
platform-cli subnet create
platform-cli subnet transfer-ownership --subnet-id <ID> --new-owner <address>
platform-cli subnet convert-to-l1 --subnet-id <ID> --chain-id <manager-chain-id> --validators <nodes> [--manager <hex>]
platform-cli subnet convert-to-l1 --subnet-id <ID> --chain-id <manager-chain-id> --validators <nodes> [--contract-address <hex>]
platform-cli subnet convert-to-l1 --subnet-id <ID> --chain-id <manager-chain-id> \
  --validator-node-ids NodeID-...,NodeID-... \
  --validator-bls-public-keys <hex>,<hex> \
  --validator-bls-pops <hex>,<hex> \
  [--manager <hex>]
platform-cli subnet convert-to-l1 --subnet-id <ID> --chain-id <manager-chain-id> --mock-validator
platform-cli subnet convert-to-l1 --subnet-id <ID> --chain-id <manager-chain-id> --validators <nodes> \
  [--validator-remaining-balance-owner P-...[,P-...]] \
  [--validator-deactivation-owner P-...[,P-...]]
platform-cli subnet add-validator --subnet-id <ID> --node-id NodeID-... --weight <uint> [--start <RFC3339|now>] [--duration <dur>]
platform-cli subnet remove-validator --subnet-id <ID> --node-id NodeID-...
```

`add-validator` notes:
- Adds a validator to a **permissioned** subnet (`AddSubnetValidatorTx`).
- The node must already validate the primary network, and the validation period
  must fall within its primary network validation window.
- The subnet owner key authorizes the tx (subnet auth), so load the owner key via
  `--key-name` or `--ledger`.

`remove-validator` notes:
- Removes a legacy subnet validator (`RemoveSubnetValidatorTx`), meaning one added
  by `subnet add-validator`. It does **not** remove ACP-77 L1 validators; for those
  use `l1 disable-validator` or the validator manager contract.
- The subnet owner key authorizes the tx (subnet auth), so load the owner key via
  `--key-name` or `--ledger`.
- Works even after the subnet has been converted to an L1. Converting does not
  remove pre-existing subnet validators, and the P-Chain gates
  `ConvertSubnetToL1Tx` / `AddSubnetValidatorTx` / `TransferSubnetOwnershipTx` on
  the subnet not having been converted, but `RemoveSubnetValidatorTx` only checks
  subnet auth.
- Why this matters: leftover legacy validators still count toward the L1's Warp
  signing weight. If they are offline, the weight you can actually collect
  signatures from may fall under the quorum `initializeValidatorSet` requires
  (67%), which shows up as signature aggregation hanging or reporting
  "failed to connect to a threshold of stake". Removing them lowers the total
  weight and restores the quorum.

`convert-to-l1` notes:
- `--manager` / `--contract-address` is the validator manager contract address (hex).
- `--chain-id` is the chain where the validator manager contract is deployed.
  In many setups, this is the same as the new L1 chain ID.
- `--validators` accepts comma-separated node addresses (`IP`, `host:port`, or base `http(s)://host:port` URI).
  Non-local shorthand addresses default to `https://`.
- Plain `http://` for non-local validator/node endpoints is blocked by default.
  Use `--allow-insecure-http` only on trusted networks.
- For each validator address, the CLI auto-queries `/ext/info` and reads:
  - `NodeID`
  - BLS public key + proof of possession (PoP)
- If validator info endpoints are not reachable, use manual flags:
  - `--validator-node-ids`
  - `--validator-bls-public-keys`
  - `--validator-bls-pops`
- Each validator has two P-Chain owners. The P-Chain cannot change them after
  the conversion.
  - `--validator-remaining-balance-owner`: the address that receives the
    validator's remaining balance when the validator is disabled or removed.
  - `--validator-deactivation-owner`: the address that can disable the
    validator (`l1 disable-validator`).
- Both owners default to the P-Chain address of the issuing key, with threshold 1.
- Each owner flag takes one P-Chain address (`P-avax1...`, `P-fuji1...`) for all
  validators, or a comma-separated list with one address per validator. The list
  order must match the `--validators` or `--validator-node-ids` order. The CLI
  rejects addresses for other chains or networks.
- The CLI prints both owners of each validator before it submits the transaction.
- An empty owner has threshold 0, so any funded P-Chain key can disable the
  validator and spend its remaining balance. The CLI refuses to issue an empty
  owner. `--allow-empty-owners` turns off the default to your own address and
  lets unset owners stay empty. Do not use it on a real L1.

### L1 Validators

`disable-validator` notes:
- Sign with the key of the validator's deactivation owner. For a validator
  created by `subnet convert-to-l1`, this is the key that issued the conversion,
  unless the conversion set `--validator-deactivation-owner`.
- The CLI reads the validator from the P-Chain before it signs. It refuses when
  your key is not the deactivation owner, when the owner needs more than one
  signature, or when the validator is already inactive.
- The remaining balance goes to the validator's remaining balance owner. The
  CLI prints the amount and the owner before it submits the transaction.
- `l1 increase-validator-balance` makes a disabled validator active again.

```bash
platform-cli l1 register-validator --balance <AVAX> --pop <hex> --message <hex>   # balance > 0
platform-cli l1 set-validator-weight --message <hex>
platform-cli l1 increase-validator-balance --validation-id <ID> --balance <AVAX>   # balance > 0
platform-cli l1 disable-validator --validation-id <ID>
```

### Offline Warp Signing

Use these commands when the validator manager cannot emit a Warp message, for
example to rotate the owners of L1 validators. Validators sign with their BLS
key (`staking/signer.key`, the 32-byte raw key) on their own machine. The key
is never printed or written.

One message:

```bash
# Coordinator: build a removal (weight 0, nonce MaxUint64)
platform-cli warp build-message --type weight --remove --validation-id <ID> \
  --manager-blockchain-id <ID> --manager-address <0x...>

# Coordinator: build a re-add (expiry at most 24h ahead)
platform-cli warp build-message --type register --subnet-id <ID> --node-id <NodeID-...> \
  --bls-public-key <hex> --weight <n> --expiry <unix> \
  --remaining-balance-owner <P-addr> --deactivation-owner <P-addr> \
  --manager-blockchain-id <ID> --manager-address <0x...>

# Each validator machine: review the decoded fields, then type 'yes'
platform-cli warp sign --bls-key ~/.avalanchego/staking/signer.key --message <unsigned hex>

# Coordinator: refuses below 67% of the subnet weight
platform-cli warp aggregate --subnet-id <ID> --message <unsigned hex> --sig <blob> --sig <blob>

# Coordinator: submit
platform-cli l1 set-validator-weight --message <signed hex>
platform-cli l1 register-validator --balance <AVAX> --pop <hex> --message <signed hex>
```

Use `--remove` for a removal. Do not type the nonce `18446744073709551615` by
hand: a wrong digit changes the weight instead of removing the validator.
`--remove` refuses a non-zero `--weight` and an explicit `--nonce`.

Full rotation (one removal and one re-add per validator):

```bash
# Coordinator: select validators with an empty deactivation owner, or pass --validation-ids
platform-cli warp plan --subnet-id <ID> --rpc <node URL> \
  --manager-blockchain-id <ID> --manager-address <0x...> \
  --remaining-balance-owner <P-addr> --deactivation-owner <P-addr> --balance <AVAX> --out plan.json

# Each validator machine: one bundle that signs every plan message
platform-cli warp sign --plan plan.json --bls-key ~/.avalanchego/staking/signer.key --out bundle.json

# Coordinator: one validator at a time, with a confirm before each
platform-cli warp rotate --plan plan.json --sigs bundle-1.json --sigs bundle-2.json --key-name <key>
```

- The re-adds expire 23h after `warp plan` by default. If they expire, run
  `warp plan` again and collect new bundles. `warp rotate` still uses the
  removal signatures of old bundles and prints a warning for each message
  that is not in the new plan.
- `warp rotate` retries rate limits (HTTP 429, Cloudflare 1015) and a proposed
  height lag for about 60s. If it stops, run the same command again. It skips
  rotated validators and re-adds a removed one first.

### Chains

```bash
platform-cli chain create --subnet-id <ID> --genesis <file> --name <name>
```

### Node Info

```bash
platform-cli node info --ip <IP-or-URI> [--allow-insecure-http]
```

## Key Loading Priority

1. `--ledger`
2. `--key-name`
3. `--private-key` (deprecated; prefer keystore/Ledger)
4. Default key from keystore
5. `AVALANCHE_PRIVATE_KEY`

For encrypted keys, use `PLATFORM_CLI_KEY_PASSWORD` or the interactive prompt.

## Built-in Keys

- `ewoq` (pre-funded test key for local networks)
