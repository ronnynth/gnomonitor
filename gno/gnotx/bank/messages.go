package bank

import (
	"github.com/gnolang/gno/tm2/pkg/amino"
	"github.com/gnolang/gno/tm2/pkg/crypto"
	"github.com/gnolang/gno/tm2/pkg/std"
)

const RouterKey = "bank"

var Package = amino.RegisterPackage(amino.NewPackage(
	"gnomonitor/gno/gnotx/bank",
	"bank",
	"",
).WithDependencies(
	std.Package,
).WithTypes(
	MsgSend{}, "MsgSend",
))

type MsgSend struct {
	FromAddress crypto.Address `json:"from_address" yaml:"from_address"`
	ToAddress   crypto.Address `json:"to_address" yaml:"to_address"`
	Amount      std.Coins      `json:"amount" yaml:"amount"`
}

func (msg MsgSend) Route() string                { return RouterKey }
func (msg MsgSend) Type() string                 { return "send" }
func (msg MsgSend) ValidateBasic() error         { return nil }
func (msg MsgSend) GetSignBytes() []byte         { return std.MustSortJSON(amino.MustMarshalJSON(msg)) }
func (msg MsgSend) GetSigners() []crypto.Address { return []crypto.Address{msg.FromAddress} }
