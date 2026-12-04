// Copyright (C) 2019-2025, Lux Industries, Inc. All rights reserved.
// See the file LICENSE for licensing terms.

// Module to facilitate the registration of precompiles and their configuration.
package registry

// Force imports of each precompile to ensure each precompile's init function runs and registers itself
// with the registry.
import (
	// Chain-integrated precompiles (stay in evm)
	_ "lux.network/evmgpu/precompile/contracts/deployerallowlist"
	_ "lux.network/evmgpu/precompile/contracts/feemanager"
	_ "lux.network/evmgpu/precompile/contracts/nativeminter"
	_ "lux.network/evmgpu/precompile/contracts/rewardmanager"
	_ "lux.network/evmgpu/precompile/contracts/txallowlist"
	_ "lux.network/evmgpu/precompile/contracts/warp"

	// ============================================
	// Post-Quantum Cryptography (0x0600-0x06FF)
	// ============================================
	_ "lux.network/precompile/mldsa"  // ML-DSA signature verification (FIPS 204)
	_ "lux.network/precompile/mlkem"  // ML-KEM key encapsulation (FIPS 203)
	_ "lux.network/precompile/slhdsa" // SLH-DSA stateless hash signatures (FIPS 205)

	// ============================================
	// Privacy/Encryption (0x0700-0x07FF)
	// ============================================
	// REMOVED: ecies -- secret keys in calldata are public on-chain
	_ "lux.network/precompile/fhe"  // Fully Homomorphic Encryption
	_ "lux.network/precompile/hpke" // HPKE seal (public-key encrypt only)
	_ "lux.network/precompile/ring" // Ring signature verify only

	// ============================================
	// Threshold Signatures (0x0800-0x08FF)
	// ============================================
	_ "lux.network/precompile/cggmp21" // CGGMP21 threshold ECDSA
	_ "lux.network/precompile/corona"  // 0x012206 Corona (Ring-LWE threshold, FIPS-equivalent)
	_ "lux.network/precompile/frost"   // FROST threshold Schnorr
	_ "lux.network/precompile/pulsar"  // 0x012204 Pulsar (Module-LWE threshold FIPS 204)

	// ============================================
	// ZK Proofs (0x0900-0x09FF)
	// ============================================
	_ "lux.network/precompile/kzg4844" // KZG commitments (EIP-4844)
	_ "lux.network/precompile/zk"      // ZK proof verification (Groth16, PLONK, Halo2)

	// ============================================
	// Curves (0x0A00-0x0AFF)
	// ============================================
	_ "lux.network/precompile/secp256r1" // P-256/secp256r1 verification

	// ============================================
	// AI Mining (0x0300-0x03FF)
	// ============================================
	_ "lux.network/precompile/ai"            // AI mining rewards, TEE verification
	_ "lux.network/precompile/inference"     // 0x0300..03 deterministic int8 inference (Tier-1)
	_ "lux.network/precompile/modelregistry" // ModelSpec registry

	// ============================================
	// DEX (LP-9xxx) - QuantumSwap Native DEX
	// ============================================
	_ "lux.network/precompile/dex" // Native DEX PoolManager (LP-9010)

	// ============================================
	// Graph/Query Layer (0x0500-0x05FF)
	// ============================================
	_ "lux.network/precompile/graph" // GraphQL query interface

	// ============================================
	// Hashing (0x0504)
	// ============================================
	_ "lux.network/precompile/blake3" // Blake3 hash function

	// ============================================
	// Dead Address Routing
	// ============================================
	_ "lux.network/precompile/dead" // Dead/burn address handlers (0x0, 0xdead)
)

// LP-ALIGNED ADDRESSING (LP-9015):
// DEX precompiles use trailing LP number format: 0x0000...00LPNUM
// The LP number IS the address suffix - maximum simplicity.
//
// Address format: 0x0000000000000000000000000000000000LPNUM
//
// DEX Precompiles (LP-9xxx - QuantumSwap Native DEX):
//   POOL_MANAGER   = 0x0000...9010  // LP-9010 - Singleton pool manager
//   ORACLE_HUB     = 0x0000...9011  // LP-9011 - Multi-source price aggregation
//   SWAP_ROUTER    = 0x0000...9012  // LP-9012 - Swap routing
//   HOOKS_REGISTRY = 0x0000...9013  // LP-9013 - Hook contract registry
//   FLASH_LOAN     = 0x0000...9014  // LP-9014 - Flash loan facility
//   CLOB           = 0x0000...9020  // LP-9020 - Central limit order book
//   VAULT          = 0x0000...9030  // LP-9030 - DeFi vault operations
//   PRICE_FEED     = 0x0000...9040  // LP-9040 - Price feed aggregator
//
// Bridge Precompiles (LP-6xxx):
//   TELEPORT       = 0x0000...6010  // LP-6010 - Cross-chain teleportation
//
// Same addresses work across ALL Lux EVM chains (C-Chain, Zoo, Hanzo, SPC)
// See lux.network/precompile/registry for canonical Go addresses
