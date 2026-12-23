// Copyright 2026 IncentivNetwork
// SPDX-License-Identifier: LGPL-3.0-or-later
//
// This file is part of incentum-pow, a fork of go-ethereum.

package core

import (
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/consensus/ethash"
	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/params"
)

// The second correction runs from Finalize, so these tests drive it through real block
// generation and import. The unit tests in consensus/ethash call it directly and would
// stay green if Finalize stopped calling it.
const irregularTestHeight = 5

var (
	irregularAffected    = common.HexToAddress("0x232c7a84ff323a977f3Ea494A3b714C5FBAD2b5c")
	irregularEmptied     = common.HexToAddress("0xeEE207588Ff341B438046dD161376cdDD08C0e5e")
	irregularBeneficiary = common.HexToAddress("0xcc5d81498Ff476AaEB3DEf2f3576Af8a33C28eFE")

	irregularFunderKey, _ = crypto.HexToECDSA("b71c71a67e1177ad4e901695e1b4b9ee17ae16c6668d313dac2d8dc1b1b1b1b1")

	irregularArchive = &CacheConfig{TrieCleanLimit: 256, TrieDirtyLimit: 256, TrieTimeLimit: 5 * time.Minute, TrieDirtyDisabled: true}
)

func irregularEther(n int64) *big.Int {
	return new(big.Int).Mul(big.NewInt(n), big.NewInt(params.Ether))
}

// irregularGenesis returns the same genesis block with or without the correction height:
// the chain config is not part of the genesis hash, as with a node before and after the
// upgrade.
func irregularGenesis(height *big.Int) *Genesis {
	config := *params.AllEthashProtocolChanges
	config.IrregularStateChangeHeight2 = height
	return &Genesis{
		Config:   &config,
		BaseFee:  big.NewInt(params.InitialBaseFee),
		GasLimit: 8_000_000,
		Alloc: GenesisAlloc{
			irregularAffected:    {Balance: irregularEther(10), Nonce: 28},
			irregularEmptied:     {Balance: irregularEther(5)},
			irregularBeneficiary: {Balance: new(big.Int), Nonce: 1},
			crypto.PubkeyToAddress(irregularFunderKey.PublicKey): {Balance: irregularEther(1000)},
		},
	}
}

// irregularChain sends the affected address 1 ether in the activation block, which
// Finalize has to sweep, and 2 ether two blocks later, which has to stay.
func irregularChain(t *testing.T, g *Genesis) []*types.Block {
	t.Helper()
	return irregularChainTo(t, g, irregularAffected)
}

func irregularChainTo(t *testing.T, g *Genesis, affected common.Address) []*types.Block {
	t.Helper()
	funder := crypto.PubkeyToAddress(irregularFunderKey.PublicKey)
	_, blocks, _ := GenerateChainWithGenesis(g, ethash.NewFaker(), 8, func(i int, b *BlockGen) {
		var value *big.Int
		switch b.Number().Uint64() {
		case irregularTestHeight:
			value = irregularEther(1)
		case irregularTestHeight + 2:
			value = irregularEther(2)
		default:
			return
		}
		tx, err := types.SignTx(types.NewTransaction(b.TxNonce(funder), affected, value, params.TxGas, b.BaseFee(), nil), types.LatestSigner(g.Config), irregularFunderKey)
		if err != nil {
			t.Fatal(err)
		}
		b.AddTx(tx)
	})
	return blocks
}

func checkIrregularState(t *testing.T, bc *BlockChain, number uint64, affected, beneficiary *big.Int, emptiedExists bool) {
	t.Helper()
	statedb, err := bc.StateAt(bc.GetHeaderByNumber(number).Root)
	if err != nil {
		t.Fatalf("state at %d: %v", number, err)
	}
	if got := statedb.GetBalance(irregularAffected); got.Cmp(affected) != 0 {
		t.Errorf("block %d: affected balance %v, want %v", number, got, affected)
	}
	if got := statedb.GetNonce(irregularAffected); got != 28 {
		t.Errorf("block %d: affected nonce %d, want 28", number, got)
	}
	if got := statedb.GetBalance(irregularBeneficiary); got.Cmp(beneficiary) != 0 {
		t.Errorf("block %d: beneficiary balance %v, want %v", number, got, beneficiary)
	}
	// An account left empty with nonce 0 is removed from the state, the same on every node.
	if got := statedb.Exist(irregularEmptied); got != emptiedExists {
		t.Errorf("block %d: emptied account exists = %v, want %v", number, got, emptiedExists)
	}
}

func TestIrregularStateChange2OnImport(t *testing.T) {
	height := big.NewInt(irregularTestHeight)
	bc, err := NewBlockChain(rawdb.NewMemoryDatabase(), irregularArchive, irregularGenesis(height), nil, ethash.NewFaker(), vm.Config{}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer bc.Stop()
	if n, err := bc.InsertChain(irregularChain(t, irregularGenesis(height))); err != nil {
		t.Fatalf("import failed at index %d: %v", n, err)
	}
	checkIrregularState(t, bc, irregularTestHeight-1, irregularEther(10), new(big.Int), true)
	checkIrregularState(t, bc, irregularTestHeight, new(big.Int), irregularEther(16), false)
	checkIrregularState(t, bc, irregularTestHeight+1, new(big.Int), irregularEther(16), false)
	checkIrregularState(t, bc, irregularTestHeight+2, irregularEther(2), irregularEther(16), false)
	checkIrregularState(t, bc, irregularTestHeight+3, irregularEther(2), irregularEther(16), false)
}

// The stable fork ID keeps mixed peers connected, so what separates them is the state root.
func TestIrregularStateChange2SplitsMixedNodes(t *testing.T) {
	height := big.NewInt(irregularTestHeight)
	corrected := irregularChain(t, irregularGenesis(height))
	uncorrected := irregularChain(t, irregularGenesis(nil))
	if corrected[irregularTestHeight-2].Hash() != uncorrected[irregularTestHeight-2].Hash() {
		t.Fatal("the chains differ before the height")
	}
	for _, tc := range []struct {
		name   string
		height *big.Int
		blocks []*types.Block
	}{
		{"old node, corrected chain", nil, corrected},
		{"new node, uncorrected chain", height, uncorrected},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bc, err := NewBlockChain(rawdb.NewMemoryDatabase(), irregularArchive, irregularGenesis(tc.height), nil, ethash.NewFaker(), vm.Config{}, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer bc.Stop()
			if _, err := bc.InsertChain(tc.blocks); err == nil || !strings.Contains(err.Error(), "invalid merkle root") {
				t.Fatalf("import returned %v, want an invalid merkle root", err)
			}
			if got := bc.CurrentBlock().Number.Uint64(); got != irregularTestHeight-1 {
				t.Errorf("head %d, want %d", got, irregularTestHeight-1)
			}
		})
	}
}

// A node that imported the height uncorrected and is restarted under the network flag has
// to rewind and then follow the corrected chain, on a pruning node as well as an archive.
func TestIrregularStateChange2LateUpgrade(t *testing.T) {
	height := big.NewInt(irregularTestHeight)
	for _, tc := range []struct {
		name  string
		cache *CacheConfig
	}{
		{"archive", irregularArchive},
		{"pruning", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := rawdb.NewMemoryDatabase()
			old, err := NewBlockChain(db, tc.cache, irregularGenesis(nil), nil, ethash.NewFaker(), vm.Config{}, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			if n, err := old.InsertChain(irregularChain(t, irregularGenesis(nil))); err != nil {
				t.Fatalf("uncorrected import failed at index %d: %v", n, err)
			}
			old.Stop()

			bc, err := NewBlockChain(db, tc.cache, irregularGenesis(height), nil, ethash.NewFaker(), vm.Config{}, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer bc.Stop()
			if got := bc.CurrentBlock().Number.Uint64(); got >= irregularTestHeight {
				t.Fatalf("head %d after the restart, want a rewind below %d", got, irregularTestHeight)
			}
			if got := rawdb.ReadChainConfig(db, bc.Genesis().Hash()).IrregularStateChangeHeight2; got == nil || got.Cmp(height) != 0 {
				t.Errorf("stored height %v after the rewind, want %v", got, height)
			}
			corrected := irregularChain(t, irregularGenesis(height))
			if n, err := bc.InsertChain(corrected); err != nil {
				t.Fatalf("corrected import failed at index %d: %v", n, err)
			}
			if got, want := bc.CurrentBlock().Hash(), corrected[len(corrected)-1].Hash(); got != want {
				t.Fatalf("head %x, want the corrected tip %x", got, want)
			}
			statedb, err := bc.State()
			if err != nil {
				t.Fatal(err)
			}
			if got := statedb.GetBalance(irregularBeneficiary); got.Cmp(irregularEther(16)) != 0 {
				t.Errorf("beneficiary balance %v after the re-apply, want 16 ether", got)
			}
		})
	}
}

// The third correction also moves a miner's stake. The registry and the stake token are
// accounts with the storage layout of the deployed contracts: the miner has asked to
// unstake, four other miners are active and the registry holds five stakes.
var (
	irregularAffected3 = common.HexToAddress("0x5A34350abFF322419E68DE7922E93899e533D7bE")
	irregularMiner3    = common.HexToAddress("0x47D994f172e3b124546804B2761Fb9deBad7169D")
	irregularRegistry3 = common.HexToAddress("0xbe73e1F106Bd96538Be2a30F2eE94264850aFd7E")
	irregularToken3    = common.HexToAddress("0xB0f0A14A50F14dc9e6476d61C00cF0375Dd4EB04")

	irregularMinerEntries3 = map[byte]int64{1: 1780999557, 2: 4243232, 3: 1797561212, 4: 1}
)

func irregularMappingSlot(key common.Address, slot byte) common.Hash {
	return crypto.Keccak256Hash(common.LeftPadBytes(key.Bytes(), 32), common.LeftPadBytes([]byte{slot}, 32))
}

func irregularStakes(n int64) *big.Int {
	return new(big.Int).Mul(big.NewInt(n), irregularEther(26_000_000))
}

func irregularGenesis3(height *big.Int) *Genesis {
	config := *params.AllEthashProtocolChanges
	config.IrregularStateChangeHeight3 = height
	config.MinerRegistryAddress = &irregularRegistry3

	registry := map[common.Hash]common.Hash{
		common.BigToHash(big.NewInt(5)): common.BigToHash(big.NewInt(4)), // activeMinerCount
	}
	for slot, value := range irregularMinerEntries3 {
		registry[irregularMappingSlot(irregularMiner3, slot)] = common.BigToHash(big.NewInt(value))
	}
	return &Genesis{
		Config:   &config,
		BaseFee:  big.NewInt(params.InitialBaseFee),
		GasLimit: 8_000_000,
		Alloc: GenesisAlloc{
			irregularAffected3:   {Balance: irregularEther(10)},
			irregularBeneficiary: {Balance: new(big.Int), Nonce: 1},
			irregularRegistry3:   {Balance: new(big.Int), Nonce: 1, Code: []byte{0xfe}, Storage: registry},
			irregularToken3: {Balance: irregularStakes(5), Nonce: 1, Code: []byte{0xfe}, Storage: map[common.Hash]common.Hash{
				irregularMappingSlot(irregularRegistry3, 0): common.BigToHash(irregularStakes(5)),
			}},
			crypto.PubkeyToAddress(irregularFunderKey.PublicKey): {Balance: irregularEther(1000)},
		},
	}
}

func checkIrregularState3(t *testing.T, bc *BlockChain, number uint64, affected, beneficiary *big.Int, stakeMoved bool) {
	t.Helper()
	statedb, err := bc.StateAt(bc.GetHeaderByNumber(number).Root)
	if err != nil {
		t.Fatalf("state at %d: %v", number, err)
	}
	if got := statedb.GetBalance(irregularAffected3); got.Cmp(affected) != 0 {
		t.Errorf("block %d: affected balance %v, want %v", number, got, affected)
	}
	if got := statedb.GetBalance(irregularBeneficiary); got.Cmp(beneficiary) != 0 {
		t.Errorf("block %d: beneficiary balance %v, want %v", number, got, beneficiary)
	}
	registryStakes, beneficiaryStakes := int64(5), int64(0)
	if stakeMoved {
		registryStakes, beneficiaryStakes = 4, 1
	}
	if got := statedb.GetState(irregularToken3, irregularMappingSlot(irregularRegistry3, 0)).Big(); got.Cmp(irregularStakes(registryStakes)) != 0 {
		t.Errorf("block %d: registry token balance %v, want %v", number, got, irregularStakes(registryStakes))
	}
	if got := statedb.GetState(irregularToken3, irregularMappingSlot(irregularBeneficiary, 0)).Big(); got.Cmp(irregularStakes(beneficiaryStakes)) != 0 {
		t.Errorf("block %d: beneficiary token balance %v, want %v", number, got, irregularStakes(beneficiaryStakes))
	}
	// The token keeps its native backing: the stake changes hands as the token.
	if got := statedb.GetBalance(irregularToken3); got.Cmp(irregularStakes(5)) != 0 {
		t.Errorf("block %d: token native balance %v, want %v", number, got, irregularStakes(5))
	}
	for slot := byte(0); slot < 5; slot++ {
		want := common.BigToHash(big.NewInt(irregularMinerEntries3[slot]))
		if stakeMoved {
			want = common.Hash{}
		}
		if got := statedb.GetState(irregularRegistry3, irregularMappingSlot(irregularMiner3, slot)); got != want {
			t.Errorf("block %d: registry entry %d of the miner is %v, want %v", number, slot, got, want)
		}
	}
	if got := statedb.GetState(irregularRegistry3, common.BigToHash(big.NewInt(5))).Big(); got.Cmp(big.NewInt(4)) != 0 {
		t.Errorf("block %d: activeMinerCount %v, want 4", number, got)
	}
}

func TestIrregularStateChange3OnImport(t *testing.T) {
	height := big.NewInt(irregularTestHeight)
	bc, err := NewBlockChain(rawdb.NewMemoryDatabase(), irregularArchive, irregularGenesis3(height), nil, ethash.NewFaker(), vm.Config{}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer bc.Stop()
	if n, err := bc.InsertChain(irregularChainTo(t, irregularGenesis3(height), irregularAffected3)); err != nil {
		t.Fatalf("import failed at index %d: %v", n, err)
	}
	checkIrregularState3(t, bc, irregularTestHeight-1, irregularEther(10), new(big.Int), false)
	checkIrregularState3(t, bc, irregularTestHeight, new(big.Int), irregularEther(11), true)
	checkIrregularState3(t, bc, irregularTestHeight+1, new(big.Int), irregularEther(11), true)
	checkIrregularState3(t, bc, irregularTestHeight+2, irregularEther(2), irregularEther(11), true)
	checkIrregularState3(t, bc, irregularTestHeight+3, irregularEther(2), irregularEther(11), true)
}

func TestIrregularStateChange3SplitsMixedNodes(t *testing.T) {
	height := big.NewInt(irregularTestHeight)
	corrected := irregularChainTo(t, irregularGenesis3(height), irregularAffected3)
	uncorrected := irregularChainTo(t, irregularGenesis3(nil), irregularAffected3)
	if corrected[irregularTestHeight-2].Hash() != uncorrected[irregularTestHeight-2].Hash() {
		t.Fatal("the chains differ before the height")
	}
	for _, tc := range []struct {
		name   string
		height *big.Int
		blocks []*types.Block
	}{
		{"old node, corrected chain", nil, corrected},
		{"new node, uncorrected chain", height, uncorrected},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bc, err := NewBlockChain(rawdb.NewMemoryDatabase(), irregularArchive, irregularGenesis3(tc.height), nil, ethash.NewFaker(), vm.Config{}, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer bc.Stop()
			if _, err := bc.InsertChain(tc.blocks); err == nil || !strings.Contains(err.Error(), "invalid merkle root") {
				t.Fatalf("import returned %v, want an invalid merkle root", err)
			}
			if got := bc.CurrentBlock().Number.Uint64(); got != irregularTestHeight-1 {
				t.Errorf("head %d, want %d", got, irregularTestHeight-1)
			}
		})
	}
}

// The stake alone separates the nodes too: with nothing left at the affected address
// the corrected and uncorrected chains still disagree at the height.
func TestIrregularStateChange3StakeAloneSplitsNodes(t *testing.T) {
	height := big.NewInt(irregularTestHeight)
	empty := func(height *big.Int) *Genesis {
		g := irregularGenesis3(height)
		delete(g.Alloc, irregularAffected3)
		return g
	}
	_, uncorrected, _ := GenerateChainWithGenesis(empty(nil), ethash.NewFaker(), 8, nil)
	bc, err := NewBlockChain(rawdb.NewMemoryDatabase(), irregularArchive, empty(height), nil, ethash.NewFaker(), vm.Config{}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer bc.Stop()
	if _, err := bc.InsertChain(uncorrected); err == nil || !strings.Contains(err.Error(), "invalid merkle root") {
		t.Fatalf("import returned %v, want an invalid merkle root", err)
	}
	if got := bc.CurrentBlock().Number.Uint64(); got != irregularTestHeight-1 {
		t.Errorf("head %d, want %d", got, irregularTestHeight-1)
	}
}

func TestIrregularStateChange3LateUpgrade(t *testing.T) {
	height := big.NewInt(irregularTestHeight)
	for _, tc := range []struct {
		name  string
		cache *CacheConfig
	}{
		{"archive", irregularArchive},
		{"pruning", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := rawdb.NewMemoryDatabase()
			old, err := NewBlockChain(db, tc.cache, irregularGenesis3(nil), nil, ethash.NewFaker(), vm.Config{}, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			if n, err := old.InsertChain(irregularChainTo(t, irregularGenesis3(nil), irregularAffected3)); err != nil {
				t.Fatalf("uncorrected import failed at index %d: %v", n, err)
			}
			old.Stop()

			bc, err := NewBlockChain(db, tc.cache, irregularGenesis3(height), nil, ethash.NewFaker(), vm.Config{}, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer bc.Stop()
			if got := bc.CurrentBlock().Number.Uint64(); got >= irregularTestHeight {
				t.Fatalf("head %d after the restart, want a rewind below %d", got, irregularTestHeight)
			}
			if got := rawdb.ReadChainConfig(db, bc.Genesis().Hash()).IrregularStateChangeHeight3; got == nil || got.Cmp(height) != 0 {
				t.Errorf("stored height %v after the rewind, want %v", got, height)
			}
			corrected := irregularChainTo(t, irregularGenesis3(height), irregularAffected3)
			if n, err := bc.InsertChain(corrected); err != nil {
				t.Fatalf("corrected import failed at index %d: %v", n, err)
			}
			if got, want := bc.CurrentBlock().Hash(), corrected[len(corrected)-1].Hash(); got != want {
				t.Fatalf("head %x, want the corrected tip %x", got, want)
			}
			checkIrregularState3(t, bc, bc.CurrentBlock().Number.Uint64(), irregularEther(2), irregularEther(11), true)
		})
	}
}

// irregularGenesis4 has the stake token with the storage layout of the deployed
// contract: the affected address holds 300 of it and the beneficiary 40. The affected
// address also holds 10 ether and has sent 13 transactions.
func irregularGenesis4(height *big.Int) *Genesis {
	config := *params.AllEthashProtocolChanges
	config.IrregularStateChangeHeight4 = height

	return &Genesis{
		Config:   &config,
		BaseFee:  big.NewInt(params.InitialBaseFee),
		GasLimit: 8_000_000,
		Alloc: GenesisAlloc{
			irregularAffected3:   {Balance: irregularEther(10), Nonce: 13},
			irregularBeneficiary: {Balance: new(big.Int), Nonce: 1},
			irregularToken3: {Balance: irregularEther(340), Nonce: 1, Code: []byte{0xfe}, Storage: map[common.Hash]common.Hash{
				irregularMappingSlot(irregularAffected3, 0):   common.BigToHash(big.NewInt(300)),
				irregularMappingSlot(irregularBeneficiary, 0): common.BigToHash(big.NewInt(40)),
				common.BigToHash(big.NewInt(2)):               common.BigToHash(big.NewInt(340)),
			}},
			crypto.PubkeyToAddress(irregularFunderKey.PublicKey): {Balance: irregularEther(1000)},
		},
	}
}

func checkIrregularState4(t *testing.T, bc *BlockChain, number uint64, affectedNative, beneficiaryNative *big.Int, applied bool) {
	t.Helper()
	statedb, err := bc.StateAt(bc.GetHeaderByNumber(number).Root)
	if err != nil {
		t.Fatalf("state at %d: %v", number, err)
	}
	affected, beneficiary := int64(300), int64(40)
	if applied {
		affected, beneficiary = 0, 340
	}
	if got := statedb.GetState(irregularToken3, irregularMappingSlot(irregularAffected3, 0)).Big(); got.Cmp(big.NewInt(affected)) != 0 {
		t.Errorf("block %d: affected stake token balance %v, want %d", number, got, affected)
	}
	if got := statedb.GetState(irregularToken3, irregularMappingSlot(irregularBeneficiary, 0)).Big(); got.Cmp(big.NewInt(beneficiary)) != 0 {
		t.Errorf("block %d: beneficiary stake token balance %v, want %d", number, got, beneficiary)
	}
	if got := statedb.GetState(irregularToken3, common.BigToHash(big.NewInt(2))).Big(); got.Cmp(big.NewInt(340)) != 0 {
		t.Errorf("block %d: stake token total supply %v, want 340", number, got)
	}
	// The stake token keeps its native backing: the balance changes hands as the token.
	if got := statedb.GetBalance(irregularToken3); got.Cmp(irregularEther(340)) != 0 {
		t.Errorf("block %d: stake token native balance %v, want %v", number, got, irregularEther(340))
	}
	if got := statedb.GetBalance(irregularAffected3); got.Cmp(affectedNative) != 0 {
		t.Errorf("block %d: affected native balance %v, want %v", number, got, affectedNative)
	}
	if got := statedb.GetNonce(irregularAffected3); got != 13 {
		t.Errorf("block %d: affected nonce %d, want 13", number, got)
	}
	if got := statedb.GetBalance(irregularBeneficiary); got.Cmp(beneficiaryNative) != 0 {
		t.Errorf("block %d: beneficiary native balance %v, want %v", number, got, beneficiaryNative)
	}
	if got := statedb.GetNonce(irregularBeneficiary); got != 1 {
		t.Errorf("block %d: beneficiary nonce %d, want 1", number, got)
	}
}

func TestIrregularStateChange4OnImport(t *testing.T) {
	height := big.NewInt(irregularTestHeight)
	bc, err := NewBlockChain(rawdb.NewMemoryDatabase(), irregularArchive, irregularGenesis4(height), nil, ethash.NewFaker(), vm.Config{}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer bc.Stop()
	if n, err := bc.InsertChain(irregularChainTo(t, irregularGenesis4(height), irregularAffected3)); err != nil {
		t.Fatalf("import failed at index %d: %v", n, err)
	}
	checkIrregularState4(t, bc, irregularTestHeight-1, irregularEther(10), new(big.Int), false)
	checkIrregularState4(t, bc, irregularTestHeight, new(big.Int), irregularEther(11), true)
	checkIrregularState4(t, bc, irregularTestHeight+1, new(big.Int), irregularEther(11), true)
	checkIrregularState4(t, bc, irregularTestHeight+2, irregularEther(2), irregularEther(11), true)
	checkIrregularState4(t, bc, irregularTestHeight+3, irregularEther(2), irregularEther(11), true)
}

func TestIrregularStateChange4SplitsMixedNodes(t *testing.T) {
	height := big.NewInt(irregularTestHeight)
	corrected := irregularChainTo(t, irregularGenesis4(height), irregularAffected3)
	uncorrected := irregularChainTo(t, irregularGenesis4(nil), irregularAffected3)
	if corrected[irregularTestHeight-2].Hash() != uncorrected[irregularTestHeight-2].Hash() {
		t.Fatal("the chains differ before the height")
	}
	for _, tc := range []struct {
		name   string
		height *big.Int
		blocks []*types.Block
	}{
		{"old node, corrected chain", nil, corrected},
		{"new node, uncorrected chain", height, uncorrected},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bc, err := NewBlockChain(rawdb.NewMemoryDatabase(), irregularArchive, irregularGenesis4(tc.height), nil, ethash.NewFaker(), vm.Config{}, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer bc.Stop()
			if _, err := bc.InsertChain(tc.blocks); err == nil || !strings.Contains(err.Error(), "invalid merkle root") {
				t.Fatalf("import returned %v, want an invalid merkle root", err)
			}
			if got := bc.CurrentBlock().Number.Uint64(); got != irregularTestHeight-1 {
				t.Errorf("head %d, want %d", got, irregularTestHeight-1)
			}
		})
	}
}

// Each part alone separates the nodes: with only the native balance or only the stake
// token balance left the corrected and uncorrected chains still disagree at the height.
func TestIrregularStateChange4EachPartSplitsNodes(t *testing.T) {
	height := big.NewInt(irregularTestHeight)
	for _, tc := range []struct {
		name string
		keep func(g *Genesis)
	}{
		{"native balance", func(g *Genesis) {
			delete(g.Alloc[irregularToken3].Storage, irregularMappingSlot(irregularAffected3, 0))
		}},
		{"stake token", func(g *Genesis) { delete(g.Alloc, irregularAffected3) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			only := func(height *big.Int) *Genesis {
				g := irregularGenesis4(height)
				tc.keep(g)
				return g
			}
			_, uncorrected, _ := GenerateChainWithGenesis(only(nil), ethash.NewFaker(), 8, nil)
			bc, err := NewBlockChain(rawdb.NewMemoryDatabase(), irregularArchive, only(height), nil, ethash.NewFaker(), vm.Config{}, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer bc.Stop()
			if _, err := bc.InsertChain(uncorrected); err == nil || !strings.Contains(err.Error(), "invalid merkle root") {
				t.Fatalf("import returned %v, want an invalid merkle root", err)
			}
			if got := bc.CurrentBlock().Number.Uint64(); got != irregularTestHeight-1 {
				t.Errorf("head %d, want %d", got, irregularTestHeight-1)
			}
		})
	}
}

func TestIrregularStateChange4LateUpgrade(t *testing.T) {
	height := big.NewInt(irregularTestHeight)
	for _, tc := range []struct {
		name  string
		cache *CacheConfig
	}{
		{"archive", irregularArchive},
		{"pruning", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := rawdb.NewMemoryDatabase()
			old, err := NewBlockChain(db, tc.cache, irregularGenesis4(nil), nil, ethash.NewFaker(), vm.Config{}, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			if n, err := old.InsertChain(irregularChainTo(t, irregularGenesis4(nil), irregularAffected3)); err != nil {
				t.Fatalf("uncorrected import failed at index %d: %v", n, err)
			}
			old.Stop()

			bc, err := NewBlockChain(db, tc.cache, irregularGenesis4(height), nil, ethash.NewFaker(), vm.Config{}, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer bc.Stop()
			if got := bc.CurrentBlock().Number.Uint64(); got >= irregularTestHeight {
				t.Fatalf("head %d after the restart, want a rewind below %d", got, irregularTestHeight)
			}
			if got := rawdb.ReadChainConfig(db, bc.Genesis().Hash()).IrregularStateChangeHeight4; got == nil || got.Cmp(height) != 0 {
				t.Errorf("stored height %v after the rewind, want %v", got, height)
			}
			corrected := irregularChainTo(t, irregularGenesis4(height), irregularAffected3)
			if n, err := bc.InsertChain(corrected); err != nil {
				t.Fatalf("corrected import failed at index %d: %v", n, err)
			}
			if got, want := bc.CurrentBlock().Hash(), corrected[len(corrected)-1].Hash(); got != want {
				t.Fatalf("head %x, want the corrected tip %x", got, want)
			}
			checkIrregularState4(t, bc, bc.CurrentBlock().Number.Uint64(), irregularEther(2), irregularEther(11), true)
		})
	}
}
