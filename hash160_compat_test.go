package btcutil

import (
	"encoding/hex"
	"testing"

	"github.com/Safulet/btcutil/base58"
)

// Expected values came from the previous dchest/blake256 v1.0.0 (CB-4003).
func TestBlakeHash160MatchesLegacy(t *testing.T) {
	cases := []struct{ inHex, want string }{
		{"", "413320bee32a3bdb92b145d337316739d54a9287"},
		{"616263", "1625a1b44671b89a24386333ef9e00b207bca403"},
		{"000000000000000000000000000000000000000000000000000000000000000000", "13531fe94b20a51cc839b8a48387b0c5b98f5453"},
	}
	for _, c := range cases {
		in, _ := hex.DecodeString(c.inHex)
		if got := hex.EncodeToString(BlakeHash160(in)); got != c.want {
			t.Errorf("BlakeHash160(%q) = %s, want %s", c.inHex, got, c.want)
		}
		if got := hex.EncodeToString(CksumHashGen(base58.Blake256D, in)); got != c.want {
			t.Errorf("CksumHashGen(Blake256D, %q) = %s, want %s", c.inHex, got, c.want)
		}
	}
}
