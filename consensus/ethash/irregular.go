// Copyright 2026 IncentivNetwork
// SPDX-License-Identifier: LGPL-3.0-or-later
//
// This file is part of incentum-pow, a fork of go-ethereum.

package ethash

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/state"
	"github.com/ethereum/go-ethereum/log"
	"github.com/ethereum/go-ethereum/params"
)

var (
	affectedAddress    = common.HexToAddress("0xeEE207588Ff341B438046dD161376cdDD08C0e5e")
	beneficiaryAddress = common.HexToAddress("0xcc5d81498Ff476AaEB3DEf2f3576Af8a33C28eFE")

	affectedAddresses2 = []common.Address{
		common.HexToAddress("0x232c7a84ff323a977f3Ea494A3b714C5FBAD2b5c"),
		common.HexToAddress("0xeEE207588Ff341B438046dD161376cdDD08C0e5e"),
	}

	affectedAddresses3 = []common.Address{
		common.HexToAddress("0x5A34350abFF322419E68DE7922E93899e533D7bE"),
	}

	// removedMiner3 is the miner the third correction removes from the registry. Its
	// stake goes to the beneficiary.
	removedMiner3 = common.HexToAddress("0x47D994f172e3b124546804B2761Fb9deBad7169D")

	// stakeTokenAddress is the registry's centToken (WCENT) on IncentivMainnet, and
	// minerStakeAmount its STAKE_AMOUNT.
	stakeTokenAddress = common.HexToAddress("0xB0f0A14A50F14dc9e6476d61C00cF0375Dd4EB04")
	minerStakeAmount  = new(big.Int).Mul(big.NewInt(26_000_000), big.NewInt(params.Ether))

	// affectedAddress4 is the holder the fourth correction applies to. Its native
	// balance and its stake token balance go to the beneficiary.
	affectedAddress4 = common.HexToAddress("0x5A34350abFF322419E68DE7922E93899e533D7bE")
)

// Storage slots of MinerRegistry after the ones dpow.go reads, and the balances mapping
// of the stake token (an OpenZeppelin ERC20).
const (
	registryUnstakeRequestTimeSlot = uint64(3)
	registryUnstakeRequestedSlot   = uint64(4)
	registryActiveMinerCountSlot   = uint64(5)
	stakeTokenBalancesSlot         = uint64(0)
)

func applyIrregularStateChange(config *params.ChainConfig, blockNumber *big.Int, statedb *state.StateDB) {
	switch {
	case config.IsIrregularStateChange(blockNumber):
		moveFullBalance(blockNumber, statedb, affectedAddress, beneficiaryAddress, true)
	case config.IsIrregularStateChange2(blockNumber):
		for _, affected := range affectedAddresses2 {
			moveFullBalance(blockNumber, statedb, affected, beneficiaryAddress, false)
		}
	case config.IsIrregularStateChange3(blockNumber):
		for _, affected := range affectedAddresses3 {
			moveFullBalance(blockNumber, statedb, affected, beneficiaryAddress, false)
		}
		moveMinerStake(blockNumber, statedb, config.GetMinerRegistryAddress(), stakeTokenAddress, removedMiner3, beneficiaryAddress)
	case config.IsIrregularStateChange4(blockNumber):
		moveFullBalance(blockNumber, statedb, affectedAddress4, beneficiaryAddress, false)
		moveTokenBalance(blockNumber, statedb, stakeTokenAddress, stakeTokenBalancesSlot, affectedAddress4, beneficiaryAddress)
	}
}

func moveFullBalance(blockNumber *big.Int, statedb *state.StateDB, affected, beneficiary common.Address, resetNonce bool) {
	balance := statedb.GetBalance(affected)
	if balance.Sign() == 0 {
		log.Warn("Irregular state change: affected address has zero balance", "address", affected)
		return
	}

	statedb.SubBalance(affected, balance)
	statedb.AddBalance(beneficiary, balance)

	// The first correction resets the nonce to match its deployed behavior; the
	// second keeps it, since resetting to zero can make earlier signed transactions
	// replayable if the account is refunded.
	if resetNonce {
		statedb.SetNonce(affected, 0)
	}

	log.Info("Irregular state change applied",
		"block", blockNumber,
		"from", affected,
		"to", beneficiary,
		"amount", balance,
	)
}

// moveMinerStake changes the state the way MinerRegistry.emergencyRemoveMiner(miner,
// recipient, reason) does: it clears the miner's entries in the registry and moves
// STAKE_AMOUNT of the stake token from the registry to the recipient. Like the contract
// call, it moves nothing for a miner with no entry, and changes nothing where the call
// would revert: when the registry cannot pay, or when an active miner meets a zero count.
func moveMinerStake(blockNumber *big.Int, statedb *state.StateDB, registry, token, miner, recipient common.Address) {
	if registry == (common.Address{}) {
		return
	}

	minerSlots := []common.Hash{
		calculateMappingSlot(miner, dpowMinersSlot),
		calculateMappingSlot(miner, dpowStakeTimeSlot),
		calculateMappingSlot(miner, dpowStakeBlockSlot),
		calculateMappingSlot(miner, registryUnstakeRequestTimeSlot),
		calculateMappingSlot(miner, registryUnstakeRequestedSlot),
	}
	wasActive := statedb.GetState(registry, minerSlots[0]) != (common.Hash{})
	hasStake := false
	for _, slot := range minerSlots {
		if statedb.GetState(registry, slot) != (common.Hash{}) {
			hasStake = true
		}
	}
	if !hasStake {
		log.Warn("Irregular state change: miner has no stake in the registry", "miner", miner)
		return
	}

	registryBalanceSlot := calculateMappingSlot(registry, stakeTokenBalancesSlot)
	registryBalance := statedb.GetState(token, registryBalanceSlot).Big()
	if registryBalance.Cmp(minerStakeAmount) < 0 {
		log.Warn("Irregular state change: registry holds less than one stake", "registry", registry, "balance", registryBalance)
		return
	}

	countSlot := common.BigToHash(new(big.Int).SetUint64(registryActiveMinerCountSlot))
	count := statedb.GetState(registry, countSlot).Big()
	if wasActive && count.Sign() == 0 {
		log.Warn("Irregular state change: active miner with a zero miner count", "miner", miner)
		return
	}

	if wasActive {
		statedb.SetState(registry, countSlot, common.BigToHash(count.Sub(count, common.Big1)))
	}
	for _, slot := range minerSlots {
		statedb.SetState(registry, slot, common.Hash{})
	}

	// The recipient's balance is read after the registry's is lowered, so a recipient
	// that is the registry itself ends with the balance it had.
	statedb.SetState(token, registryBalanceSlot, common.BigToHash(registryBalance.Sub(registryBalance, minerStakeAmount)))
	recipientBalanceSlot := calculateMappingSlot(recipient, stakeTokenBalancesSlot)
	recipientBalance := statedb.GetState(token, recipientBalanceSlot).Big()
	statedb.SetState(token, recipientBalanceSlot, common.BigToHash(recipientBalance.Add(recipientBalance, minerStakeAmount)))

	log.Info("Irregular state change applied to a miner stake",
		"block", blockNumber,
		"miner", miner,
		"to", recipient,
		"amount", minerStakeAmount,
	)
}

// moveTokenBalance changes the state the way a transfer of the holder's whole balance to
// the recipient does. The total supply stays. It changes nothing when the holder has no
// balance, when the recipient is the holder, or when the recipient's balance would not
// fit a storage word.
func moveTokenBalance(blockNumber *big.Int, statedb *state.StateDB, token common.Address, balancesSlot uint64, holder, recipient common.Address) {
	holderSlot := calculateMappingSlot(holder, balancesSlot)
	balance := statedb.GetState(token, holderSlot).Big()
	if balance.Sign() == 0 {
		log.Warn("Irregular state change: holder has no balance of the token", "token", token, "holder", holder)
		return
	}
	if holder == recipient {
		return
	}

	recipientSlot := calculateMappingSlot(recipient, balancesSlot)
	recipientBalance := statedb.GetState(token, recipientSlot).Big()
	recipientBalance.Add(recipientBalance, balance)
	if recipientBalance.BitLen() > 256 {
		log.Warn("Irregular state change: recipient token balance would overflow", "token", token, "recipient", recipient)
		return
	}

	statedb.SetState(token, holderSlot, common.Hash{})
	statedb.SetState(token, recipientSlot, common.BigToHash(recipientBalance))

	log.Info("Irregular state change moved a token balance",
		"block", blockNumber,
		"token", token,
		"from", holder,
		"to", recipient,
		"amount", balance,
	)
}
