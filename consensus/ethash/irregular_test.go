// Copyright 2026 IncentivNetwork
// SPDX-License-Identifier: LGPL-3.0-or-later
//
// This file is part of incentum-pow, a fork of go-ethereum.

package ethash

import (
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/core/state"
	"github.com/ethereum/go-ethereum/params"
)

func TestApplyIrregularStateChange(t *testing.T) {
	initialBalance := big.NewInt(1000000000000000000)

	config := &params.ChainConfig{
		IrregularStateChangeHeight: big.NewInt(100),
	}

	db := rawdb.NewMemoryDatabase()
	statedb, _ := state.New(common.Hash{}, state.NewDatabase(db), nil)

	statedb.SetBalance(affectedAddress, initialBalance)
	statedb.SetNonce(affectedAddress, 5)

	applyIrregularStateChange(config, big.NewInt(100), statedb)

	affectedBalance := statedb.GetBalance(affectedAddress)
	receivedBalance := statedb.GetBalance(beneficiaryAddress)
	affectedNonce := statedb.GetNonce(affectedAddress)

	if affectedBalance.Cmp(big.NewInt(0)) != 0 {
		t.Errorf("Expected affected address balance to be 0, got %v", affectedBalance)
	}

	if receivedBalance.Cmp(initialBalance) != 0 {
		t.Errorf("Expected beneficiary balance to be %v, got %v", initialBalance, receivedBalance)
	}

	if affectedNonce != 0 {
		t.Errorf("Expected affected address nonce to be 0, got %v", affectedNonce)
	}
}

func TestApplyIrregularStateChangeWrongBlock(t *testing.T) {
	initialBalance := big.NewInt(1000000000000000000)

	config := &params.ChainConfig{
		IrregularStateChangeHeight: big.NewInt(100),
	}

	db := rawdb.NewMemoryDatabase()
	statedb, _ := state.New(common.Hash{}, state.NewDatabase(db), nil)

	statedb.SetBalance(affectedAddress, initialBalance)

	applyIrregularStateChange(config, big.NewInt(99), statedb)

	affectedBalance := statedb.GetBalance(affectedAddress)

	if affectedBalance.Cmp(initialBalance) != 0 {
		t.Errorf("Expected affected address balance to remain %v, got %v", initialBalance, affectedBalance)
	}
}

func TestApplyIrregularStateChange2(t *testing.T) {
	balance0 := big.NewInt(1000000000000000000)
	balance1 := big.NewInt(2000000000000000000)

	config := &params.ChainConfig{
		IrregularStateChangeHeight2: big.NewInt(200),
	}

	db := rawdb.NewMemoryDatabase()
	statedb, _ := state.New(common.Hash{}, state.NewDatabase(db), nil)

	statedb.SetBalance(affectedAddresses2[0], balance0)
	statedb.SetNonce(affectedAddresses2[0], 5)
	statedb.SetBalance(affectedAddresses2[1], balance1)
	statedb.SetNonce(affectedAddresses2[1], 9)

	applyIrregularStateChange(config, big.NewInt(200), statedb)

	if b := statedb.GetBalance(affectedAddresses2[0]); b.Sign() != 0 {
		t.Errorf("Expected affected address 0 balance to be 0, got %v", b)
	}
	if b := statedb.GetBalance(affectedAddresses2[1]); b.Sign() != 0 {
		t.Errorf("Expected affected address 1 balance to be 0, got %v", b)
	}
	if n := statedb.GetNonce(affectedAddresses2[0]); n != 5 {
		t.Errorf("Expected affected address 0 nonce preserved at 5, got %v", n)
	}
	if n := statedb.GetNonce(affectedAddresses2[1]); n != 9 {
		t.Errorf("Expected affected address 1 nonce preserved at 9, got %v", n)
	}

	want := new(big.Int).Add(balance0, balance1)
	if b := statedb.GetBalance(beneficiaryAddress); b.Cmp(want) != 0 {
		t.Errorf("Expected beneficiary balance to be %v, got %v", want, b)
	}
}

func TestApplyIrregularStateChange2WrongBlock(t *testing.T) {
	balance := big.NewInt(1000000000000000000)

	config := &params.ChainConfig{
		IrregularStateChangeHeight2: big.NewInt(200),
	}

	db := rawdb.NewMemoryDatabase()
	statedb, _ := state.New(common.Hash{}, state.NewDatabase(db), nil)

	statedb.SetBalance(affectedAddresses2[0], balance)

	applyIrregularStateChange(config, big.NewInt(199), statedb)

	if b := statedb.GetBalance(affectedAddresses2[0]); b.Cmp(balance) != 0 {
		t.Errorf("Expected affected address 0 balance to remain %v below the height, got %v", balance, b)
	}

	// The correction is one-shot: it must not fire on any block after the height either.
	applyIrregularStateChange(config, big.NewInt(201), statedb)

	if b := statedb.GetBalance(affectedAddresses2[0]); b.Cmp(balance) != 0 {
		t.Errorf("Expected affected address 0 balance to remain %v above the height, got %v", balance, b)
	}
}

func TestIrregularStateChange2MainnetConfig(t *testing.T) {
	cfg := params.IncentivMainnetChainConfig

	if cfg.IrregularStateChangeHeight2 == nil || cfg.IrregularStateChangeHeight2.Uint64() != 6676700 {
		t.Errorf("mainnet IrregularStateChangeHeight2 = %v, want 6676700", cfg.IrregularStateChangeHeight2)
	}

	want := []common.Address{
		common.HexToAddress("0x232c7a84ff323a977f3Ea494A3b714C5FBAD2b5c"),
		common.HexToAddress("0xeEE207588Ff341B438046dD161376cdDD08C0e5e"),
	}
	if len(affectedAddresses2) != len(want) {
		t.Fatalf("affectedAddresses2 has %d entries, want %d", len(affectedAddresses2), len(want))
	}
	for i, a := range want {
		if affectedAddresses2[i] != a {
			t.Errorf("affectedAddresses2[%d] = %s, want %s", i, affectedAddresses2[i].Hex(), a.Hex())
		}
	}

	if beneficiaryAddress != common.HexToAddress("0xcc5d81498Ff476AaEB3DEf2f3576Af8a33C28eFE") {
		t.Errorf("beneficiaryAddress = %s", beneficiaryAddress.Hex())
	}
}

func TestApplyIrregularStateChange2ZeroBalance(t *testing.T) {
	config := &params.ChainConfig{
		IrregularStateChangeHeight2: big.NewInt(200),
	}

	db := rawdb.NewMemoryDatabase()
	statedb, _ := state.New(common.Hash{}, state.NewDatabase(db), nil)

	// Zero balance but a pending nonce.
	statedb.SetNonce(affectedAddresses2[0], 7)

	applyIrregularStateChange(config, big.NewInt(200), statedb)

	// Nothing to move: the account is left untouched and its nonce is preserved.
	// Resetting it to zero would only make its earlier transactions replayable.
	if n := statedb.GetNonce(affectedAddresses2[0]); n != 7 {
		t.Errorf("Expected zero-balance affected nonce to remain 7, got %d", n)
	}
}

func TestApplyIrregularStateChangeHeightsIndependent(t *testing.T) {
	config := &params.ChainConfig{
		IrregularStateChangeHeight:  big.NewInt(100),
		IrregularStateChangeHeight2: big.NewInt(200),
	}

	balance := big.NewInt(1000000000000000000)
	onlyIn2 := affectedAddresses2[0] // belongs only to the second correction

	db := rawdb.NewMemoryDatabase()
	statedb, _ := state.New(common.Hash{}, state.NewDatabase(db), nil)
	statedb.SetBalance(onlyIn2, balance)

	// At the first height the second correction's address must not be touched.
	applyIrregularStateChange(config, big.NewInt(100), statedb)
	if b := statedb.GetBalance(onlyIn2); b.Cmp(balance) != 0 {
		t.Errorf("Expected second-correction address untouched at first height, got %v", b)
	}

	// At the second height it is drained.
	applyIrregularStateChange(config, big.NewInt(200), statedb)
	if b := statedb.GetBalance(onlyIn2); b.Sign() != 0 {
		t.Errorf("Expected second-correction address drained at second height, got %v", b)
	}
}

// The third correction also moves a miner's stake, so its tests need a registry and a
// stake token laid out like the deployed contracts.
var (
	testRegistry3 = common.HexToAddress("0xbe73e1F106Bd96538Be2a30F2eE94264850aFd7E")
	otherMiner3   = common.HexToAddress("0xCe3Cc056a1DfF0C9322C4B223e59E963AE18E65B")
)

func stakeUnits(n int64) *big.Int {
	return new(big.Int).Mul(big.NewInt(n), minerStakeAmount)
}

func uintSlot(n uint64) common.Hash {
	return common.BigToHash(new(big.Int).SetUint64(n))
}

// newStakeState returns a state in which removedMiner3 has asked to unstake and
// otherMiner3 is active, with the registry holding stakes worth of the token.
func newStakeState(t *testing.T, stakes int64) *state.StateDB {
	t.Helper()
	statedb, err := state.New(common.Hash{}, state.NewDatabase(rawdb.NewMemoryDatabase()), nil)
	if err != nil {
		t.Fatal(err)
	}
	statedb.SetState(testRegistry3, calculateMappingSlot(removedMiner3, dpowStakeTimeSlot), uintSlot(1780999557))
	statedb.SetState(testRegistry3, calculateMappingSlot(removedMiner3, dpowStakeBlockSlot), uintSlot(4243232))
	statedb.SetState(testRegistry3, calculateMappingSlot(removedMiner3, registryUnstakeRequestTimeSlot), uintSlot(1797561212))
	statedb.SetState(testRegistry3, calculateMappingSlot(removedMiner3, registryUnstakeRequestedSlot), uintSlot(1))

	statedb.SetState(testRegistry3, calculateMappingSlot(otherMiner3, dpowMinersSlot), uintSlot(1))
	statedb.SetState(testRegistry3, calculateMappingSlot(otherMiner3, dpowStakeTimeSlot), uintSlot(1780999900))
	statedb.SetState(testRegistry3, calculateMappingSlot(otherMiner3, dpowStakeBlockSlot), uintSlot(4243353))
	statedb.SetState(testRegistry3, uintSlot(registryActiveMinerCountSlot), uintSlot(4))

	statedb.SetState(stakeTokenAddress, calculateMappingSlot(testRegistry3, stakeTokenBalancesSlot), common.BigToHash(stakeUnits(stakes)))

	for account, slots := range untouchedStorage3 {
		for slot, value := range slots {
			statedb.SetState(account, slot, value)
		}
	}
	statedb.SetBalance(testRegistry3, big.NewInt(3))
	statedb.SetBalance(stakeTokenAddress, stakeUnits(9))
	return statedb
}

// untouchedStorage3 is storage next to the slots the stake move writes: the registry's
// stakingPaused and reentrancy status, and the token's allowances, total supply,
// reentrancy status and another holder's balance.
var untouchedStorage3 = map[common.Address]map[common.Hash]common.Hash{
	testRegistry3: {
		uintSlot(6): uintSlot(1),
		uintSlot(7): uintSlot(1),
	},
	stakeTokenAddress: {
		uintSlot(1): uintSlot(11),
		uintSlot(2): common.BigToHash(stakeUnits(9)),
		uintSlot(5): uintSlot(1),
		calculateMappingSlot(otherMiner3, stakeTokenBalancesSlot): uintSlot(77),
	},
}

func checkUntouched3(t *testing.T, statedb *state.StateDB) {
	t.Helper()
	for account, slots := range untouchedStorage3 {
		for slot, want := range slots {
			if got := statedb.GetState(account, slot); got != want {
				t.Errorf("storage %s of %s is %s, want %s", slot.Hex(), account.Hex(), got.Hex(), want.Hex())
			}
		}
	}
	if got := statedb.GetBalance(testRegistry3); got.Cmp(big.NewInt(3)) != 0 {
		t.Errorf("registry native balance %v, want 3", got)
	}
	if got := statedb.GetBalance(stakeTokenAddress); got.Cmp(stakeUnits(9)) != 0 {
		t.Errorf("stake token native balance %v, want %v", got, stakeUnits(9))
	}
	for _, account := range []common.Address{testRegistry3, stakeTokenAddress, removedMiner3} {
		if got := statedb.GetNonce(account); got != 0 {
			t.Errorf("nonce of %s is %d, want 0", account.Hex(), got)
		}
	}
	if got := statedb.GetBalance(removedMiner3); got.Sign() != 0 {
		t.Errorf("miner native balance %v, want 0", got)
	}
}

func tokenBalance(statedb *state.StateDB, holder common.Address) *big.Int {
	return statedb.GetState(stakeTokenAddress, calculateMappingSlot(holder, stakeTokenBalancesSlot)).Big()
}

func minerEntries(statedb *state.StateDB, miner common.Address) [5]common.Hash {
	var entries [5]common.Hash
	for slot := range entries {
		entries[slot] = statedb.GetState(testRegistry3, calculateMappingSlot(miner, uint64(slot)))
	}
	return entries
}

func checkStakeState(t *testing.T, statedb *state.StateDB, registryStakes, recipientStakes int64, count uint64) {
	t.Helper()
	if got := tokenBalance(statedb, testRegistry3); got.Cmp(stakeUnits(registryStakes)) != 0 {
		t.Errorf("registry token balance %v, want %v", got, stakeUnits(registryStakes))
	}
	if got := tokenBalance(statedb, beneficiaryAddress); got.Cmp(stakeUnits(recipientStakes)) != 0 {
		t.Errorf("beneficiary token balance %v, want %v", got, stakeUnits(recipientStakes))
	}
	if got := statedb.GetState(testRegistry3, uintSlot(registryActiveMinerCountSlot)); got != uintSlot(count) {
		t.Errorf("activeMinerCount %v, want %d", got.Big(), count)
	}
	checkUntouched3(t, statedb)
}

func TestApplyIrregularStateChange3(t *testing.T) {
	config := &params.ChainConfig{
		IrregularStateChangeHeight3: big.NewInt(300),
		MinerRegistryAddress:        &testRegistry3,
	}
	balance := big.NewInt(1000000000000000000)

	statedb := newStakeState(t, 5)
	statedb.SetBalance(affectedAddresses3[0], balance)
	statedb.SetNonce(affectedAddresses3[0], 5)
	otherBefore := minerEntries(statedb, otherMiner3)

	// The correction is one-shot: nothing moves below or above the height.
	for _, number := range []int64{299, 301} {
		applyIrregularStateChange(config, big.NewInt(number), statedb)
		if b := statedb.GetBalance(affectedAddresses3[0]); b.Cmp(balance) != 0 {
			t.Fatalf("block %d: affected balance %v, want %v", number, b, balance)
		}
		if got := minerEntries(statedb, removedMiner3); got[registryUnstakeRequestedSlot] != uintSlot(1) {
			t.Fatalf("block %d: the miner's registry entries changed", number)
		}
		checkStakeState(t, statedb, 5, 0, 4)
	}

	applyIrregularStateChange(config, big.NewInt(300), statedb)

	if b := statedb.GetBalance(affectedAddresses3[0]); b.Sign() != 0 {
		t.Errorf("affected balance %v, want 0", b)
	}
	if n := statedb.GetNonce(affectedAddresses3[0]); n != 5 {
		t.Errorf("affected nonce %d, want 5", n)
	}
	if b := statedb.GetBalance(beneficiaryAddress); b.Cmp(balance) != 0 {
		t.Errorf("beneficiary balance %v, want %v", b, balance)
	}
	if got := minerEntries(statedb, removedMiner3); got != ([5]common.Hash{}) {
		t.Errorf("the miner's registry entries are left: %v", got)
	}
	// The miner left the active set when it asked to unstake, so the count stays.
	checkStakeState(t, statedb, 4, 1, 4)
	if got := minerEntries(statedb, otherMiner3); got != otherBefore {
		t.Errorf("another miner's registry entries changed: %v", got)
	}
	// The miner's own token balance is not part of it.
	if b := tokenBalance(statedb, removedMiner3); b.Sign() != 0 {
		t.Errorf("miner token balance %v, want 0", b)
	}
}

func TestMoveMinerStake(t *testing.T) {
	apply := func(statedb *state.StateDB, registry common.Address) {
		moveMinerStake(big.NewInt(300), statedb, registry, stakeTokenAddress, removedMiner3, beneficiaryAddress)
	}

	t.Run("active miner", func(t *testing.T) {
		statedb := newStakeState(t, 5)
		statedb.SetState(testRegistry3, calculateMappingSlot(removedMiner3, dpowMinersSlot), uintSlot(1))
		statedb.SetState(testRegistry3, calculateMappingSlot(removedMiner3, registryUnstakeRequestTimeSlot), common.Hash{})
		statedb.SetState(testRegistry3, calculateMappingSlot(removedMiner3, registryUnstakeRequestedSlot), common.Hash{})
		statedb.SetState(testRegistry3, uintSlot(registryActiveMinerCountSlot), uintSlot(5))
		apply(statedb, testRegistry3)
		if got := minerEntries(statedb, removedMiner3); got != ([5]common.Hash{}) {
			t.Errorf("the miner's registry entries are left: %v", got)
		}
		checkStakeState(t, statedb, 4, 1, 4)
	})

	// Each entry alone marks a stake, as in the contract's hasStake.
	entryNames := []string{"miners", "stakeTime", "stakeBlock", "unstakeRequestTime", "unstakeRequested"}
	for slot := uint64(0); slot < 5; slot++ {
		t.Run("only "+entryNames[slot], func(t *testing.T) {
			statedb := newStakeState(t, 5)
			for other := uint64(0); other < 5; other++ {
				statedb.SetState(testRegistry3, calculateMappingSlot(removedMiner3, other), common.Hash{})
			}
			statedb.SetState(testRegistry3, calculateMappingSlot(removedMiner3, slot), uintSlot(1))
			apply(statedb, testRegistry3)
			if got := minerEntries(statedb, removedMiner3); got != ([5]common.Hash{}) {
				t.Errorf("slot %d: the miner's registry entries are left: %v", slot, got)
			}
			count := uint64(4)
			if slot == dpowMinersSlot {
				count = 3
			}
			checkStakeState(t, statedb, 4, 1, count)
		})
	}

	t.Run("recipient already holds the token", func(t *testing.T) {
		statedb := newStakeState(t, 5)
		statedb.SetState(stakeTokenAddress, calculateMappingSlot(beneficiaryAddress, stakeTokenBalancesSlot), common.BigToHash(stakeUnits(2)))
		apply(statedb, testRegistry3)
		checkStakeState(t, statedb, 4, 3, 4)
	})

	// A miner that already withdrew has no entry: the other miners' stakes must stay.
	t.Run("no stake", func(t *testing.T) {
		statedb := newStakeState(t, 4)
		for slot := uint64(0); slot < 5; slot++ {
			statedb.SetState(testRegistry3, calculateMappingSlot(removedMiner3, slot), common.Hash{})
		}
		apply(statedb, testRegistry3)
		checkStakeState(t, statedb, 4, 0, 4)
	})

	// The contract call would revert as a whole, so the entries stay as well.
	t.Run("registry cannot pay", func(t *testing.T) {
		statedb := newStakeState(t, 5)
		short := new(big.Int).Sub(minerStakeAmount, common.Big1)
		statedb.SetState(stakeTokenAddress, calculateMappingSlot(testRegistry3, stakeTokenBalancesSlot), common.BigToHash(short))
		before := minerEntries(statedb, removedMiner3)
		apply(statedb, testRegistry3)
		if got := minerEntries(statedb, removedMiner3); got != before {
			t.Errorf("the miner's registry entries changed: %v", got)
		}
		if got := tokenBalance(statedb, testRegistry3); got.Cmp(short) != 0 {
			t.Errorf("registry token balance %v, want %v", got, short)
		}
		if got := tokenBalance(statedb, beneficiaryAddress); got.Sign() != 0 {
			t.Errorf("beneficiary token balance %v, want 0", got)
		}
		checkUntouched3(t, statedb)
	})

	// The contract's activeMinerCount-- would underflow and revert the call.
	t.Run("active miner with a zero count", func(t *testing.T) {
		statedb := newStakeState(t, 5)
		statedb.SetState(testRegistry3, calculateMappingSlot(removedMiner3, dpowMinersSlot), uintSlot(1))
		statedb.SetState(testRegistry3, uintSlot(registryActiveMinerCountSlot), common.Hash{})
		before := minerEntries(statedb, removedMiner3)
		apply(statedb, testRegistry3)
		if got := minerEntries(statedb, removedMiner3); got != before {
			t.Errorf("the miner's registry entries changed: %v", got)
		}
		checkStakeState(t, statedb, 5, 0, 0)
	})

	// An ERC20 transfer to the sender leaves its balance as it was.
	t.Run("recipient is the registry", func(t *testing.T) {
		statedb := newStakeState(t, 5)
		moveMinerStake(big.NewInt(300), statedb, testRegistry3, stakeTokenAddress, removedMiner3, testRegistry3)
		if got := minerEntries(statedb, removedMiner3); got != ([5]common.Hash{}) {
			t.Errorf("the miner's registry entries are left: %v", got)
		}
		checkStakeState(t, statedb, 5, 0, 4)
	})

	t.Run("exactly one stake", func(t *testing.T) {
		statedb := newStakeState(t, 1)
		apply(statedb, testRegistry3)
		checkStakeState(t, statedb, 0, 1, 4)
	})

	t.Run("no registry", func(t *testing.T) {
		statedb := newStakeState(t, 5)
		apply(statedb, common.Address{})
		checkStakeState(t, statedb, 5, 0, 4)
		if statedb.Exist(common.Address{}) {
			t.Error("the zero address was touched")
		}
	})
}

func TestIrregularStateChange3MainnetConfig(t *testing.T) {
	cfg := params.IncentivMainnetChainConfig

	if cfg.IrregularStateChangeHeight3 == nil || cfg.IrregularStateChangeHeight3.Uint64() != 7378706 {
		t.Errorf("mainnet IrregularStateChangeHeight3 = %v, want 7378706", cfg.IrregularStateChangeHeight3)
	}
	if cfg.IrregularStateChangeHeight2 == nil || cfg.IrregularStateChangeHeight2.Uint64() != 6676700 {
		t.Errorf("mainnet IrregularStateChangeHeight2 = %v, want 6676700", cfg.IrregularStateChangeHeight2)
	}
	if got := cfg.GetMinerRegistryAddress(); got != testRegistry3 {
		t.Errorf("mainnet registry = %s, want %s", got.Hex(), testRegistry3.Hex())
	}

	if len(affectedAddresses3) != 1 || affectedAddresses3[0] != common.HexToAddress("0x5A34350abFF322419E68DE7922E93899e533D7bE") {
		t.Errorf("affectedAddresses3 = %v", affectedAddresses3)
	}
	if removedMiner3 != common.HexToAddress("0x47D994f172e3b124546804B2761Fb9deBad7169D") {
		t.Errorf("removedMiner3 = %s", removedMiner3.Hex())
	}
	if stakeTokenAddress != common.HexToAddress("0xB0f0A14A50F14dc9e6476d61C00cF0375Dd4EB04") {
		t.Errorf("stakeTokenAddress = %s", stakeTokenAddress.Hex())
	}
	if beneficiaryAddress != common.HexToAddress("0xcc5d81498Ff476AaEB3DEf2f3576Af8a33C28eFE") {
		t.Errorf("beneficiaryAddress = %s", beneficiaryAddress.Hex())
	}
	if want, _ := new(big.Int).SetString("26000000000000000000000000", 10); minerStakeAmount.Cmp(want) != 0 {
		t.Errorf("minerStakeAmount = %v, want %v", minerStakeAmount, want)
	}

	// Storage keys read from IncentivMainnet at block 7378705, where they held the miner's
	// pending unstake (stakeTime, stakeBlock, unstakeRequestTime, unstakeRequested) and
	// the registry's 130,000,000 WCENT.
	for slot, want := range map[uint64]string{
		dpowMinersSlot:                 "0x15598b90c3b10f67725cb4318a4fa2ede38936875218ce1fc4942286228bf10b",
		dpowStakeTimeSlot:              "0x2af6fa12582085fd11fd986b689daba23e64996e0622006a3d41ef0ae8bd2214",
		dpowStakeBlockSlot:             "0x29d3d0b77283fd5d5b1432da323bee818174441ebf17d1b52c944b28d500d438",
		registryUnstakeRequestTimeSlot: "0x6fff08987a6ed6d93ca9d6433e50d829dc70d5c53baa7fa282637f5476b60389",
		registryUnstakeRequestedSlot:   "0x707dec8b8d6f3aa59e54815b9518c1270c7ad09a1e6f3dc6ca1bdb12fe080a1d",
	} {
		if got := calculateMappingSlot(removedMiner3, slot); got != common.HexToHash(want) {
			t.Errorf("registry slot %d of the miner = %s, want %s", slot, got.Hex(), want)
		}
	}
	if got, want := calculateMappingSlot(testRegistry3, stakeTokenBalancesSlot), common.HexToHash("0x73ad936e2890c0dd3e193f63131c9946f3d83c3f06020b8c0aac4a8f9ff13118"); got != want {
		t.Errorf("token balance slot of the registry = %s, want %s", got.Hex(), want.Hex())
	}
	if registryActiveMinerCountSlot != 5 {
		t.Errorf("registryActiveMinerCountSlot = %d, want 5", registryActiveMinerCountSlot)
	}
}

func TestApplyIrregularStateChange3HeightsIndependent(t *testing.T) {
	config := &params.ChainConfig{
		IrregularStateChangeHeight:  big.NewInt(100),
		IrregularStateChangeHeight2: big.NewInt(200),
		IrregularStateChangeHeight3: big.NewInt(300),
		MinerRegistryAddress:        &testRegistry3,
	}
	balance := big.NewInt(1000000000000000000)

	statedb := newStakeState(t, 5)
	statedb.SetBalance(affectedAddresses3[0], balance)
	statedb.SetBalance(affectedAddresses2[0], balance)

	// The earlier heights must not touch the third correction's address or the stake.
	for _, number := range []int64{100, 200} {
		applyIrregularStateChange(config, big.NewInt(number), statedb)
		if b := statedb.GetBalance(affectedAddresses3[0]); b.Cmp(balance) != 0 {
			t.Errorf("block %d: third-correction address balance %v, want %v", number, b, balance)
		}
		checkStakeState(t, statedb, 5, 0, 4)
	}

	// The third height must not touch an address of the second correction.
	statedb.SetBalance(affectedAddresses2[0], balance)
	applyIrregularStateChange(config, big.NewInt(300), statedb)
	if b := statedb.GetBalance(affectedAddresses2[0]); b.Cmp(balance) != 0 {
		t.Errorf("second-correction address balance %v at the third height, want %v", b, balance)
	}
	if b := statedb.GetBalance(affectedAddresses3[0]); b.Sign() != 0 {
		t.Errorf("third-correction address balance %v at the third height, want 0", b)
	}
	checkStakeState(t, statedb, 4, 1, 4)
}

// TestIrregularStateChange3MainnetState runs the correction with the mainnet config on
// the values IncentivMainnet held at block 7378705. The stake part is compared with what
// MinerRegistry.emergencyRemoveMiner(miner, beneficiary, reason) wrote when the timelock
// called it on a fork of that block: four registry entries deleted, the registry's token
// balance lowered and the beneficiary's created, nothing else.
func TestIrregularStateChange3MainnetState(t *testing.T) {
	cfg := params.IncentivMainnetChainConfig
	registry := cfg.GetMinerRegistryAddress()
	hash := common.HexToHash
	bigInt := func(s string) *big.Int {
		v, ok := new(big.Int).SetString(s, 10)
		if !ok {
			t.Fatalf("bad number %q", s)
		}
		return v
	}

	registryEntries := map[common.Hash]common.Hash{
		hash("0x2af6fa12582085fd11fd986b689daba23e64996e0622006a3d41ef0ae8bd2214"): hash("0x6a27e585"),
		hash("0x29d3d0b77283fd5d5b1432da323bee818174441ebf17d1b52c944b28d500d438"): hash("0x40bf20"),
		hash("0x6fff08987a6ed6d93ca9d6433e50d829dc70d5c53baa7fa282637f5476b60389"): hash("0x6b249b7c"),
		hash("0x707dec8b8d6f3aa59e54815b9518c1270c7ad09a1e6f3dc6ca1bdb12fe080a1d"): hash("0x01"),
	}
	registryTokenSlot := hash("0x73ad936e2890c0dd3e193f63131c9946f3d83c3f06020b8c0aac4a8f9ff13118")
	beneficiaryTokenSlot := hash("0x1deaccdf82ece1ab1135d4d8035d2fa87acf08c66c34db45f14ab34496cff045")
	affectedBalance := bigInt("112883236127761452842648561")
	beneficiaryBalance := bigInt("278148109484785920049861")
	tokenBacking := bigInt("191969343477441597331786005")

	statedb, err := state.New(common.Hash{}, state.NewDatabase(rawdb.NewMemoryDatabase()), nil)
	if err != nil {
		t.Fatal(err)
	}
	for slot, value := range registryEntries {
		statedb.SetState(registry, slot, value)
	}
	statedb.SetState(registry, uintSlot(registryActiveMinerCountSlot), uintSlot(4))
	statedb.SetState(stakeTokenAddress, registryTokenSlot, hash("0x6b88921f0410abc2000000"))
	// Read at the same block: the registry's reentrancy status, and the token's total
	// supply and reentrancy status.
	neighbours := map[common.Address]map[common.Hash]common.Hash{
		registry:          {uintSlot(7): uintSlot(1)},
		stakeTokenAddress: {uintSlot(2): hash("0x9ecb16f662a8927b90c915"), uintSlot(5): uintSlot(1)},
	}
	for account, slots := range neighbours {
		for slot, value := range slots {
			statedb.SetState(account, slot, value)
		}
	}
	statedb.SetBalance(stakeTokenAddress, tokenBacking)
	statedb.SetBalance(affectedAddresses3[0], affectedBalance)
	statedb.SetBalance(beneficiaryAddress, beneficiaryBalance)
	statedb.SetNonce(beneficiaryAddress, 1)

	applyIrregularStateChange(cfg, cfg.IrregularStateChangeHeight3, statedb)

	for slot := range registryEntries {
		if got := statedb.GetState(registry, slot); got != (common.Hash{}) {
			t.Errorf("registry entry %s is %s, want it deleted", slot.Hex(), got.Hex())
		}
	}
	if got := statedb.GetState(registry, uintSlot(registryActiveMinerCountSlot)); got != uintSlot(4) {
		t.Errorf("activeMinerCount %v, want 4", got.Big())
	}
	if got, want := statedb.GetState(stakeTokenAddress, registryTokenSlot), hash("0x5606db4c03408968000000"); got != want {
		t.Errorf("registry token balance %s, want %s", got.Hex(), want.Hex())
	}
	if got, want := statedb.GetState(stakeTokenAddress, beneficiaryTokenSlot), hash("0x1581b6d300d0225a000000"); got != want {
		t.Errorf("beneficiary token balance %s, want %s", got.Hex(), want.Hex())
	}
	if got := statedb.GetBalance(stakeTokenAddress); got.Cmp(tokenBacking) != 0 {
		t.Errorf("token native balance %v, want %v", got, tokenBacking)
	}
	for account, slots := range neighbours {
		for slot, want := range slots {
			if got := statedb.GetState(account, slot); got != want {
				t.Errorf("storage %s of %s is %s, want %s", slot.Hex(), account.Hex(), got.Hex(), want.Hex())
			}
		}
	}
	if got := statedb.GetBalance(registry); got.Sign() != 0 {
		t.Errorf("registry native balance %v, want 0", got)
	}
	if got := statedb.GetBalance(affectedAddresses3[0]); got.Sign() != 0 {
		t.Errorf("affected balance %v, want 0", got)
	}
	if got, want := statedb.GetBalance(beneficiaryAddress), bigInt("113161384237246238762698422"); got.Cmp(want) != 0 {
		t.Errorf("beneficiary balance %v, want %v", got, want)
	}
	if got := statedb.GetNonce(beneficiaryAddress); got != 1 {
		t.Errorf("beneficiary nonce %d, want 1", got)
	}
}

// The fourth correction moves a native balance and writes to the balances of the stake
// token, so its tests lay the storage out like the deployed contract.
var otherHolder4 = common.HexToAddress("0x00000000000000000000000000000000000a11c4")

// untouchedStorage4 is storage of the stake token next to the slots the correction
// writes: the slots around the balances mapping, another holder's balance and a slot with
// the holder's key under another mapping.
func untouchedStorage4() map[common.Hash]common.Hash {
	return map[common.Hash]common.Hash{
		uintSlot(1): uintSlot(11),
		uintSlot(2): uintSlot(1_000_000),
		uintSlot(5): uintSlot(1),
		calculateMappingSlot(otherHolder4, stakeTokenBalancesSlot): uintSlot(77),
		calculateMappingSlot(affectedAddress4, 1):                  uintSlot(78),
	}
}

// newTokenState4 returns a state in which the affected address holds 300 of the stake
// token and the beneficiary 40, with native balances of 46 and 5.
func newTokenState4(t *testing.T) *state.StateDB {
	t.Helper()
	statedb, err := state.New(common.Hash{}, state.NewDatabase(rawdb.NewMemoryDatabase()), nil)
	if err != nil {
		t.Fatal(err)
	}
	statedb.SetState(stakeTokenAddress, calculateMappingSlot(affectedAddress4, stakeTokenBalancesSlot), uintSlot(300))
	statedb.SetState(stakeTokenAddress, calculateMappingSlot(beneficiaryAddress, stakeTokenBalancesSlot), uintSlot(40))
	for slot, value := range untouchedStorage4() {
		statedb.SetState(stakeTokenAddress, slot, value)
	}
	statedb.SetBalance(stakeTokenAddress, big.NewInt(1_000_000))
	statedb.SetBalance(affectedAddress4, big.NewInt(46))
	statedb.SetNonce(affectedAddress4, 13)
	statedb.SetBalance(beneficiaryAddress, big.NewInt(5))
	statedb.SetNonce(beneficiaryAddress, 3)
	return statedb
}

// checkTokenState4 compares the token balances with the state newTokenState4 builds,
// before or after the correction, and checks that nothing else moved.
func checkTokenState4(t *testing.T, statedb *state.StateDB, applied bool) {
	t.Helper()
	affected, beneficiary := int64(300), int64(40)
	if applied {
		affected, beneficiary = 0, 340
	}
	if got := tokenBalance(statedb, affectedAddress4); got.Cmp(big.NewInt(affected)) != 0 {
		t.Errorf("affected stake token balance %v, want %d", got, affected)
	}
	if got := tokenBalance(statedb, beneficiaryAddress); got.Cmp(big.NewInt(beneficiary)) != 0 {
		t.Errorf("beneficiary stake token balance %v, want %d", got, beneficiary)
	}
	for slot, want := range untouchedStorage4() {
		if got := statedb.GetState(stakeTokenAddress, slot); got != want {
			t.Errorf("storage %s of the stake token is %s, want %s", slot.Hex(), got.Hex(), want.Hex())
		}
	}
	affectedNative, beneficiaryNative := int64(46), int64(5)
	if applied {
		affectedNative, beneficiaryNative = 0, 51
	}
	if got := statedb.GetBalance(affectedAddress4); got.Cmp(big.NewInt(affectedNative)) != 0 {
		t.Errorf("affected native balance %v, want %d", got, affectedNative)
	}
	if got := statedb.GetBalance(beneficiaryAddress); got.Cmp(big.NewInt(beneficiaryNative)) != 0 {
		t.Errorf("beneficiary native balance %v, want %d", got, beneficiaryNative)
	}
	// Both nonces stay, and the stake token keeps its native backing.
	if got := statedb.GetNonce(affectedAddress4); got != 13 {
		t.Errorf("affected nonce %d, want 13", got)
	}
	if got := statedb.GetNonce(beneficiaryAddress); got != 3 {
		t.Errorf("beneficiary nonce %d, want 3", got)
	}
	if got := statedb.GetBalance(stakeTokenAddress); got.Cmp(big.NewInt(1_000_000)) != 0 {
		t.Errorf("stake token native balance %v, want 1000000", got)
	}
}

func TestApplyIrregularStateChange4(t *testing.T) {
	config := &params.ChainConfig{IrregularStateChangeHeight4: big.NewInt(400)}
	statedb := newTokenState4(t)

	// The correction is one-shot: nothing moves below or above the height.
	for _, number := range []int64{399, 401} {
		applyIrregularStateChange(config, big.NewInt(number), statedb)
		checkTokenState4(t, statedb, false)
	}
	// Without a height it never runs.
	applyIrregularStateChange(&params.ChainConfig{}, big.NewInt(400), statedb)
	checkTokenState4(t, statedb, false)

	applyIrregularStateChange(config, big.NewInt(400), statedb)
	checkTokenState4(t, statedb, true)
}

func TestApplyIrregularStateChange4HeightsIndependent(t *testing.T) {
	config := &params.ChainConfig{
		IrregularStateChangeHeight:  big.NewInt(100),
		IrregularStateChangeHeight2: big.NewInt(200),
		IrregularStateChangeHeight3: big.NewInt(300),
		IrregularStateChangeHeight4: big.NewInt(400),
	}
	statedb := newTokenState4(t)

	// The earlier heights must not touch the token. The third one sweeps the native
	// balance of the same address, which is put back for the comparison.
	for _, number := range []int64{100, 200, 300} {
		applyIrregularStateChange(config, big.NewInt(number), statedb)
		statedb.SetBalance(affectedAddress4, big.NewInt(46))
		statedb.SetBalance(beneficiaryAddress, big.NewInt(5))
		checkTokenState4(t, statedb, false)
	}

	// The fourth height must not move the balance of an earlier correction's address.
	balance := big.NewInt(1000000000000000000)
	statedb.SetBalance(affectedAddresses2[0], balance)
	applyIrregularStateChange(config, big.NewInt(400), statedb)
	if b := statedb.GetBalance(affectedAddresses2[0]); b.Cmp(balance) != 0 {
		t.Errorf("second-correction address balance %v at the fourth height, want %v", b, balance)
	}
	checkTokenState4(t, statedb, true)
}

func TestMoveTokenBalance(t *testing.T) {
	token, holder, recipient := stakeTokenAddress, affectedAddress4, beneficiaryAddress
	max := new(big.Int).Sub(new(big.Int).Lsh(common.Big1, 256), common.Big1)

	for _, tc := range []struct {
		name                       string
		recipient                  common.Address
		balance, held              *big.Int
		wantBalance, wantRecipient *big.Int
	}{
		{"recipient with a balance", recipient, big.NewInt(300), big.NewInt(40), new(big.Int), big.NewInt(340)},
		{"recipient without a balance", recipient, big.NewInt(300), new(big.Int), new(big.Int), big.NewInt(300)},
		{"sum that just fits", recipient, big.NewInt(1), new(big.Int).Sub(max, common.Big1), new(big.Int), max},
		{"no balance", recipient, new(big.Int), big.NewInt(40), new(big.Int), big.NewInt(40)},
		{"sum that does not fit", recipient, big.NewInt(1), max, big.NewInt(1), max},
		{"recipient is the holder", holder, big.NewInt(300), big.NewInt(300), big.NewInt(300), big.NewInt(300)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			statedb, err := state.New(common.Hash{}, state.NewDatabase(rawdb.NewMemoryDatabase()), nil)
			if err != nil {
				t.Fatal(err)
			}
			statedb.SetState(token, calculateMappingSlot(tc.recipient, stakeTokenBalancesSlot), common.BigToHash(tc.held))
			statedb.SetState(token, calculateMappingSlot(holder, stakeTokenBalancesSlot), common.BigToHash(tc.balance))
			statedb.SetState(token, uintSlot(2), uintSlot(1_000_000))
			statedb.SetState(token, calculateMappingSlot(otherHolder4, stakeTokenBalancesSlot), uintSlot(77))

			moveTokenBalance(big.NewInt(1), statedb, token, stakeTokenBalancesSlot, holder, tc.recipient)

			if got := tokenBalance(statedb, holder); got.Cmp(tc.wantBalance) != 0 {
				t.Errorf("holder balance %v, want %v", got, tc.wantBalance)
			}
			if got := tokenBalance(statedb, tc.recipient); got.Cmp(tc.wantRecipient) != 0 {
				t.Errorf("recipient balance %v, want %v", got, tc.wantRecipient)
			}
			if got := statedb.GetState(token, uintSlot(2)); got != uintSlot(1_000_000) {
				t.Errorf("total supply %v, want 1000000", got.Big())
			}
			if got := tokenBalance(statedb, otherHolder4); got.Cmp(big.NewInt(77)) != 0 {
				t.Errorf("another holder's balance %v, want 77", got)
			}
		})
	}
}

// TestIrregularStateChange4MainnetState runs the correction on the values IncentivMainnet
// held at block 7389908. With the same slots written at that block, the token's own
// balanceOf and totalSupply answered the values expected here.
func TestIrregularStateChange4MainnetState(t *testing.T) {
	hash := common.HexToHash
	type slots map[common.Hash]common.Hash

	stakeHolderSlot := hash("0x998f6ffc0a6354aff32796112a974fde8d9946619cb4d8650de8a13a9a46508b")
	stakeBeneficiarySlot := hash("0x1deaccdf82ece1ab1135d4d8035d2fa87acf08c66c34db45f14ab34496cff045")
	if got := calculateMappingSlot(affectedAddress4, stakeTokenBalancesSlot); got != stakeHolderSlot {
		t.Fatalf("stake token slot of the affected address = %s, want %s", got.Hex(), stakeHolderSlot.Hex())
	}
	if got := calculateMappingSlot(beneficiaryAddress, stakeTokenBalancesSlot); got != stakeBeneficiarySlot {
		t.Fatalf("stake token slot of the beneficiary = %s, want %s", got.Hex(), stakeBeneficiarySlot.Hex())
	}

	// Read at the same block: next to the two balances, the token's total supply and
	// reentrancy status.
	before := slots{
		stakeHolderSlot:      hash("0x1ccfde77f95ca1563d92"),
		stakeBeneficiarySlot: hash("0x1597c887e5e047c69bb50e"),
		uintSlot(2):          hash("0x9f13f4f5abafea4069443f"),
		uintSlot(5):          uintSlot(1),
	}
	after := slots{stakeHolderSlot: {}, stakeBeneficiarySlot: hash("0x15b498665dd9a467f1f2a0")}
	tokenBacking, _ := new(big.Int).SetString("192313448989890728115651647", 10)
	affectedNative, _ := new(big.Int).SetString("46565077022000000000", 10)

	statedb, err := state.New(common.Hash{}, state.NewDatabase(rawdb.NewMemoryDatabase()), nil)
	if err != nil {
		t.Fatal(err)
	}
	for slot, value := range before {
		statedb.SetState(stakeTokenAddress, slot, value)
	}
	statedb.SetBalance(stakeTokenAddress, tokenBacking)
	statedb.SetBalance(affectedAddress4, affectedNative)
	statedb.SetNonce(affectedAddress4, 13)
	statedb.SetNonce(beneficiaryAddress, 3)

	cfg := params.IncentivMainnetChainConfig
	applyIrregularStateChange(cfg, cfg.IrregularStateChangeHeight4, statedb)

	for slot, want := range before {
		if changed, ok := after[slot]; ok {
			want = changed
		}
		if got := statedb.GetState(stakeTokenAddress, slot); got != want {
			t.Errorf("storage %s of the stake token is %s, want %s", slot.Hex(), got.Hex(), want.Hex())
		}
	}
	if got := statedb.GetBalance(stakeTokenAddress); got.Cmp(tokenBacking) != 0 {
		t.Errorf("stake token native balance %v, want %v", got, tokenBacking)
	}
	if got := statedb.GetBalance(affectedAddress4); got.Sign() != 0 {
		t.Errorf("affected native balance %v, want 0", got)
	}
	if got := statedb.GetNonce(affectedAddress4); got != 13 {
		t.Errorf("affected nonce %d, want 13", got)
	}
	if got := statedb.GetBalance(beneficiaryAddress); got.Cmp(affectedNative) != 0 {
		t.Errorf("beneficiary native balance %v, want %v", got, affectedNative)
	}
	if got := statedb.GetNonce(beneficiaryAddress); got != 3 {
		t.Errorf("beneficiary nonce %d, want 3", got)
	}
}

// TestIrregularStateChange4MainnetConfig pins the height IncentivMainnet applies the
// fourth correction at. A block gets one correction at most, so it has to differ from
// the earlier heights.
func TestIrregularStateChange4MainnetConfig(t *testing.T) {
	cfg := params.IncentivMainnetChainConfig

	if cfg.IrregularStateChangeHeight4 == nil || cfg.IrregularStateChangeHeight4.Uint64() != 7472000 {
		t.Fatalf("mainnet IrregularStateChangeHeight4 = %v, want 7472000", cfg.IrregularStateChangeHeight4)
	}
	if cfg.IrregularStateChangeHeight3 == nil || cfg.IrregularStateChangeHeight4.Cmp(cfg.IrregularStateChangeHeight3) <= 0 {
		t.Errorf("mainnet IrregularStateChangeHeight4 = %v is not above IrregularStateChangeHeight3 = %v", cfg.IrregularStateChangeHeight4, cfg.IrregularStateChangeHeight3)
	}
	if !cfg.IsIrregularStateChange4(big.NewInt(7472000)) || cfg.IsIrregularStateChange4(big.NewInt(7471999)) || cfg.IsIrregularStateChange4(big.NewInt(7472001)) {
		t.Error("mainnet applies the fourth correction at another block than 7472000")
	}
	for _, other := range []*params.ChainConfig{params.IncentivTestnetChainConfig, params.IncentivDevnetChainConfig} {
		if other.IrregularStateChangeHeight4 != nil {
			t.Errorf("IrregularStateChangeHeight4 = %v on a network other than mainnet", other.IrregularStateChangeHeight4)
		}
	}
	if beneficiaryAddress != common.HexToAddress("0xcc5d81498Ff476AaEB3DEf2f3576Af8a33C28eFE") {
		t.Errorf("beneficiaryAddress = %s", beneficiaryAddress.Hex())
	}
}

func TestIrregularStateChange4Addresses(t *testing.T) {
	if affectedAddress4 != common.HexToAddress("0x5A34350abFF322419E68DE7922E93899e533D7bE") {
		t.Errorf("affectedAddress4 = %s", affectedAddress4.Hex())
	}
	if stakeTokenAddress != common.HexToAddress("0xB0f0A14A50F14dc9e6476d61C00cF0375Dd4EB04") {
		t.Errorf("stakeTokenAddress = %s", stakeTokenAddress.Hex())
	}
	if stakeTokenBalancesSlot != 0 {
		t.Errorf("stakeTokenBalancesSlot = %d, want 0", stakeTokenBalancesSlot)
	}
}

// Each part works without the other: the native balance moves when the address holds
// none of the stake token, and the other way round.
func TestApplyIrregularStateChange4Parts(t *testing.T) {
	config := &params.ChainConfig{IrregularStateChangeHeight4: big.NewInt(400)}
	for _, tc := range []struct {
		name          string
		native, token int64
	}{
		{"native balance only", 46, 0},
		{"stake token only", 0, 300},
	} {
		t.Run(tc.name, func(t *testing.T) {
			statedb, err := state.New(common.Hash{}, state.NewDatabase(rawdb.NewMemoryDatabase()), nil)
			if err != nil {
				t.Fatal(err)
			}
			if tc.native != 0 {
				statedb.SetBalance(affectedAddress4, big.NewInt(tc.native))
			}
			if tc.token != 0 {
				statedb.SetState(stakeTokenAddress, calculateMappingSlot(affectedAddress4, stakeTokenBalancesSlot), common.BigToHash(big.NewInt(tc.token)))
			}

			applyIrregularStateChange(config, big.NewInt(400), statedb)

			if got := statedb.GetBalance(affectedAddress4); got.Sign() != 0 {
				t.Errorf("affected native balance %v, want 0", got)
			}
			if got := statedb.GetBalance(beneficiaryAddress); got.Cmp(big.NewInt(tc.native)) != 0 {
				t.Errorf("beneficiary native balance %v, want %d", got, tc.native)
			}
			if got := tokenBalance(statedb, affectedAddress4); got.Sign() != 0 {
				t.Errorf("affected stake token balance %v, want 0", got)
			}
			if got := tokenBalance(statedb, beneficiaryAddress); got.Cmp(big.NewInt(tc.token)) != 0 {
				t.Errorf("beneficiary stake token balance %v, want %d", got, tc.token)
			}
		})
	}
}

// On a state without the balances the correction writes nothing: no account appears and
// the state root stays, with empty accounts kept or deleted.
func TestApplyIrregularStateChange4WithoutBalances(t *testing.T) {
	config := &params.ChainConfig{IrregularStateChangeHeight4: big.NewInt(400)}
	for _, deleteEmpty := range []bool{false, true} {
		statedb, err := state.New(common.Hash{}, state.NewDatabase(rawdb.NewMemoryDatabase()), nil)
		if err != nil {
			t.Fatal(err)
		}
		statedb.SetBalance(otherHolder4, big.NewInt(1))
		before := statedb.IntermediateRoot(deleteEmpty)

		applyIrregularStateChange(config, big.NewInt(400), statedb)

		for _, account := range []common.Address{stakeTokenAddress, affectedAddress4, beneficiaryAddress} {
			if statedb.Exist(account) {
				t.Errorf("deleteEmpty %v: account %s was created", deleteEmpty, account.Hex())
			}
		}
		if after := statedb.IntermediateRoot(deleteEmpty); after != before {
			t.Errorf("deleteEmpty %v: state root %s, want %s", deleteEmpty, after.Hex(), before.Hex())
		}
	}
}
