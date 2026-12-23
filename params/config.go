// Copyright 2016 The go-ethereum Authors
// This file is part of the go-ethereum library.
//
// The go-ethereum library is free software: you can redistribute it and/or modify
// it under the terms of the GNU Lesser General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// The go-ethereum library is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Lesser General Public License for more details.
//
// You should have received a copy of the GNU Lesser General Public License
// along with the go-ethereum library. If not, see <http://www.gnu.org/licenses/>.

package params

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"golang.org/x/crypto/sha3"
)

// Genesis hashes to enforce below configs on.
var (
	MainnetGenesisHash         = common.HexToHash("0xd4e56740f876aef8c010b86a40d5f56745a118d0906a34e69aec8c0db1cb8fa3")
	SepoliaGenesisHash         = common.HexToHash("0x25a5cc106eea7138acab33231d7160d69cb777ee0c2c553fcddf5138993e6dd9")
	RinkebyGenesisHash         = common.HexToHash("0x6341fd3daf94b748c72ced5a5b26028f2474f5f00d824504e4fa37a75767e177")
	GoerliGenesisHash          = common.HexToHash("0xbf7e331f7f7c1dd2e05159666b3bf8bc7a8a3a9eb1d518969eab529dd9b88c1a")
	IncentivTestnetGenesisHash = common.HexToHash("0xfdd345ccc24a0cbc1fdb136949c66387691e3fe3fd4b1a9960f99d4341c309bd")
	IncentivMainnetGenesisHash = common.HexToHash("0x08c68c7667787a081a2bef5ddae2f09b968f2ac6a873929cae4591c475376c73")
	IncentivDevnetGenesisHash  = common.HexToHash("0x08c68c7667787a081a2bef5ddae2f09b968f2ac6a873929cae4591c475376c73")
)

// FeePool contract addresses for different networks.
var (
	DefaultFeePoolAddress         = common.HexToAddress("0xEaCA46260024f4b5a76fccCCa85716B626888361") // Default address for unknown networks (calculated from test mnemonic)
	IncentivTestnetFeePoolAddress = common.HexToAddress("0xDCe91614dDf6665d93105D5aCDdaDC02bc64Ed45") // FeeDistributor Proxy address for Incentiv Testnet
	IncentivMainnetFeePoolAddress = common.HexToAddress("0x9a86f26E7eC81A9e4d97bE2200fa7b66A82046B2") // FeeDistributor Proxy address for Incentiv Mainnet
	IncentivDevnetFeePoolAddress  = common.HexToAddress("0x9a86f26E7eC81A9e4d97bE2200fa7b66A82046B2") // FeeDistributor Proxy address for Incentiv Devnet
)

// TrustedCheckpoints associates each known checkpoint with the genesis hash of
// the chain it belongs to.
var TrustedCheckpoints = map[common.Hash]*TrustedCheckpoint{
	MainnetGenesisHash: MainnetTrustedCheckpoint,
	SepoliaGenesisHash: SepoliaTrustedCheckpoint,
	RinkebyGenesisHash: RinkebyTrustedCheckpoint,
	GoerliGenesisHash:  GoerliTrustedCheckpoint,
}

// CheckpointOracles associates each known checkpoint oracles with the genesis hash of
// the chain it belongs to.
var CheckpointOracles = map[common.Hash]*CheckpointOracleConfig{
	MainnetGenesisHash: MainnetCheckpointOracle,
	RinkebyGenesisHash: RinkebyCheckpointOracle,
	GoerliGenesisHash:  GoerliCheckpointOracle,
}

func newUint64(val uint64) *uint64 { return &val }

func newAddress(val common.Address) *common.Address {
	return &val
}

var (
	MainnetTerminalTotalDifficulty, _ = new(big.Int).SetString("58_750_000_000_000_000_000_000", 0)

	// MainnetChainConfig is the chain parameters to run a node on the main network.
	MainnetChainConfig = &ChainConfig{
		ChainID:                       big.NewInt(1),
		HomesteadBlock:                big.NewInt(1_150_000),
		DAOForkBlock:                  big.NewInt(1_920_000),
		DAOForkSupport:                true,
		EIP150Block:                   big.NewInt(2_463_000),
		EIP155Block:                   big.NewInt(2_675_000),
		EIP158Block:                   big.NewInt(2_675_000),
		ByzantiumBlock:                big.NewInt(4_370_000),
		ConstantinopleBlock:           big.NewInt(7_280_000),
		PetersburgBlock:               big.NewInt(7_280_000),
		IstanbulBlock:                 big.NewInt(9_069_000),
		MuirGlacierBlock:              big.NewInt(9_200_000),
		BerlinBlock:                   big.NewInt(12_244_000),
		LondonBlock:                   big.NewInt(12_965_000),
		FeePoolBlock:                  big.NewInt(13_000_000),
		ZeroRewardBlock:               nil, // No zero reward fork planned for mainnet
		ArrowGlacierBlock:             big.NewInt(13_773_000),
		GrayGlacierBlock:              big.NewInt(15_050_000),
		TerminalTotalDifficulty:       MainnetTerminalTotalDifficulty, // 58_750_000_000_000_000_000_000
		TerminalTotalDifficultyPassed: true,
		ShanghaiTime:                  newUint64(1755203160),
		Ethash:                        new(EthashConfig),
	}

	// MainnetTrustedCheckpoint contains the light client trusted checkpoint for the main network.
	MainnetTrustedCheckpoint = &TrustedCheckpoint{
		SectionIndex: 506,
		SectionHead:  common.HexToHash("0x3d1a139a6fc7764211236ef7c64d9e8c1fe55b358d7414e25277bac1144486cd"),
		CHTRoot:      common.HexToHash("0xef7fc3321a239a54238593bdf68d82933d903cb533b0d03228a8d958cd35ea77"),
		BloomRoot:    common.HexToHash("0x51d7bfe7c6397b1caa8b1cb046de4aeaf7e7fbd3fb6c726b60bf750de78809e8"),
	}

	// MainnetCheckpointOracle contains a set of configs for the main network oracle.
	MainnetCheckpointOracle = &CheckpointOracleConfig{
		Address: common.HexToAddress("0x9a9070028361F7AAbeB3f2F2Dc07F82C4a98A02a"),
		Signers: []common.Address{
			common.HexToAddress("0x1b2C260efc720BE89101890E4Db589b44E950527"), // Peter
			common.HexToAddress("0x78d1aD571A1A09D60D9BBf25894b44e4C8859595"), // Martin
			common.HexToAddress("0x286834935f4A8Cfb4FF4C77D5770C2775aE2b0E7"), // Zsolt
			common.HexToAddress("0xb86e2B0Ab5A4B1373e40c51A7C712c70Ba2f9f8E"), // Gary
			common.HexToAddress("0x0DF8fa387C602AE62559cC4aFa4972A7045d6707"), // Guillaume
		},
		Threshold: 2,
	}

	// SepoliaChainConfig contains the chain parameters to run a node on the Sepolia test network.
	SepoliaChainConfig = &ChainConfig{
		ChainID:                       big.NewInt(11155111),
		HomesteadBlock:                big.NewInt(0),
		DAOForkBlock:                  nil,
		DAOForkSupport:                true,
		EIP150Block:                   big.NewInt(0),
		EIP155Block:                   big.NewInt(0),
		EIP158Block:                   big.NewInt(0),
		ByzantiumBlock:                big.NewInt(0),
		ConstantinopleBlock:           big.NewInt(0),
		PetersburgBlock:               big.NewInt(0),
		IstanbulBlock:                 big.NewInt(0),
		MuirGlacierBlock:              big.NewInt(0),
		BerlinBlock:                   big.NewInt(0),
		LondonBlock:                   big.NewInt(0),
		FeePoolBlock:                  big.NewInt(0),
		ZeroRewardBlock:               nil, // No zero reward fork for Sepolia
		TerminalTotalDifficulty:       big.NewInt(17_000_000_000_000_000),
		TerminalTotalDifficultyPassed: true,
		MergeNetsplitBlock:            big.NewInt(1735371),
		ShanghaiTime:                  newUint64(1677557088),
		Ethash:                        new(EthashConfig),
	}

	// SepoliaTrustedCheckpoint contains the light client trusted checkpoint for the Sepolia test network.
	SepoliaTrustedCheckpoint = &TrustedCheckpoint{
		SectionIndex: 55,
		SectionHead:  common.HexToHash("0xb70ea113ab4db9d6e015c5b55d486713f60c40bda666121914a71ce3aec53a75"),
		CHTRoot:      common.HexToHash("0x206456d8847b66aaf427ed551f55e24cff90241bdb0a02583c761bf8164f78e4"),
		BloomRoot:    common.HexToHash("0x4369228d59a8fe285fee874c636531091e659b3b1294bb978eb159860a1cede2"),
	}

	// RinkebyChainConfig contains the chain parameters to run a node on the Rinkeby test network.
	RinkebyChainConfig = &ChainConfig{
		ChainID:             big.NewInt(4),
		HomesteadBlock:      big.NewInt(1),
		DAOForkBlock:        nil,
		DAOForkSupport:      true,
		EIP150Block:         big.NewInt(2),
		EIP155Block:         big.NewInt(3),
		EIP158Block:         big.NewInt(3),
		ByzantiumBlock:      big.NewInt(1_035_301),
		ConstantinopleBlock: big.NewInt(3_660_663),
		PetersburgBlock:     big.NewInt(4_321_234),
		IstanbulBlock:       big.NewInt(5_435_345),
		MuirGlacierBlock:    nil,
		BerlinBlock:         big.NewInt(8_290_928),
		LondonBlock:         big.NewInt(8_897_988),
		FeePoolBlock:        big.NewInt(8_900_000),
		ZeroRewardBlock:     nil, // No zero reward fork for Rinkeby
		ArrowGlacierBlock:   nil,
		Clique: &CliqueConfig{
			Period: 15,
			Epoch:  30000,
		},
	}

	// RinkebyTrustedCheckpoint contains the light client trusted checkpoint for the Rinkeby test network.
	RinkebyTrustedCheckpoint = &TrustedCheckpoint{
		SectionIndex: 373,
		SectionHead:  common.HexToHash("0x09f6d8f0d08d61025ccf4578dc214220b78013841470d445ed86faab4a5a885a"),
		CHTRoot:      common.HexToHash("0xef72902b944a111e9fdfee5fb69a5e46f68bf11a1f0bd430321f92d6b66987df"),
		BloomRoot:    common.HexToHash("0xd0120268729c51dd6fa2714f7f88527adfecbdb08592c671233ad2e0ad7cd835"),
	}

	// RinkebyCheckpointOracle contains a set of configs for the Rinkeby test network oracle.
	RinkebyCheckpointOracle = &CheckpointOracleConfig{
		Address: common.HexToAddress("0xebe8eFA441B9302A0d7eaECc277c09d20D684540"),
		Signers: []common.Address{
			common.HexToAddress("0xd9c9cd5f6779558b6e0ed4e6acf6b1947e7fa1f3"), // Peter
			common.HexToAddress("0x78d1aD571A1A09D60D9BBf25894b44e4C8859595"), // Martin
			common.HexToAddress("0x286834935f4A8Cfb4FF4C77D5770C2775aE2b0E7"), // Zsolt
			common.HexToAddress("0xb86e2B0Ab5A4B1373e40c51A7C712c70Ba2f9f8E"), // Gary
		},
		Threshold: 2,
	}

	// GoerliChainConfig contains the chain parameters to run a node on the Görli test network.
	GoerliChainConfig = &ChainConfig{
		ChainID:                       big.NewInt(5),
		HomesteadBlock:                big.NewInt(0),
		DAOForkBlock:                  nil,
		DAOForkSupport:                true,
		EIP150Block:                   big.NewInt(0),
		EIP155Block:                   big.NewInt(0),
		EIP158Block:                   big.NewInt(0),
		ByzantiumBlock:                big.NewInt(0),
		ConstantinopleBlock:           big.NewInt(0),
		PetersburgBlock:               big.NewInt(0),
		IstanbulBlock:                 big.NewInt(1_561_651),
		MuirGlacierBlock:              nil,
		BerlinBlock:                   big.NewInt(4_460_644),
		LondonBlock:                   big.NewInt(5_062_605),
		FeePoolBlock:                  big.NewInt(5_065_000),
		ZeroRewardBlock:               nil, // No zero reward fork for Goerli
		ArrowGlacierBlock:             nil,
		TerminalTotalDifficulty:       big.NewInt(10_790_000),
		TerminalTotalDifficultyPassed: true,
		ShanghaiTime:                  newUint64(1678832736),
		Clique: &CliqueConfig{
			Period: 15,
			Epoch:  30000,
		},
	}

	// GoerliTrustedCheckpoint contains the light client trusted checkpoint for the Görli test network.
	GoerliTrustedCheckpoint = &TrustedCheckpoint{
		SectionIndex: 229,
		SectionHead:  common.HexToHash("0xc5a7b57cb4af7b3d4cc251ac5f29acaac94e7464365358e7ad26129083b7729a"),
		CHTRoot:      common.HexToHash("0x54c0d5c756d9c48eda26ea13c2a49c2e31f1cb7dfb01514ddc49f3d24272c77e"),
		BloomRoot:    common.HexToHash("0xd681970a496f6187d089f8c8665a3587b5a78212d79b6ceef97c0dabd0188e56"),
	}

	// GoerliCheckpointOracle contains a set of configs for the Goerli test network oracle.
	GoerliCheckpointOracle = &CheckpointOracleConfig{
		Address: common.HexToAddress("0x18CA0E045F0D772a851BC7e48357Bcaab0a0795D"),
		Signers: []common.Address{
			common.HexToAddress("0x4769bcaD07e3b938B7f43EB7D278Bc7Cb9efFb38"), // Peter
			common.HexToAddress("0x78d1aD571A1A09D60D9BBf25894b44e4C8859595"), // Martin
			common.HexToAddress("0x286834935f4A8Cfb4FF4C77D5770C2775aE2b0E7"), // Zsolt
			common.HexToAddress("0xb86e2B0Ab5A4B1373e40c51A7C712c70Ba2f9f8E"), // Gary
			common.HexToAddress("0x0DF8fa387C602AE62559cC4aFa4972A7045d6707"), // Guillaume
		},
		Threshold: 2,
	}

	// IncentivTestnetChainConfig contains the chain parameters to run a node on the Incentiv test network.
	IncentivTestnetChainConfig = &ChainConfig{
		ChainID:                       big.NewInt(28802),
		HomesteadBlock:                big.NewInt(0),
		DAOForkBlock:                  nil,
		DAOForkSupport:                false,
		EIP150Block:                   big.NewInt(0),
		EIP155Block:                   big.NewInt(0),
		EIP158Block:                   big.NewInt(0),
		ByzantiumBlock:                big.NewInt(0),
		ConstantinopleBlock:           big.NewInt(0),
		PetersburgBlock:               big.NewInt(0),
		IstanbulBlock:                 big.NewInt(0),
		MuirGlacierBlock:              nil,
		BerlinBlock:                   big.NewInt(0),
		LondonBlock:                   big.NewInt(0),
		FeePoolBlock:                  big.NewInt(471000),
		ArrowGlacierBlock:             nil,
		GrayGlacierBlock:              nil,
		FastBlock:                     big.NewInt(319000),
		ZeroRewardBlock:               big.NewInt(471000),
		MergeNetsplitBlock:            nil,
		DPoWTime:                      nil,
		MinerRegistryAddress:          nil,
		IrregularStateChangeHeight:    nil,
		IrregularStateChangeHeight2:   nil,
		IrregularStateChangeHeight3:   nil,
		IrregularStateChangeHeight4:   nil,
		ShanghaiTime:                  newUint64(1755203160),
		WebAuthnStrictTime:            newUint64(1854446400), // 2028-10-06 12:00:00 UTC; activates unless rescheduled
		CancunTime:                    nil,
		PragueTime:                    nil,
		TerminalTotalDifficulty:       nil,
		TerminalTotalDifficultyPassed: false,
		Ethash:                        new(EthashConfig),
		Clique:                        nil,
	}

	// IncentivMainnetChainConfig contains the chain parameters to run a node on the Incentiv main network.
	IncentivMainnetChainConfig = &ChainConfig{
		ChainID:                    big.NewInt(24101),
		HomesteadBlock:             big.NewInt(0),
		DAOForkBlock:               nil,
		DAOForkSupport:             false,
		EIP150Block:                big.NewInt(0),
		EIP155Block:                big.NewInt(0),
		EIP158Block:                big.NewInt(0),
		ByzantiumBlock:             big.NewInt(0),
		ConstantinopleBlock:        big.NewInt(0),
		PetersburgBlock:            big.NewInt(0),
		IstanbulBlock:              big.NewInt(0),
		MuirGlacierBlock:           nil,
		BerlinBlock:                big.NewInt(0),
		LondonBlock:                big.NewInt(0),
		FeePoolBlock:               big.NewInt(0),
		MinBaseFeeBlock:            big.NewInt(1295000),
		MinBaseFeeChangeHeight:     big.NewInt(1582500),
		ArrowGlacierBlock:          nil,
		GrayGlacierBlock:           nil,
		FastBlock:                  big.NewInt(0),
		ZeroRewardBlock:            big.NewInt(0),
		MergeNetsplitBlock:         nil,
		DPoWTime:                   newUint64(1781182800), // 2026-06-11 13:00:00 UTC
		MinerRegistryAddress:       newAddress(common.HexToAddress("0xbe73e1F106Bd96538Be2a30F2eE94264850aFd7E")),
		DPoWMaturityTime:           86400,
		DPoWMaturityBlocks:         17280,
		IrregularStateChangeHeight: big.NewInt(2429000),
		MinBaseFeeContractAddr:     newAddress(common.HexToAddress("0x2Ca84D9e3CCC362FfFE5B669174dC86b98F362AF")),
		ShanghaiTime:               newUint64(1755203160),
		// DynamicMinBaseFeeTime arms the contract-governed EIP-1559 floor on
		// mainnet. Set to a near-future timestamp picked at param-PR prep time
		// so every mainnet node has time to upgrade and restart before head.Time
		// reaches activation. Same compat-safety rationale as DPoWTime above: a
		// future activation timestamp keeps isForkTimestampIncompatible(nil,
		// &future, headTime) returning false on every restart, so the existing
		// mainnet chain DB is accepted as-is and the contract floor engages
		// starting from the first block whose parent.Time >= DynamicMinBaseFeeTime
		// (the activation predicate is parent-time gated — see
		// consensus/misc/eip1559.go and miner/worker.go — which introduces a
		// one-block delay between the timestamp boundary and the first
		// contract-floored block). Contract deployed via
		// script/DeployMinBaseFeeGovernorMainnet.s.sol at address
		// 0x2Ca84D9e3CCC362FfFE5B669174dC86b98F362AF with initial floor
		// 12 600 gwei (= legacy MinBaseFeeUpdated, zero fee-market jump),
		// 24-hour timelock, 13 000-block activation delay, governance =
		// existing DPoW Governance Safe 0x10D9dEEb09bA23b2bD9739F698b3dFa9D8F95Ad4.
		DynamicMinBaseFeeTime:       newUint64(1782259200), // 2026-06-24 00:00:00 UTC
		IrregularStateChangeHeight2: big.NewInt(6676700),
		IrregularStateChangeHeight3: big.NewInt(7378706),
		IrregularStateChangeHeight4: big.NewInt(7472000),
		// Set by the operator for 2026-10-09 00:00:00 UTC. A bundled time
		// activates on its own, so every mainnet node has to carry this release before
		// then; docs/webauthn/rollout.md has the gates and the roll-call.
		WebAuthnStrictTime:            newUint64(1791504000), // 2026-10-09 00:00:00 UTC
		CancunTime:                    nil,
		PragueTime:                    nil,
		TerminalTotalDifficulty:       nil,
		TerminalTotalDifficultyPassed: false,
		Ethash:                        new(EthashConfig),
		Clique:                        nil,
		// The fleet's four producers sign with their own coinbase keys and are listed so that
		// each can make the crossing block. The threshold is the head's total difficulty on
		// 2026-11-12 at 11:29 UTC plus 19.5 hours of mining at 1.175e10 an hour, so the
		// crossing comes at about 07:00 UTC on 2026-11-13. Once crossed, keep an epoch as
		// it is: a node syncing from scratch verifies history against it.
		MinerSignerEpochs: []MinerSignerEpoch{{
			TD: big.NewInt(2_455_690_300_000_000),
			Signers: map[common.Address]common.Address{
				common.HexToAddress("0x47D994f172e3b124546804B2761Fb9deBad7169D"): common.HexToAddress("0x47D994f172e3b124546804B2761Fb9deBad7169D"),
				common.HexToAddress("0xCe3Cc056a1DfF0C9322C4B223e59E963AE18E65B"): common.HexToAddress("0xCe3Cc056a1DfF0C9322C4B223e59E963AE18E65B"),
				common.HexToAddress("0xB000b08374508dEB5FbA1824F337a97197fefb13"): common.HexToAddress("0xB000b08374508dEB5FbA1824F337a97197fefb13"),
				common.HexToAddress("0x9237f2e1E98C3ED9d5fd956BC111b96C3B38dA92"): common.HexToAddress("0x9237f2e1E98C3ED9d5fd956BC111b96C3B38dA92"),
			},
		}, {
			// The second epoch retires the coinbase the third irregular state change removes
			// from the registry. It is listed with a signer nobody holds, so from the
			// threshold on no block with that coinbase is valid; the other three keep their
			// own keys. The threshold is one above the total difficulty of block 7378705, so
			// block 7378706 crosses it and only these three can make it.
			TD: big.NewInt(2_465_711_310_111_226),
			Signers: map[common.Address]common.Address{
				common.HexToAddress("0x47D994f172e3b124546804B2761Fb9deBad7169D"): common.HexToAddress("0x000000000000000000000000000000000000dEaD"),
				common.HexToAddress("0xCe3Cc056a1DfF0C9322C4B223e59E963AE18E65B"): common.HexToAddress("0xCe3Cc056a1DfF0C9322C4B223e59E963AE18E65B"),
				common.HexToAddress("0xB000b08374508dEB5FbA1824F337a97197fefb13"): common.HexToAddress("0xB000b08374508dEB5FbA1824F337a97197fefb13"),
				common.HexToAddress("0x9237f2e1E98C3ED9d5fd956BC111b96C3B38dA92"): common.HexToAddress("0x9237f2e1E98C3ED9d5fd956BC111b96C3B38dA92"),
			},
		}},
	}

	// IncentivDevnetChainConfig contains the chain parameters to run a node on the Incentiv dev network.
	IncentivDevnetChainConfig = &ChainConfig{
		ChainID:             big.NewInt(12730),
		HomesteadBlock:      big.NewInt(0),
		DAOForkBlock:        nil,
		DAOForkSupport:      false,
		EIP150Block:         big.NewInt(0),
		EIP155Block:         big.NewInt(0),
		EIP158Block:         big.NewInt(0),
		ByzantiumBlock:      big.NewInt(0),
		ConstantinopleBlock: big.NewInt(0),
		PetersburgBlock:     big.NewInt(0),
		IstanbulBlock:       big.NewInt(0),
		MuirGlacierBlock:    nil,
		BerlinBlock:         big.NewInt(0),
		LondonBlock:         big.NewInt(0),
		FeePoolBlock:        big.NewInt(0),
		MinBaseFeeBlock:     big.NewInt(21800),
		ArrowGlacierBlock:   nil,
		GrayGlacierBlock:    nil,
		FastBlock:           big.NewInt(0),
		ZeroRewardBlock:     big.NewInt(0),
		MergeNetsplitBlock:  nil,
		// DPoWTime is set to a near-future timestamp to re-enable DPoW on devnet
		// without rewinding the chain or redeploying contracts. Picking a *past*
		// timestamp (e.g. when the original devnet DPoWBlock=274000 was mined)
		// would trip CheckCompatible at every node restart, because stored
		// ChainConfig has storedcfg.DPoWTime == nil — the old field name is
		// silently dropped on JSON unmarshal, no block→timestamp migration is
		// performed — and isForkTimestampIncompatible(nil, &past, headTime)
		// would force a RewindToTime to before any deployed-contract block.
		// Picking a *future* timestamp instead makes both sides of the compat
		// check return false (not forked yet) as long as each node restarts
		// before head.Time reaches DPoWTime; the existing devnet chain DB is
		// accepted as-is, and DPoW enforcement re-engages at block.Time >=
		// DPoWTime. The brief "DPoW off" window between binary upgrade and
		// activation is acceptable because the devnet fleet is small, fully
		// operator-controlled, and has no rogue miner that could exploit it.
		// See DPOW-008-9 for the full rationale.
		DPoWTime:                   newUint64(1781614800), // 2026-06-16 13:00:00 UTC
		MinerRegistryAddress:       newAddress(common.HexToAddress("0xdb6EEC53d173554730e342d6703c4AD3fD78604b")),
		DPoWMaturityTime:           300,
		DPoWMaturityBlocks:         60,
		IrregularStateChangeHeight: nil,
		MinBaseFeeContractAddr:     newAddress(common.HexToAddress("0xaB438B8501f8B9a1EB49DA7C52Ee8c3Bd904934D")),
		ShanghaiTime:               newUint64(1755203160),
		// DynamicMinBaseFeeTime arms the contract-governed EIP-1559 floor on
		// devnet. Set to a near-future timestamp picked at param-PR prep time
		// so every devnet node has time to upgrade and restart before head.Time
		// reaches activation. Same compat-safety
		// rationale as DPoWTime above: a future activation timestamp keeps
		// isForkTimestampIncompatible(nil, &future, headTime) returning false
		// on every restart, so the existing devnet chain DB is accepted as-is
		// and the contract floor engages starting from the first block whose
		// parent.Time >= DynamicMinBaseFeeTime (the activation predicate is
		// parent-time gated — see consensus/misc/eip1559.go and miner/worker.go
		// — which introduces a one-block delay between the timestamp boundary
		// and the first contract-floored block). Contract deployed in tx
		// 0xae84c70b02c2dc3da02ab9d1dc85d73f91b6deb04153cd44cb3a407a569dccd7
		// at block 966206 with initial floor 12600 gwei (= legacy
		// MinBaseFeeUpdated), 10-minute timelock, 100-block activation delay,
		// governance = deployer EOA 0xd2CC08D9AFaBb57BdF2216ED15fceaa9993F3B7b.
		DynamicMinBaseFeeTime:         newUint64(1782142800), // 2026-06-22 15:40:00 UTC
		IrregularStateChangeHeight2:   nil,
		IrregularStateChangeHeight3:   nil,
		IrregularStateChangeHeight4:   nil,
		WebAuthnStrictTime:            newUint64(1791291600), // 2026-10-06 13:00:00 UTC
		CancunTime:                    nil,
		PragueTime:                    nil,
		TerminalTotalDifficulty:       nil,
		TerminalTotalDifficultyPassed: false,
		Ethash:                        new(EthashConfig),
		Clique:                        nil,
		// The devnet miner signs with its own key and is listed so that it can make the
		// crossing block. The threshold is the head's total difficulty on 2026-11-12 at
		// 09:37 UTC plus about 69 minutes of mining at 1.96e9 an hour. Once crossed, keep
		// this epoch as it is: a node syncing from scratch verifies history against it.
		MinerSignerEpochs: []MinerSignerEpoch{{
			TD: big.NewInt(8_847_620_000_000),
			Signers: map[common.Address]common.Address{
				common.HexToAddress("0x270875c5cb93F56011365Ba765D8d0397F0baD8C"): common.HexToAddress("0x270875c5cb93F56011365Ba765D8d0397F0baD8C"),
			},
		}},
	}

	// AllEthashProtocolChanges contains every protocol change (EIPs) introduced
	// and accepted by the Ethereum core developers into the Ethash consensus.
	AllEthashProtocolChanges = &ChainConfig{
		ChainID:                       big.NewInt(1337),
		HomesteadBlock:                big.NewInt(0),
		DAOForkBlock:                  nil,
		DAOForkSupport:                false,
		EIP150Block:                   big.NewInt(0),
		EIP155Block:                   big.NewInt(0),
		EIP158Block:                   big.NewInt(0),
		ByzantiumBlock:                big.NewInt(0),
		ConstantinopleBlock:           big.NewInt(0),
		PetersburgBlock:               big.NewInt(0),
		IstanbulBlock:                 big.NewInt(0),
		MuirGlacierBlock:              big.NewInt(0),
		BerlinBlock:                   big.NewInt(0),
		LondonBlock:                   big.NewInt(0),
		FeePoolBlock:                  big.NewInt(0),
		ArrowGlacierBlock:             big.NewInt(0),
		GrayGlacierBlock:              big.NewInt(0),
		FastBlock:                     big.NewInt(0),
		ZeroRewardBlock:               big.NewInt(0),
		MergeNetsplitBlock:            nil,
		ShanghaiTime:                  newUint64(1755203160),
		CancunTime:                    nil,
		PragueTime:                    nil,
		TerminalTotalDifficulty:       nil,
		TerminalTotalDifficultyPassed: false,
		Ethash:                        new(EthashConfig),
		Clique:                        nil,
	}

	// AllCliqueProtocolChanges contains every protocol change (EIPs) introduced
	// and accepted by the Ethereum core developers into the Clique consensus.
	AllCliqueProtocolChanges = &ChainConfig{
		ChainID:                       big.NewInt(1337),
		HomesteadBlock:                big.NewInt(0),
		DAOForkBlock:                  nil,
		DAOForkSupport:                false,
		EIP150Block:                   big.NewInt(0),
		EIP155Block:                   big.NewInt(0),
		EIP158Block:                   big.NewInt(0),
		ByzantiumBlock:                big.NewInt(0),
		ConstantinopleBlock:           big.NewInt(0),
		PetersburgBlock:               big.NewInt(0),
		IstanbulBlock:                 big.NewInt(0),
		MuirGlacierBlock:              big.NewInt(0),
		BerlinBlock:                   big.NewInt(0),
		LondonBlock:                   big.NewInt(0),
		FeePoolBlock:                  nil,
		ZeroRewardBlock:               big.NewInt(0),
		ArrowGlacierBlock:             nil,
		GrayGlacierBlock:              nil,
		MergeNetsplitBlock:            nil,
		ShanghaiTime:                  newUint64(0), // Enable PUSH0 from genesis
		CancunTime:                    nil,
		PragueTime:                    nil,
		TerminalTotalDifficulty:       nil,
		TerminalTotalDifficultyPassed: false,
		Ethash:                        nil,
		Clique:                        &CliqueConfig{Period: 0, Epoch: 30000},
	}

	// TestChainConfig contains every protocol change (EIPs) introduced
	// and accepted by the Ethereum core developers for testing proposes.
	TestChainConfig = &ChainConfig{
		ChainID:                       big.NewInt(1),
		HomesteadBlock:                big.NewInt(0),
		DAOForkBlock:                  nil,
		DAOForkSupport:                false,
		EIP150Block:                   big.NewInt(0),
		EIP155Block:                   big.NewInt(0),
		EIP158Block:                   big.NewInt(0),
		ByzantiumBlock:                big.NewInt(0),
		ConstantinopleBlock:           big.NewInt(0),
		PetersburgBlock:               big.NewInt(0),
		IstanbulBlock:                 big.NewInt(0),
		MuirGlacierBlock:              big.NewInt(0),
		BerlinBlock:                   big.NewInt(0),
		LondonBlock:                   big.NewInt(0),
		FeePoolBlock:                  big.NewInt(0),
		ArrowGlacierBlock:             big.NewInt(0),
		GrayGlacierBlock:              big.NewInt(0),
		FastBlock:                     big.NewInt(0),
		ZeroRewardBlock:               big.NewInt(0),
		MergeNetsplitBlock:            nil,
		ShanghaiTime:                  newUint64(0), // Enable PUSH0 from genesis
		CancunTime:                    nil,
		PragueTime:                    nil,
		TerminalTotalDifficulty:       nil,
		TerminalTotalDifficultyPassed: false,
		Ethash:                        new(EthashConfig),
		Clique:                        nil,
	}

	// NonActivatedConfig defines the chain configuration without activating
	// any protocol change (EIPs).
	NonActivatedConfig = &ChainConfig{
		ChainID:                       big.NewInt(1),
		HomesteadBlock:                nil,
		DAOForkBlock:                  nil,
		DAOForkSupport:                false,
		EIP150Block:                   nil,
		EIP155Block:                   nil,
		EIP158Block:                   nil,
		ByzantiumBlock:                nil,
		ConstantinopleBlock:           nil,
		PetersburgBlock:               nil,
		IstanbulBlock:                 nil,
		MuirGlacierBlock:              nil,
		BerlinBlock:                   nil,
		LondonBlock:                   nil,
		ArrowGlacierBlock:             nil,
		GrayGlacierBlock:              nil,
		MergeNetsplitBlock:            nil,
		ShanghaiTime:                  newUint64(0), // Enable PUSH0 from genesis
		CancunTime:                    nil,
		PragueTime:                    nil,
		TerminalTotalDifficulty:       nil,
		TerminalTotalDifficultyPassed: false,
		Ethash:                        new(EthashConfig),
		Clique:                        nil,
	}
	TestRules = TestChainConfig.Rules(new(big.Int), false, 0)
)

// NetworkNames are user friendly names to use in the chain spec banner.
var NetworkNames = map[string]string{
	MainnetChainConfig.ChainID.String():         "mainnet",
	RinkebyChainConfig.ChainID.String():         "rinkeby",
	GoerliChainConfig.ChainID.String():          "goerli",
	SepoliaChainConfig.ChainID.String():         "sepolia",
	IncentivTestnetChainConfig.ChainID.String(): "incentiv-testnet",
	IncentivDevnetChainConfig.ChainID.String():  "incentiv-devnet",
}

// TrustedCheckpoint represents a set of post-processed trie roots (CHT and
// BloomTrie) associated with the appropriate section index and head hash. It is
// used to start light syncing from this checkpoint and avoid downloading the
// entire header chain while still being able to securely access old headers/logs.
type TrustedCheckpoint struct {
	SectionIndex uint64      `json:"sectionIndex"`
	SectionHead  common.Hash `json:"sectionHead"`
	CHTRoot      common.Hash `json:"chtRoot"`
	BloomRoot    common.Hash `json:"bloomRoot"`
}

// HashEqual returns an indicator comparing the itself hash with given one.
func (c *TrustedCheckpoint) HashEqual(hash common.Hash) bool {
	if c.Empty() {
		return hash == common.Hash{}
	}
	return c.Hash() == hash
}

// Hash returns the hash of checkpoint's four key fields(index, sectionHead, chtRoot and bloomTrieRoot).
func (c *TrustedCheckpoint) Hash() common.Hash {
	var sectionIndex [8]byte
	binary.BigEndian.PutUint64(sectionIndex[:], c.SectionIndex)

	w := sha3.NewLegacyKeccak256()
	w.Write(sectionIndex[:])
	w.Write(c.SectionHead[:])
	w.Write(c.CHTRoot[:])
	w.Write(c.BloomRoot[:])

	var h common.Hash
	w.Sum(h[:0])
	return h
}

// Empty returns an indicator whether the checkpoint is regarded as empty.
func (c *TrustedCheckpoint) Empty() bool {
	return c.SectionHead == (common.Hash{}) || c.CHTRoot == (common.Hash{}) || c.BloomRoot == (common.Hash{})
}

// CheckpointOracleConfig represents a set of checkpoint contract(which acts as an oracle)
// config which used for light client checkpoint syncing.
type CheckpointOracleConfig struct {
	Address   common.Address   `json:"address"`
	Signers   []common.Address `json:"signers"`
	Threshold uint64           `json:"threshold"`
}

// FeePoolConfig represents the configuration for the fee pool smart contract.
type FeePoolConfig struct {
	Address common.Address `json:"address"` // Fee pool contract address
}

// ChainConfig is the core config which determines the blockchain settings.
//
// ChainConfig is stored in the database on a per block basis. This means
// that any network, identified by its genesis block, can have its own
// set of configuration options.
type ChainConfig struct {
	ChainID *big.Int `json:"chainId"` // chainId identifies the current chain and is used for replay protection

	HomesteadBlock *big.Int `json:"homesteadBlock,omitempty"` // Homestead switch block (nil = no fork, 0 = already homestead)

	DAOForkBlock   *big.Int `json:"daoForkBlock,omitempty"`   // TheDAO hard-fork switch block (nil = no fork)
	DAOForkSupport bool     `json:"daoForkSupport,omitempty"` // Whether the nodes supports or opposes the DAO hard-fork

	// EIP150 implements the Gas price changes (https://github.com/ethereum/EIPs/issues/150)
	EIP150Block *big.Int `json:"eip150Block,omitempty"` // EIP150 HF block (nil = no fork)
	EIP155Block *big.Int `json:"eip155Block,omitempty"` // EIP155 HF block
	EIP158Block *big.Int `json:"eip158Block,omitempty"` // EIP158 HF block

	ByzantiumBlock         *big.Int `json:"byzantiumBlock,omitempty"`         // Byzantium switch block (nil = no fork, 0 = already on byzantium)
	ConstantinopleBlock    *big.Int `json:"constantinopleBlock,omitempty"`    // Constantinople switch block (nil = no fork, 0 = already activated)
	PetersburgBlock        *big.Int `json:"petersburgBlock,omitempty"`        // Petersburg switch block (nil = same as Constantinople)
	IstanbulBlock          *big.Int `json:"istanbulBlock,omitempty"`          // Istanbul switch block (nil = no fork, 0 = already on istanbul)
	MuirGlacierBlock       *big.Int `json:"muirGlacierBlock,omitempty"`       // Eip-2384 (bomb delay) switch block (nil = no fork, 0 = already activated)
	BerlinBlock            *big.Int `json:"berlinBlock,omitempty"`            // Berlin switch block (nil = no fork, 0 = already on berlin)
	LondonBlock            *big.Int `json:"londonBlock,omitempty"`            // London switch block (nil = no fork, 0 = already on london)
	FeePoolBlock           *big.Int `json:"feePoolBlock,omitempty"`           // Fee pool switch block (nil = no fork, 0 = already on fee pool)
	MinBaseFeeBlock        *big.Int `json:"minBaseFeeBlock,omitempty"`        // Min base fee switch block (nil = no fork, 0 = already activated)
	MinBaseFeeChangeHeight *big.Int `json:"minBaseFeeChangeHeight,omitempty"` // Min base fee change height (not a fork parameter, doesn't affect fork ID)
	ZeroRewardBlock        *big.Int `json:"zeroRewardBlock,omitempty"`        // Zero reward switch block (nil = no fork, 0 = already on zero reward)
	ArrowGlacierBlock      *big.Int `json:"arrowGlacierBlock,omitempty"`      // Eip-4345 (bomb delay) switch block (nil = no fork, 0 = already activated)
	GrayGlacierBlock       *big.Int `json:"grayGlacierBlock,omitempty"`       // Eip-5133 (bomb delay) switch block (nil = no fork, 0 = already activated)
	FastBlock              *big.Int `json:"fastBlock,omitempty"`              // Fast consensus algorithm switch block (nil = no fork, 0 = already activated)
	MergeNetsplitBlock     *big.Int `json:"mergeNetsplitBlock,omitempty"`     // Virtual fork after The Merge to use as a network splitter

	// MinerRegistryAddress is the address of the on-chain MinerRegistry contract.
	// Must be set when DPoWTime is non-nil.
	MinerRegistryAddress *common.Address `json:"minerRegistryAddress,omitempty"`

	// DPoWMaturityTime is the minimum number of seconds a miner must be staked
	// before their blocks are accepted. Defaults to 86400 (24 hours) if zero.
	DPoWMaturityTime uint64 `json:"dpowMaturityTime,omitempty"`

	// DPoWMaturityBlocks is the minimum number of blocks a miner must be staked
	// before their blocks are accepted. Defaults to 17280 if zero.
	DPoWMaturityBlocks uint64 `json:"dpowMaturityBlocks,omitempty"`

	IrregularStateChangeHeight *big.Int `json:"irregularStateChangeHeight,omitempty"` // Irregular state change height for balance correction (not a fork parameter, doesn't affect fork ID)

	IrregularStateChangeHeight2 *big.Int `json:"irregularStateChangeHeight2,omitempty"` // Second irregular state change height for balance correction (not a fork parameter, doesn't affect fork ID)

	IrregularStateChangeHeight3 *big.Int `json:"irregularStateChangeHeight3,omitempty"` // Third irregular state change height for balance and miner stake correction (not a fork parameter, doesn't affect fork ID)

	IrregularStateChangeHeight4 *big.Int `json:"irregularStateChangeHeight4,omitempty"` // Fourth irregular state change height for balance and token balance correction (not a fork parameter, doesn't affect fork ID)

	// MinerSignerEpochs says who signs blocks from a given total difficulty on. A header
	// whose own total difficulty reaches an epoch's TD must carry a signature: by the
	// signer the epoch lists for its coinbase, or by the coinbase's own key if it is not
	// listed. Only a listed signer can produce the block that crosses into an epoch.
	// nil = rule off.
	//
	// Keyed on total difficulty rather than on time or height: a chain no listed signer
	// has crossed with stays below the threshold, so it can never outweigh one past it,
	// whatever its timestamps say. The name stays clear of the Time and Block suffixes
	// so the epochs are not folded into the fork id. See
	// docs/dpow/DPOW_MINER_SIGNATURE.md.
	MinerSignerEpochs []MinerSignerEpoch `json:"minerSignerEpochs,omitempty"`

	// MinBaseFeeContractAddr is the address of the on-chain MinBaseFeeGovernor
	// contract. Must be set when DynamicMinBaseFeeTime is non-nil.
	MinBaseFeeContractAddr *common.Address `json:"minBaseFeeContractAddr,omitempty"`

	// Fork scheduling was switched from blocks to timestamps here

	ShanghaiTime *uint64 `json:"shanghaiTime,omitempty"` // Shanghai switch time (nil = no fork, 0 = already on shanghai)

	// DPoWTime is the Unix timestamp at which Delegated Proof-of-Work activates.
	// nil = never activates, 0 = already activated.
	//
	// DPoW activates AFTER ShanghaiTime, so the activation must be expressed as a
	// timestamp — not a block number — to keep forkid chronologically ordered
	// (block forks first, then time forks). A block-based DPoW fork after a
	// time-based Shanghai fork breaks the EIP-2124 forkid algorithm's implicit
	// block-before-time invariant and produces forkid hash mismatches between
	// pre- and post-DPoW binaries during the rollout window. See post-Merge
	// upstream pattern: ShanghaiTime, CancunTime, PragueTime.
	DPoWTime *uint64 `json:"dpowTime,omitempty"`

	// DynamicMinBaseFeeTime is the Unix timestamp at which the contract-governed
	// minimum base fee floor takes effect. nil = never activates, 0 = already
	// activated. The floor itself is read from MinBaseFeeGovernor contract storage
	// at the parent block's post-state root during block execution.
	//
	// Timestamp-based for the same reason as DPoWTime: this is a post-Shanghai
	// fork, so it must be expressed as a timestamp to keep forkid chronologically
	// ordered (block forks first, then time forks).
	DynamicMinBaseFeeTime *uint64 `json:"dynamicMinBaseFeeTime,omitempty"`

	// WebAuthnStrictTime is the Unix timestamp at which the WebAuthn precompile
	// (0x111) switches to canonical-input parsing. nil = never activates,
	// 0 = already activated.
	//
	// Before activation the precompile locates r,s,x,y purely from the lengths
	// declared inside its input and accepts any input at least long enough to hold
	// them, so bytes past the last field are ignored; it also re-serialises those
	// four words through big.Int and builds its message buffer by appending into
	// the caller-supplied input slice. From activation onwards the input must end
	// exactly at the last field, the four words are taken verbatim from the input,
	// and the message is hashed as a stream, so no buffer is built at all. See
	// core/vm/contracts.go
	// (webAuthnVerify.Run).
	//
	// This changes the value a 0x111 call returns for non-canonically encoded
	// input, so it is a consensus change: every node must run a binary carrying
	// this timestamp before it fires, or it will split from the network.
	//
	// Timestamp-based for the same reason as DPoWTime and DynamicMinBaseFeeTime:
	// this is a post-Shanghai fork, so it must be expressed as a timestamp to keep
	// forkid chronologically ordered (block forks first, then time forks) — see
	// CheckConfigForkOrder.
	WebAuthnStrictTime *uint64 `json:"webauthnStrictTime,omitempty"`

	CancunTime *uint64 `json:"cancunTime,omitempty"` // Cancun switch time (nil = no fork, 0 = already on cancun)
	PragueTime *uint64 `json:"pragueTime,omitempty"` // Prague switch time (nil = no fork, 0 = already on prague)

	// TerminalTotalDifficulty is the amount of total difficulty reached by
	// the network that triggers the consensus upgrade.
	TerminalTotalDifficulty *big.Int `json:"terminalTotalDifficulty,omitempty"`

	// TerminalTotalDifficultyPassed is a flag specifying that the network already
	// passed the terminal total difficulty. Its purpose is to disable legacy sync
	// even without having seen the TTD locally (safer long term).
	TerminalTotalDifficultyPassed bool `json:"terminalTotalDifficultyPassed,omitempty"`

	// Various consensus engines
	Ethash *EthashConfig `json:"ethash,omitempty"`
	Clique *CliqueConfig `json:"clique,omitempty"`
}

// EthashConfig is the consensus engine configs for proof-of-work based sealing.
type EthashConfig struct{}

// String implements the stringer interface, returning the consensus engine details.
func (c *EthashConfig) String() string {
	return "ethash"
}

// CliqueConfig is the consensus engine configs for proof-of-authority based sealing.
type CliqueConfig struct {
	Period uint64 `json:"period"` // Number of seconds between blocks to enforce
	Epoch  uint64 `json:"epoch"`  // Epoch length to reset votes and checkpoint
}

// String implements the stringer interface, returning the consensus engine details.
func (c *CliqueConfig) String() string {
	return "clique"
}

// formatTimestampFork renders a time-based fork's activation timestamp for the
// consensus banner. ts == 0 is rendered as "genesis" (the EIP-2124 semantic for
// "active from chain start"), so private/dev configs with ShanghaiTime: 0 do
// not print a misleading 1970-01-01 wall time; non-zero values are rendered
// as RFC3339 UTC for operator readability.
func formatTimestampFork(ts uint64) string {
	if ts == 0 {
		return "genesis"
	}
	return time.Unix(int64(ts), 0).UTC().Format(time.RFC3339)
}

// Description returns a human-readable description of ChainConfig.
func (c *ChainConfig) Description() string {
	var banner string

	// Create some basinc network config output
	network := NetworkNames[c.ChainID.String()]
	if network == "" {
		network = "unknown"
	}
	banner += fmt.Sprintf("Chain ID:  %v (%s)\n", c.ChainID, network)
	switch {
	case c.Ethash != nil:
		if c.TerminalTotalDifficulty == nil {
			if c.DPoWTime != nil {
				banner += fmt.Sprintf("Consensus: Ethash + DPoW (authorized mining, activates at timestamp %d / %s)\n", *c.DPoWTime, formatTimestampFork(*c.DPoWTime))
			} else {
				banner += "Consensus: Ethash (proof-of-work)\n"
			}
		} else if !c.TerminalTotalDifficultyPassed {
			banner += "Consensus: Beacon (proof-of-stake), merging from Ethash (proof-of-work)\n"
		} else {
			banner += "Consensus: Beacon (proof-of-stake), merged from Ethash (proof-of-work)\n"
		}
	case c.Clique != nil:
		if c.TerminalTotalDifficulty == nil {
			banner += "Consensus: Clique (proof-of-authority)\n"
		} else if !c.TerminalTotalDifficultyPassed {
			banner += "Consensus: Beacon (proof-of-stake), merging from Clique (proof-of-authority)\n"
		} else {
			banner += "Consensus: Beacon (proof-of-stake), merged from Clique (proof-of-authority)\n"
		}
	default:
		banner += "Consensus: unknown\n"
	}
	banner += "\n"

	// Create a list of forks with a short description of them. Forks that only
	// makes sense for mainnet should be optional at printing to avoid bloating
	// the output for testnets and private networks.
	banner += "Pre-Merge hard forks (block based):\n"
	banner += fmt.Sprintf(" - Homestead:                   #%-8v (https://github.com/ethereum/execution-specs/blob/master/network-upgrades/mainnet-upgrades/homestead.md)\n", c.HomesteadBlock)
	if c.DAOForkBlock != nil {
		banner += fmt.Sprintf(" - DAO Fork:                    #%-8v (https://github.com/ethereum/execution-specs/blob/master/network-upgrades/mainnet-upgrades/dao-fork.md)\n", c.DAOForkBlock)
	}
	banner += fmt.Sprintf(" - Tangerine Whistle (EIP 150): #%-8v (https://github.com/ethereum/execution-specs/blob/master/network-upgrades/mainnet-upgrades/tangerine-whistle.md)\n", c.EIP150Block)
	banner += fmt.Sprintf(" - Spurious Dragon/1 (EIP 155): #%-8v (https://github.com/ethereum/execution-specs/blob/master/network-upgrades/mainnet-upgrades/spurious-dragon.md)\n", c.EIP155Block)
	banner += fmt.Sprintf(" - Spurious Dragon/2 (EIP 158): #%-8v (https://github.com/ethereum/execution-specs/blob/master/network-upgrades/mainnet-upgrades/spurious-dragon.md)\n", c.EIP155Block)
	banner += fmt.Sprintf(" - Byzantium:                   #%-8v (https://github.com/ethereum/execution-specs/blob/master/network-upgrades/mainnet-upgrades/byzantium.md)\n", c.ByzantiumBlock)
	banner += fmt.Sprintf(" - Constantinople:              #%-8v (https://github.com/ethereum/execution-specs/blob/master/network-upgrades/mainnet-upgrades/constantinople.md)\n", c.ConstantinopleBlock)
	banner += fmt.Sprintf(" - Petersburg:                  #%-8v (https://github.com/ethereum/execution-specs/blob/master/network-upgrades/mainnet-upgrades/petersburg.md)\n", c.PetersburgBlock)
	banner += fmt.Sprintf(" - Istanbul:                    #%-8v (https://github.com/ethereum/execution-specs/blob/master/network-upgrades/mainnet-upgrades/istanbul.md)\n", c.IstanbulBlock)
	if c.MuirGlacierBlock != nil {
		banner += fmt.Sprintf(" - Muir Glacier:                #%-8v (https://github.com/ethereum/execution-specs/blob/master/network-upgrades/mainnet-upgrades/muir-glacier.md)\n", c.MuirGlacierBlock)
	}
	banner += fmt.Sprintf(" - Berlin:                      #%-8v (https://github.com/ethereum/execution-specs/blob/master/network-upgrades/mainnet-upgrades/berlin.md)\n", c.BerlinBlock)
	banner += fmt.Sprintf(" - London:                      #%-8v (https://github.com/ethereum/execution-specs/blob/master/network-upgrades/mainnet-upgrades/london.md)\n", c.LondonBlock)
	if c.ArrowGlacierBlock != nil {
		banner += fmt.Sprintf(" - Arrow Glacier:               #%-8v (https://github.com/ethereum/execution-specs/blob/master/network-upgrades/mainnet-upgrades/arrow-glacier.md)\n", c.ArrowGlacierBlock)
	}
	if c.GrayGlacierBlock != nil {
		banner += fmt.Sprintf(" - Gray Glacier:                #%-8v (https://github.com/ethereum/execution-specs/blob/master/network-upgrades/mainnet-upgrades/gray-glacier.md)\n", c.GrayGlacierBlock)
	}
	banner += "\n"

	// Add a special section for the merge as it's non-obvious
	if c.TerminalTotalDifficulty == nil {
		banner += "The Merge is not yet available for this network!\n"
		banner += " - Hard-fork specification: https://github.com/ethereum/execution-specs/blob/master/network-upgrades/mainnet-upgrades/paris.md\n"
	} else {
		banner += "Merge configured:\n"
		banner += " - Hard-fork specification:    https://github.com/ethereum/execution-specs/blob/master/network-upgrades/mainnet-upgrades/paris.md\n"
		banner += fmt.Sprintf(" - Network known to be merged: %v\n", c.TerminalTotalDifficultyPassed)
		banner += fmt.Sprintf(" - Total terminal difficulty:  %v\n", c.TerminalTotalDifficulty)
		if c.MergeNetsplitBlock != nil {
			banner += fmt.Sprintf(" - Merge netsplit block:       #%-8v\n", c.MergeNetsplitBlock)
		}
	}
	banner += "\n"

	// Create a list of forks post-merge
	banner += "Post-Merge hard forks (timestamp based):\n"
	if c.ShanghaiTime != nil {
		banner += fmt.Sprintf(" - Shanghai:                    @%-10v (%s) (https://github.com/ethereum/execution-specs/blob/master/network-upgrades/mainnet-upgrades/shanghai.md)\n", *c.ShanghaiTime, formatTimestampFork(*c.ShanghaiTime))
	}
	if c.DPoWTime != nil {
		banner += fmt.Sprintf(" - DPoW:                        @%-10v (%s)\n", *c.DPoWTime, formatTimestampFork(*c.DPoWTime))
	}
	if c.DynamicMinBaseFeeTime != nil {
		banner += fmt.Sprintf(" - DynamicMinBaseFee:           @%-10v (%s)\n", *c.DynamicMinBaseFeeTime, formatTimestampFork(*c.DynamicMinBaseFeeTime))
	}
	if c.WebAuthnStrictTime != nil {
		banner += fmt.Sprintf(" - WebAuthnStrict:              @%-10v (%s)\n", *c.WebAuthnStrictTime, formatTimestampFork(*c.WebAuthnStrictTime))
	}
	for _, epoch := range c.MinerSignerEpochs {
		banner += fmt.Sprintf(" - MinerSigners:                @TD %v (%d signers)\n", epoch.TD, len(epoch.Signers))
	}
	if c.CancunTime != nil {
		banner += fmt.Sprintf(" - Cancun:                      @%-10v (%s)\n", *c.CancunTime, formatTimestampFork(*c.CancunTime))
	}
	if c.PragueTime != nil {
		banner += fmt.Sprintf(" - Prague:                      @%-10v (%s)\n", *c.PragueTime, formatTimestampFork(*c.PragueTime))
	}
	return banner
}

// IsHomestead returns whether num is either equal to the homestead block or greater.
func (c *ChainConfig) IsHomestead(num *big.Int) bool {
	return isBlockForked(c.HomesteadBlock, num)
}

// IsDAOFork returns whether num is either equal to the DAO fork block or greater.
func (c *ChainConfig) IsDAOFork(num *big.Int) bool {
	return isBlockForked(c.DAOForkBlock, num)
}

// IsEIP150 returns whether num is either equal to the EIP150 fork block or greater.
func (c *ChainConfig) IsEIP150(num *big.Int) bool {
	return isBlockForked(c.EIP150Block, num)
}

// IsEIP155 returns whether num is either equal to the EIP155 fork block or greater.
func (c *ChainConfig) IsEIP155(num *big.Int) bool {
	return isBlockForked(c.EIP155Block, num)
}

// IsEIP158 returns whether num is either equal to the EIP158 fork block or greater.
func (c *ChainConfig) IsEIP158(num *big.Int) bool {
	return isBlockForked(c.EIP158Block, num)
}

// IsByzantium returns whether num is either equal to the Byzantium fork block or greater.
func (c *ChainConfig) IsByzantium(num *big.Int) bool {
	return isBlockForked(c.ByzantiumBlock, num)
}

// IsConstantinople returns whether num is either equal to the Constantinople fork block or greater.
func (c *ChainConfig) IsConstantinople(num *big.Int) bool {
	return isBlockForked(c.ConstantinopleBlock, num)
}

// IsMuirGlacier returns whether num is either equal to the Muir Glacier (EIP-2384) fork block or greater.
func (c *ChainConfig) IsMuirGlacier(num *big.Int) bool {
	return isBlockForked(c.MuirGlacierBlock, num)
}

// IsPetersburg returns whether num is either
// - equal to or greater than the PetersburgBlock fork block,
// - OR is nil, and Constantinople is active
func (c *ChainConfig) IsPetersburg(num *big.Int) bool {
	return isBlockForked(c.PetersburgBlock, num) || c.PetersburgBlock == nil && isBlockForked(c.ConstantinopleBlock, num)
}

// IsIstanbul returns whether num is either equal to the Istanbul fork block or greater.
func (c *ChainConfig) IsIstanbul(num *big.Int) bool {
	return isBlockForked(c.IstanbulBlock, num)
}

// IsBerlin returns whether num is either equal to the Berlin fork block or greater.
func (c *ChainConfig) IsBerlin(num *big.Int) bool {
	return isBlockForked(c.BerlinBlock, num)
}

// IsLondon returns whether num is either equal to the London fork block or greater.
func (c *ChainConfig) IsLondon(num *big.Int) bool {
	return isBlockForked(c.LondonBlock, num)
}

// IsZeroReward returns whether num is either equal to the Zero Reward fork block or greater.
func (c *ChainConfig) IsZeroReward(num *big.Int) bool {
	return isBlockForked(c.ZeroRewardBlock, num)
}

// IsFeePool returns whether num is either equal to the Fee Pool fork block or greater.
func (c *ChainConfig) IsFeePool(num *big.Int) bool {
	return isBlockForked(c.FeePoolBlock, num)
}

// IsMinBaseFee returns whether num is either equal to the Min Base Fee fork block or greater.
func (c *ChainConfig) IsMinBaseFee(num *big.Int) bool {
	return isBlockForked(c.MinBaseFeeBlock, num)
}

// IsMinBaseFeeChange returns whether num is either equal to the Min Base Fee Change height or greater.
func (c *ChainConfig) IsMinBaseFeeChange(num *big.Int) bool {
	return isBlockForked(c.MinBaseFeeChangeHeight, num)
}

// IsDynamicMinBaseFee returns whether time is either equal to the Dynamic Min Base Fee fork timestamp or greater.
func (c *ChainConfig) IsDynamicMinBaseFee(time uint64) bool {
	return isTimestampForked(c.DynamicMinBaseFeeTime, time)
}

// IsWebAuthnStrict returns whether time is either equal to the WebAuthnStrict fork
// time or greater, i.e. whether the 0x111 precompile must require canonically
// encoded input.
func (c *ChainConfig) IsWebAuthnStrict(time uint64) bool {
	return isTimestampForked(c.WebAuthnStrictTime, time)
}

// BundledIncentivConfig returns the configuration this binary ships for the Incentiv
// network with the given genesis hash and chain id, or nil for any other chain.
//
// Both have to match. The chain id alone would claim any chain that happens to use one
// of these ids and hand it a schedule built for a different network; the genesis hash
// alone would not separate mainnet from devnet, which share one.
//
// Note what this does and does not exclude. A chain initialised from the genesis.json
// in TESTNET_V2_DEPLOYMENT.md hashes to IncentivTestnetGenesisHash — the config fields
// of a genesis do not enter its block hash — so it matches, and it should: by its
// genesis and chain id it *is* that network, the same way a chain built from Ethereum's
// genesis is Ethereum. What stays outside is a chain with its own genesis, whatever
// chain id it chose.
func BundledIncentivConfig(genesisHash common.Hash, chainID *big.Int) *ChainConfig {
	if chainID == nil {
		return nil
	}
	for _, n := range incentivNetworks {
		if n.genesis == genesisHash && n.config.ChainID != nil && n.config.ChainID.Cmp(chainID) == 0 {
			return n.config
		}
	}
	return nil
}

// IsArrowGlacier returns whether num is either equal to the Arrow Glacier (EIP-4345) fork block or greater.
func (c *ChainConfig) IsArrowGlacier(num *big.Int) bool {
	return isBlockForked(c.ArrowGlacierBlock, num)
}

// IsGrayGlacier returns whether num is either equal to the Gray Glacier (EIP-5133) fork block or greater.
func (c *ChainConfig) IsGrayGlacier(num *big.Int) bool {
	return isBlockForked(c.GrayGlacierBlock, num)
}

// IsFast returns whether num is either equal to the Fast consensus algorithm fork block or greater.
func (c *ChainConfig) IsFast(num *big.Int) bool {
	return isBlockForked(c.FastBlock, num)
}

// IsDPoW returns whether the given block timestamp is at or after the DPoW
// activation timestamp.
func (c *ChainConfig) IsDPoW(time uint64) bool {
	return isTimestampForked(c.DPoWTime, time)
}

// GetMinerRegistryAddress returns the configured miner registry address or zero address if unset.
func (c *ChainConfig) GetMinerRegistryAddress() common.Address {
	if c.MinerRegistryAddress == nil {
		return common.Address{}
	}
	return *c.MinerRegistryAddress
}

// GetDPoWMaturityTime returns the configured maturity time in seconds,
// or the default 24h (86400s) if unset.
func (c *ChainConfig) GetDPoWMaturityTime() uint64 {
	if c.DPoWMaturityTime == 0 {
		return 86400
	}
	return c.DPoWMaturityTime
}

// GetDPoWMaturityBlocks returns the required staking block count as *big.Int.
// Returns the mainnet default (17280) if not explicitly set.
func (c *ChainConfig) GetDPoWMaturityBlocks() *big.Int {
	if c.DPoWMaturityBlocks == 0 {
		return big.NewInt(17_280)
	}
	return new(big.Int).SetUint64(c.DPoWMaturityBlocks)
}

// CheckDPoWConfig validates DPoW-specific chain config invariants.
func (c *ChainConfig) CheckDPoWConfig() error {
	switch {
	case c.DPoWTime == nil:
		return nil
	case c.MinerRegistryAddress == nil || *c.MinerRegistryAddress == (common.Address{}):
		return fmt.Errorf("dpowTime is set to %d but minerRegistryAddress is missing or zero address", *c.DPoWTime)
	default:
		return nil
	}
}

// MinerSignerEpoch is one entry of ChainConfig.MinerSignerEpochs.
type MinerSignerEpoch struct {
	TD      *big.Int                          `json:"td"`      // Total difficulty the epoch starts at
	Signers map[common.Address]common.Address `json:"signers"` // Coinbases that sign with another key, and may cross into the epoch
}

// MinerSignerEpochAt returns the epoch that applies to a header of the given total
// difficulty, or nil below the first one.
func (c *ChainConfig) MinerSignerEpochAt(td *big.Int) *MinerSignerEpoch {
	var epoch *MinerSignerEpoch
	for i := range c.MinerSignerEpochs {
		if td.Cmp(c.MinerSignerEpochs[i].TD) < 0 {
			break
		}
		epoch = &c.MinerSignerEpochs[i]
	}
	return epoch
}

// CheckMinerSignerConfig validates the miner signer epochs. Only ethash reads them, and a
// config that names clique runs clique whether it names ethash too or not. The signed digest
// is bound to the chain id, which has to be one RLP can encode and not the zero of an unset
// value, and MinerSignerEpochAt relies on the order.
func (c *ChainConfig) CheckMinerSignerConfig() error {
	if len(c.MinerSignerEpochs) == 0 {
		return nil
	}
	if c.Ethash == nil {
		return errors.New("minerSignerEpochs is set on a chain that does not run ethash")
	}
	if c.Clique != nil {
		return errors.New("minerSignerEpochs is set on a chain that also sets clique, which runs instead of ethash")
	}
	if c.ChainID == nil {
		return errors.New("minerSignerEpochs is set but chainId is missing")
	}
	if c.ChainID.Sign() <= 0 {
		return fmt.Errorf("minerSignerEpochs is set but chainId %v is not positive", c.ChainID)
	}
	var previous *big.Int
	for i, epoch := range c.MinerSignerEpochs {
		switch {
		case epoch.TD == nil || epoch.TD.Sign() <= 0:
			return fmt.Errorf("minerSignerEpochs[%d] has no positive td", i)
		case previous != nil && epoch.TD.Cmp(previous) <= 0:
			return fmt.Errorf("minerSignerEpochs[%d] td %v does not follow td %v", i, epoch.TD, previous)
		case len(epoch.Signers) == 0:
			return fmt.Errorf("minerSignerEpochs[%d] lists no signers", i)
		}
		for coinbase, signer := range epoch.Signers {
			if coinbase == (common.Address{}) || signer == (common.Address{}) {
				return fmt.Errorf("minerSignerEpochs[%d] lists the zero address", i)
			}
		}
		previous = epoch.TD
	}
	return nil
}

// GetMinBaseFeeContractAddr returns the configured MinBaseFeeGovernor contract
// address, or the zero address when unset.
func (c *ChainConfig) GetMinBaseFeeContractAddr() common.Address {
	if c.MinBaseFeeContractAddr == nil {
		return common.Address{}
	}
	return *c.MinBaseFeeContractAddr
}

// CheckMinBaseFeeConfig validates DynamicMinBaseFee-specific chain config
// invariants. When DynamicMinBaseFeeTime is set, MinBaseFeeContractAddr must
// also be set to a non-zero address.
func (c *ChainConfig) CheckMinBaseFeeConfig() error {
	switch {
	case c.DynamicMinBaseFeeTime == nil:
		return nil
	case c.MinBaseFeeContractAddr == nil || *c.MinBaseFeeContractAddr == (common.Address{}):
		return fmt.Errorf("dynamicMinBaseFeeTime is set to %d but minBaseFeeContractAddr is missing or zero address", *c.DynamicMinBaseFeeTime)
	default:
		return nil
	}
}

// IsIrregularStateChange returns whether num is equal to the irregular state change height.
func (c *ChainConfig) IsIrregularStateChange(num *big.Int) bool {
	if c.IrregularStateChangeHeight == nil || num == nil {
		return false
	}
	return c.IrregularStateChangeHeight.Cmp(num) == 0
}

// IsIrregularStateChange2 returns whether num is equal to the second irregular state change height.
func (c *ChainConfig) IsIrregularStateChange2(num *big.Int) bool {
	if c.IrregularStateChangeHeight2 == nil || num == nil {
		return false
	}
	return c.IrregularStateChangeHeight2.Cmp(num) == 0
}

// IsIrregularStateChange3 returns whether num is equal to the third irregular state change height.
func (c *ChainConfig) IsIrregularStateChange3(num *big.Int) bool {
	if c.IrregularStateChangeHeight3 == nil || num == nil {
		return false
	}
	return c.IrregularStateChangeHeight3.Cmp(num) == 0
}

// IsIrregularStateChange4 returns whether num is equal to the fourth irregular state change height.
func (c *ChainConfig) IsIrregularStateChange4(num *big.Int) bool {
	if c.IrregularStateChangeHeight4 == nil || num == nil {
		return false
	}
	return c.IrregularStateChangeHeight4.Cmp(num) == 0
}

// IsTerminalPoWBlock returns whether the given block is the last block of PoW stage.
func (c *ChainConfig) IsTerminalPoWBlock(parentTotalDiff *big.Int, totalDiff *big.Int) bool {
	if c.TerminalTotalDifficulty == nil {
		return false
	}
	return parentTotalDiff.Cmp(c.TerminalTotalDifficulty) < 0 && totalDiff.Cmp(c.TerminalTotalDifficulty) >= 0
}

// IsShanghai returns whether time is either equal to the Shanghai fork time or greater.
func (c *ChainConfig) IsShanghai(time uint64) bool {
	return isTimestampForked(c.ShanghaiTime, time)
}

// IsCancun returns whether num is either equal to the Cancun fork time or greater.
func (c *ChainConfig) IsCancun(time uint64) bool {
	return isTimestampForked(c.CancunTime, time)
}

// IsPrague returns whether num is either equal to the Prague fork time or greater.
func (c *ChainConfig) IsPrague(time uint64) bool {
	return isTimestampForked(c.PragueTime, time)
}

// CheckCompatible checks whether scheduled fork transitions have been imported
// with a mismatching chain configuration.
func (c *ChainConfig) CheckCompatible(newcfg *ChainConfig, height uint64, time uint64) *ConfigCompatError {
	var (
		bhead = new(big.Int).SetUint64(height)
		btime = time
	)
	// Iterate checkCompatible to find the lowest conflict.
	var lasterr *ConfigCompatError
	for {
		err := c.checkCompatible(newcfg, bhead, btime)
		if err == nil || (lasterr != nil && err.RewindToBlock == lasterr.RewindToBlock && err.RewindToTime == lasterr.RewindToTime) {
			break
		}
		lasterr = err

		if err.RewindToTime > 0 {
			btime = err.RewindToTime
		} else {
			bhead.SetUint64(err.RewindToBlock)
		}
	}
	return lasterr
}

// incentivNetworks is the one table of networks this binary ships a schedule for.
// Both lookups below read it, so they cannot come to disagree about what is ours.
var incentivNetworks = []struct {
	genesis common.Hash
	config  *ChainConfig
}{
	{IncentivMainnetGenesisHash, IncentivMainnetChainConfig},
	{IncentivTestnetGenesisHash, IncentivTestnetChainConfig},
	{IncentivDevnetGenesisHash, IncentivDevnetChainConfig},
}

// IsIncentivGenesisHash reports whether hash is the genesis of one of the Incentiv
// networks. It cannot say which: mainnet and devnet share a genesis, and the chain id
// is what separates them.
func IsIncentivGenesisHash(hash common.Hash) bool {
	for _, n := range incentivNetworks {
		if n.genesis == hash {
			return true
		}
	}
	return false
}

// HistoricalForksCompatible reports whether a and b agree about the block-numbered
// settings for every block at or below head.
// checkCompatible compares irregularStateChangeHeight2, irregularStateChangeHeight3 and
// irregularStateChangeHeight4 (one-shot corrections) but not the others, so a difference
// in the others would be applied with no error and no rewind —
// silently changing how already-validated history is re-validated. Anything that swaps
// one config for another has to check them itself.
func HistoricalForksCompatible(a, b *ChainConfig, head uint64) bool {
	if a == nil || b == nil {
		return a == b
	}
	// isForkBlockIncompatible is the same test checkCompatible applies to the forks it
	// does know: a difference matters only once one of the two settings has taken
	// effect. A setting both configs place ahead of the head changes no block that
	// exists, so adopting across it is safe — and it is how this chain has shipped
	// these settings, as a value some releases ahead of every node.
	headNumber := new(big.Int).SetUint64(head)
	for _, pair := range [][2]*big.Int{
		{a.FeePoolBlock, b.FeePoolBlock},
		{a.MinBaseFeeBlock, b.MinBaseFeeBlock},
		{a.MinBaseFeeChangeHeight, b.MinBaseFeeChangeHeight},
		{a.ZeroRewardBlock, b.ZeroRewardBlock},
		{a.FastBlock, b.FastBlock},
		{a.IrregularStateChangeHeight, b.IrregularStateChangeHeight},
		{a.IrregularStateChangeHeight2, b.IrregularStateChangeHeight2},
		{a.IrregularStateChangeHeight3, b.IrregularStateChangeHeight3},
		{a.IrregularStateChangeHeight4, b.IrregularStateChangeHeight4},
	} {
		if isForkBlockIncompatible(pair[0], pair[1], headNumber) {
			return false
		}
	}
	return true
}

// CheckConfigForkOrder checks that we don't "skip" any forks, geth isn't pluggable enough
// to guarantee that forks can be implemented in a different order than on official networks
func (c *ChainConfig) CheckConfigForkOrder() error {
	type fork struct {
		name      string
		block     *big.Int // forks up to - and including the merge - were defined with block numbers
		timestamp *uint64  // forks after the merge are scheduled using timestamps
		optional  bool     // if true, the fork may be nil and next fork is still allowed
	}
	var lastFork fork
	for _, cur := range []fork{
		{name: "homesteadBlock", block: c.HomesteadBlock},
		{name: "daoForkBlock", block: c.DAOForkBlock, optional: true},
		{name: "eip150Block", block: c.EIP150Block},
		{name: "eip155Block", block: c.EIP155Block},
		{name: "eip158Block", block: c.EIP158Block},
		{name: "byzantiumBlock", block: c.ByzantiumBlock},
		{name: "constantinopleBlock", block: c.ConstantinopleBlock},
		{name: "petersburgBlock", block: c.PetersburgBlock},
		{name: "istanbulBlock", block: c.IstanbulBlock},
		{name: "muirGlacierBlock", block: c.MuirGlacierBlock, optional: true},
		{name: "berlinBlock", block: c.BerlinBlock},
		{name: "londonBlock", block: c.LondonBlock},
		{name: "arrowGlacierBlock", block: c.ArrowGlacierBlock, optional: true},
		{name: "grayGlacierBlock", block: c.GrayGlacierBlock, optional: true},
		{name: "mergeNetsplitBlock", block: c.MergeNetsplitBlock, optional: true},
		{name: "shanghaiTime", timestamp: c.ShanghaiTime},
		{name: "dpowTime", timestamp: c.DPoWTime, optional: true},
		{name: "dynamicMinBaseFeeTime", timestamp: c.DynamicMinBaseFeeTime, optional: true},
		{name: "webauthnStrictTime", timestamp: c.WebAuthnStrictTime, optional: true},
		{name: "cancunTime", timestamp: c.CancunTime, optional: true},
		{name: "pragueTime", timestamp: c.PragueTime, optional: true},
	} {
		if lastFork.name != "" {
			switch {
			// Non-optional forks must all be present in the chain config up to the last defined fork
			case lastFork.block == nil && lastFork.timestamp == nil && (cur.block != nil || cur.timestamp != nil):
				if cur.block != nil {
					return fmt.Errorf("unsupported fork ordering: %v not enabled, but %v enabled at block %v",
						lastFork.name, cur.name, cur.block)
				} else {
					return fmt.Errorf("unsupported fork ordering: %v not enabled, but %v enabled at timestamp %v",
						lastFork.name, cur.name, cur.timestamp)
				}

			// Fork (whether defined by block or timestamp) must follow the fork definition sequence
			case (lastFork.block != nil && cur.block != nil) || (lastFork.timestamp != nil && cur.timestamp != nil):
				if lastFork.block != nil && lastFork.block.Cmp(cur.block) > 0 {
					return fmt.Errorf("unsupported fork ordering: %v enabled at block %v, but %v enabled at block %v",
						lastFork.name, lastFork.block, cur.name, cur.block)
				} else if lastFork.timestamp != nil && *lastFork.timestamp > *cur.timestamp {
					return fmt.Errorf("unsupported fork ordering: %v enabled at timestamp %v, but %v enabled at timestamp %v",
						lastFork.name, lastFork.timestamp, cur.name, cur.timestamp)
				}

				// Timestamp based forks can follow block based ones, but not the other way around
				if lastFork.timestamp != nil && cur.block != nil {
					return fmt.Errorf("unsupported fork ordering: %v used timestamp ordering, but %v reverted to block ordering",
						lastFork.name, cur.name)
				}
			}
		}
		// If it was optional and not set, then ignore it
		if !cur.optional || (cur.block != nil || cur.timestamp != nil) {
			lastFork = cur
		}
	}
	return nil
}

func (c *ChainConfig) checkCompatible(newcfg *ChainConfig, headNumber *big.Int, headTimestamp uint64) *ConfigCompatError {
	if isForkBlockIncompatible(c.HomesteadBlock, newcfg.HomesteadBlock, headNumber) {
		return newBlockCompatError("Homestead fork block", c.HomesteadBlock, newcfg.HomesteadBlock)
	}
	if isForkBlockIncompatible(c.DAOForkBlock, newcfg.DAOForkBlock, headNumber) {
		return newBlockCompatError("DAO fork block", c.DAOForkBlock, newcfg.DAOForkBlock)
	}
	if c.IsDAOFork(headNumber) && c.DAOForkSupport != newcfg.DAOForkSupport {
		return newBlockCompatError("DAO fork support flag", c.DAOForkBlock, newcfg.DAOForkBlock)
	}
	if isForkBlockIncompatible(c.EIP150Block, newcfg.EIP150Block, headNumber) {
		return newBlockCompatError("EIP150 fork block", c.EIP150Block, newcfg.EIP150Block)
	}
	if isForkBlockIncompatible(c.EIP155Block, newcfg.EIP155Block, headNumber) {
		return newBlockCompatError("EIP155 fork block", c.EIP155Block, newcfg.EIP155Block)
	}
	if isForkBlockIncompatible(c.EIP158Block, newcfg.EIP158Block, headNumber) {
		return newBlockCompatError("EIP158 fork block", c.EIP158Block, newcfg.EIP158Block)
	}
	if c.IsEIP158(headNumber) && !configBlockEqual(c.ChainID, newcfg.ChainID) {
		return newBlockCompatError("EIP158 chain ID", c.EIP158Block, newcfg.EIP158Block)
	}
	if isForkBlockIncompatible(c.ByzantiumBlock, newcfg.ByzantiumBlock, headNumber) {
		return newBlockCompatError("Byzantium fork block", c.ByzantiumBlock, newcfg.ByzantiumBlock)
	}
	if isForkBlockIncompatible(c.ConstantinopleBlock, newcfg.ConstantinopleBlock, headNumber) {
		return newBlockCompatError("Constantinople fork block", c.ConstantinopleBlock, newcfg.ConstantinopleBlock)
	}
	if isForkBlockIncompatible(c.PetersburgBlock, newcfg.PetersburgBlock, headNumber) {
		// the only case where we allow Petersburg to be set in the past is if it is equal to Constantinople
		// mainly to satisfy fork ordering requirements which state that Petersburg fork be set if Constantinople fork is set
		if isForkBlockIncompatible(c.ConstantinopleBlock, newcfg.PetersburgBlock, headNumber) {
			return newBlockCompatError("Petersburg fork block", c.PetersburgBlock, newcfg.PetersburgBlock)
		}
	}
	if isForkBlockIncompatible(c.IstanbulBlock, newcfg.IstanbulBlock, headNumber) {
		return newBlockCompatError("Istanbul fork block", c.IstanbulBlock, newcfg.IstanbulBlock)
	}
	if isForkBlockIncompatible(c.MuirGlacierBlock, newcfg.MuirGlacierBlock, headNumber) {
		return newBlockCompatError("Muir Glacier fork block", c.MuirGlacierBlock, newcfg.MuirGlacierBlock)
	}
	if isForkBlockIncompatible(c.BerlinBlock, newcfg.BerlinBlock, headNumber) {
		return newBlockCompatError("Berlin fork block", c.BerlinBlock, newcfg.BerlinBlock)
	}
	if isForkBlockIncompatible(c.LondonBlock, newcfg.LondonBlock, headNumber) {
		return newBlockCompatError("London fork block", c.LondonBlock, newcfg.LondonBlock)
	}
	if isForkBlockIncompatible(c.ArrowGlacierBlock, newcfg.ArrowGlacierBlock, headNumber) {
		return newBlockCompatError("Arrow Glacier fork block", c.ArrowGlacierBlock, newcfg.ArrowGlacierBlock)
	}
	if isForkBlockIncompatible(c.GrayGlacierBlock, newcfg.GrayGlacierBlock, headNumber) {
		return newBlockCompatError("Gray Glacier fork block", c.GrayGlacierBlock, newcfg.GrayGlacierBlock)
	}
	if isForkBlockIncompatible(c.MergeNetsplitBlock, newcfg.MergeNetsplitBlock, headNumber) {
		return newBlockCompatError("Merge netsplit fork block", c.MergeNetsplitBlock, newcfg.MergeNetsplitBlock)
	}
	// IrregularStateChangeHeight2 is a one-shot correction height. Unlike the
	// first correction (long past, so a stored config missing it must not force a
	// multi-million-block rewind), a node that imported this height under a config
	// without it rewinds and re-applies it the next time it starts with
	// --incentiv-mainnet. A flagless start keeps its stored config (see
	// TestNoFlagStartNeverRewinds), so late-upgraded nodes must be restarted with the flag.
	// Keep this check after activation: without it such a node gets no rewind at all and
	// keeps its uncorrected state.
	if isForkBlockIncompatible(c.IrregularStateChangeHeight2, newcfg.IrregularStateChangeHeight2, headNumber) {
		return newBlockCompatError("Second irregular state change height", c.IrregularStateChangeHeight2, newcfg.IrregularStateChangeHeight2)
	}
	// IrregularStateChangeHeight3 is the next one-shot correction height and is compared
	// for the same reason: a node that imported it under a config without it has to
	// rewind and re-apply it. Keep this check after activation too.
	if isForkBlockIncompatible(c.IrregularStateChangeHeight3, newcfg.IrregularStateChangeHeight3, headNumber) {
		return newBlockCompatError("Third irregular state change height", c.IrregularStateChangeHeight3, newcfg.IrregularStateChangeHeight3)
	}
	// IrregularStateChangeHeight4 is compared for the same reason. Keep this check after
	// activation too.
	if isForkBlockIncompatible(c.IrregularStateChangeHeight4, newcfg.IrregularStateChangeHeight4, headNumber) {
		return newBlockCompatError("Fourth irregular state change height", c.IrregularStateChangeHeight4, newcfg.IrregularStateChangeHeight4)
	}
	if isForkTimestampIncompatible(c.ShanghaiTime, newcfg.ShanghaiTime, headTimestamp) {
		return newTimestampCompatError("Shanghai fork timestamp", c.ShanghaiTime, newcfg.ShanghaiTime)
	}
	if isForkTimestampIncompatible(c.DPoWTime, newcfg.DPoWTime, headTimestamp) {
		return newTimestampCompatError("DPoW fork timestamp", c.DPoWTime, newcfg.DPoWTime)
	}

	// For any DPoW parameter change after activation, the rewind target is always
	// the pre-DPoW boundary, so DPoWTime is intentionally used for both sides.
	if c.IsDPoW(headTimestamp) && c.GetMinerRegistryAddress() != newcfg.GetMinerRegistryAddress() {
		return newTimestampCompatError("DPoW miner registry address", c.DPoWTime, newcfg.DPoWTime)
	}
	if c.IsDPoW(headTimestamp) && c.GetDPoWMaturityTime() != newcfg.GetDPoWMaturityTime() {
		return newTimestampCompatError("DPoW maturity time", c.DPoWTime, newcfg.DPoWTime)
	}
	if c.IsDPoW(headTimestamp) && c.GetDPoWMaturityBlocks().Cmp(newcfg.GetDPoWMaturityBlocks()) != 0 {
		return newTimestampCompatError("DPoW maturity blocks", c.DPoWTime, newcfg.DPoWTime)
	}
	if isForkTimestampIncompatible(c.DynamicMinBaseFeeTime, newcfg.DynamicMinBaseFeeTime, headTimestamp) {
		return newTimestampCompatError("DynamicMinBaseFee fork timestamp", c.DynamicMinBaseFeeTime, newcfg.DynamicMinBaseFeeTime)
	}
	// MinBaseFeeContractAddr is the address the consensus layer reads the floor
	// from once DynamicMinBaseFeeTime has fired; once the fork is active, changing
	// it would silently re-route the floor read to a different contract.
	if c.IsDynamicMinBaseFee(headTimestamp) && c.GetMinBaseFeeContractAddr() != newcfg.GetMinBaseFeeContractAddr() {
		return newTimestampCompatError(
			fmt.Sprintf("DynamicMinBaseFee contract address (have %s, want %s)",
				c.GetMinBaseFeeContractAddr(), newcfg.GetMinBaseFeeContractAddr()),
			c.DynamicMinBaseFeeTime, newcfg.DynamicMinBaseFeeTime)
	}
	if isForkTimestampIncompatible(c.WebAuthnStrictTime, newcfg.WebAuthnStrictTime, headTimestamp) {
		return newTimestampCompatError(WebAuthnStrictCompatWhat, c.WebAuthnStrictTime, newcfg.WebAuthnStrictTime)
	}
	if isForkTimestampIncompatible(c.CancunTime, newcfg.CancunTime, headTimestamp) {
		return newTimestampCompatError("Cancun fork timestamp", c.CancunTime, newcfg.CancunTime)
	}
	if isForkTimestampIncompatible(c.PragueTime, newcfg.PragueTime, headTimestamp) {
		return newTimestampCompatError("Prague fork timestamp", c.PragueTime, newcfg.PragueTime)
	}
	return nil
}

// BaseFeeChangeDenominator bounds the amount the base fee can change between blocks.
func (c *ChainConfig) BaseFeeChangeDenominator() uint64 {
	return DefaultBaseFeeChangeDenominator
}

// ElasticityMultiplier bounds the maximum gas limit an EIP-1559 block may have.
func (c *ChainConfig) ElasticityMultiplier() uint64 {
	return DefaultElasticityMultiplier
}

// isForkBlockIncompatible returns true if a fork scheduled at block s1 cannot be
// rescheduled to block s2 because head is already past the fork.
func isForkBlockIncompatible(s1, s2, head *big.Int) bool {
	return (isBlockForked(s1, head) || isBlockForked(s2, head)) && !configBlockEqual(s1, s2)
}

// isBlockForked returns whether a fork scheduled at block s is active at the
// given head block. Whilst this method is the same as isTimestampForked, they
// are explicitly separate for clearer reading.
func isBlockForked(s, head *big.Int) bool {
	if s == nil || head == nil {
		return false
	}
	return s.Cmp(head) <= 0
}

func configBlockEqual(x, y *big.Int) bool {
	if x == nil {
		return y == nil
	}
	if y == nil {
		return x == nil
	}
	return x.Cmp(y) == 0
}

// isForkTimestampIncompatible returns true if a fork scheduled at timestamp s1
// cannot be rescheduled to timestamp s2 because head is already past the fork.
func isForkTimestampIncompatible(s1, s2 *uint64, head uint64) bool {
	return (isTimestampForked(s1, head) || isTimestampForked(s2, head)) && !configTimestampEqual(s1, s2)
}

// isTimestampForked returns whether a fork scheduled at timestamp s is active
// at the given head timestamp. Whilst this method is the same as isBlockForked,
// they are explicitly separate for clearer reading.
func isTimestampForked(s *uint64, head uint64) bool {
	if s == nil {
		return false
	}
	return *s <= head
}

func configTimestampEqual(x, y *uint64) bool {
	if x == nil {
		return y == nil
	}
	if y == nil {
		return x == nil
	}
	return *x == *y
}

// WebAuthnStrictCompatWhat is the What a ConfigCompatError carries when the two configs
// disagree about webauthnStrictTime. It is exported so that a caller deciding what to tell
// an operator can tell that disagreement from an older fork's, rather than matching on the
// text and silently falling into the wrong advice if it ever changes.
const WebAuthnStrictCompatWhat = "WebAuthnStrict fork timestamp"

// ConfigCompatError is raised if the locally-stored blockchain is initialised with a
// ChainConfig that would alter the past.
type ConfigCompatError struct {
	What string

	// block numbers of the stored and new configurations if block based forking
	StoredBlock, NewBlock *big.Int

	// timestamps of the stored and new configurations if time based forking
	StoredTime, NewTime *uint64

	// the block number to which the local chain must be rewound to correct the error
	RewindToBlock uint64

	// the timestamp to which the local chain must be rewound to correct the error
	RewindToTime uint64
}

func newBlockCompatError(what string, storedblock, newblock *big.Int) *ConfigCompatError {
	var rew *big.Int
	switch {
	case storedblock == nil:
		rew = newblock
	case newblock == nil || storedblock.Cmp(newblock) < 0:
		rew = storedblock
	default:
		rew = newblock
	}
	err := &ConfigCompatError{
		What:          what,
		StoredBlock:   storedblock,
		NewBlock:      newblock,
		RewindToBlock: 0,
	}
	if rew != nil && rew.Sign() > 0 {
		err.RewindToBlock = rew.Uint64() - 1
	}
	return err
}

func newTimestampCompatError(what string, storedtime, newtime *uint64) *ConfigCompatError {
	var rew *uint64
	switch {
	case storedtime == nil:
		rew = newtime
	case newtime == nil || *storedtime < *newtime:
		rew = storedtime
	default:
		rew = newtime
	}
	err := &ConfigCompatError{
		What:         what,
		StoredTime:   storedtime,
		NewTime:      newtime,
		RewindToTime: 0,
	}
	if rew != nil && *rew > 0 {
		err.RewindToTime = *rew - 1
	}
	return err
}

func (err *ConfigCompatError) Error() string {
	if err.StoredBlock != nil || err.NewBlock != nil {
		return fmt.Sprintf(
			"mismatching %s in database (have block %v, want block %v, rewindto block %d)",
			err.What,
			err.StoredBlock,
			err.NewBlock,
			err.RewindToBlock,
		)
	}
	return fmt.Sprintf(
		"mismatching %s in database (have timestamp %v, want timestamp %v, rewindto timestamp %d)",
		err.What,
		uint64PtrValue(err.StoredTime),
		uint64PtrValue(err.NewTime),
		err.RewindToTime,
	)
}

func uint64PtrValue(v *uint64) interface{} {
	if v == nil {
		return nil
	}
	return *v
}

// GetFeePoolContractAddress returns the appropriate FeePool contract address based on the chain ID
func (c *ChainConfig) GetFeePoolContractAddress() common.Address {
	if c.ChainID == nil {
		return DefaultFeePoolAddress
	}

	switch c.ChainID.Uint64() {
	case 28802: // Incentiv Testnet
		return IncentivTestnetFeePoolAddress
	case 24101: // Incentiv Mainnet
		return IncentivMainnetFeePoolAddress
	case 12730: // Incentiv Devnet
		return IncentivDevnetFeePoolAddress
	default:
		return DefaultFeePoolAddress
	}
}

// Rules wraps ChainConfig and is merely syntactic sugar or can be used for functions
// that do not have or require information about the block.
//
// Rules is a one time interface meaning that it shouldn't be used in between transition
// phases.
type Rules struct {
	ChainID                                                 *big.Int
	IsHomestead, IsEIP150, IsEIP155, IsEIP158               bool
	IsByzantium, IsConstantinople, IsPetersburg, IsIstanbul bool
	IsBerlin, IsLondon                                      bool
	IsMerge, IsShanghai, IsCancun, IsPrague                 bool
	IsWebAuthnStrict                                        bool
}

// Rules ensures c's ChainID is not nil.
func (c *ChainConfig) Rules(num *big.Int, isMerge bool, timestamp uint64) Rules {
	chainID := c.ChainID
	if chainID == nil {
		chainID = new(big.Int)
	}
	return Rules{
		ChainID:          new(big.Int).Set(chainID),
		IsHomestead:      c.IsHomestead(num),
		IsEIP150:         c.IsEIP150(num),
		IsEIP155:         c.IsEIP155(num),
		IsEIP158:         c.IsEIP158(num),
		IsByzantium:      c.IsByzantium(num),
		IsConstantinople: c.IsConstantinople(num),
		IsPetersburg:     c.IsPetersburg(num),
		IsIstanbul:       c.IsIstanbul(num),
		IsBerlin:         c.IsBerlin(num),
		IsLondon:         c.IsLondon(num),
		IsMerge:          isMerge,
		IsShanghai:       c.IsShanghai(timestamp),
		IsCancun:         c.IsCancun(timestamp),
		IsPrague:         c.IsPrague(timestamp),
		// The WebAuthnStrict precompile set derives from the Berlin set, and
		// CheckConfigForkOrder never compares block forks with timestamped ones, so
		// a config can arm this fork below berlinBlock. Gate it here rather than
		// hand out Berlin pricing early on such a chain.
		IsWebAuthnStrict: c.IsBerlin(num) && c.IsWebAuthnStrict(timestamp),
	}
}
