// Package blocklist contains the database implementation for the blocklist package.
// This is WIP

package blocklist

type BlockRule uint8

const (
	BlockRuleNone          BlockRule = 0b0000_0000
	BlockRuleAllow                   = 0b0000_0001
	BlockRuleExact                   = 0b0000_0010
	BlockRuleAllSubdomains           = 0b0000_0100
)

const bdbMagicHeader = uint64(0xE4_02_33_78_BA_02_33_78_BA)

// bdbHeader represents the header of the blocklist database.
type bdbHeader struct {
	// Usually {Blocklist-DB-v00}
	version [16]byte
}

type blocklistItem struct {
}
