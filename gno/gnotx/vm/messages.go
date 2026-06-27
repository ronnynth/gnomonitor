package vm

import (
	"github.com/gnolang/gno/tm2/pkg/amino"
	"github.com/gnolang/gno/tm2/pkg/crypto"
	"github.com/gnolang/gno/tm2/pkg/std"
)

const RouterKey = "vm"

var Package = amino.RegisterPackage(amino.NewPackage(
	"gnomonitor/gno/gnotx/vm",
	"vm",
	"",
).WithDependencies(
	std.Package,
).WithTypes(
	MsgCall{}, "m_call",
	MsgRun{}, "m_run",
	MsgAddPackage{}, "m_addpkg",
))

type MsgCall struct {
	Caller     crypto.Address `json:"caller" yaml:"caller"`
	Send       std.Coins      `json:"send" yaml:"send"`
	MaxDeposit std.Coins      `json:"max_deposit" yaml:"max_deposit"`
	PkgPath    string         `json:"pkg_path" yaml:"pkg_path"`
	Func       string         `json:"func" yaml:"func"`
	Args       []string       `json:"args,omitempty" yaml:"args"`
}

func (msg MsgCall) Route() string                { return RouterKey }
func (msg MsgCall) Type() string                 { return "exec" }
func (msg MsgCall) ValidateBasic() error         { return nil }
func (msg MsgCall) GetSignBytes() []byte         { return std.MustSortJSON(amino.MustMarshalJSON(msg)) }
func (msg MsgCall) GetSigners() []crypto.Address { return []crypto.Address{msg.Caller} }
func (msg MsgCall) GetReceived() std.Coins       { return msg.Send }

type MsgRun struct {
	Caller     crypto.Address  `json:"caller" yaml:"caller"`
	Send       std.Coins       `json:"send" yaml:"send"`
	MaxDeposit std.Coins       `json:"max_deposit" yaml:"max_deposit"`
	Package    *std.MemPackage `json:"package" yaml:"package"`
}

func (msg MsgRun) Route() string                { return RouterKey }
func (msg MsgRun) Type() string                 { return "run" }
func (msg MsgRun) ValidateBasic() error         { return nil }
func (msg MsgRun) GetSignBytes() []byte         { return std.MustSortJSON(amino.MustMarshalJSON(msg)) }
func (msg MsgRun) GetSigners() []crypto.Address { return []crypto.Address{msg.Caller} }
func (msg MsgRun) GetReceived() std.Coins       { return msg.Send }

type MsgAddPackage struct {
	Creator    crypto.Address  `json:"creator" yaml:"creator"`
	Package    *std.MemPackage `json:"package" yaml:"package"`
	Send       std.Coins       `json:"send" yaml:"send"`
	MaxDeposit std.Coins       `json:"max_deposit" yaml:"max_deposit"`
}

func (msg MsgAddPackage) Route() string                { return RouterKey }
func (msg MsgAddPackage) Type() string                 { return "add_package" }
func (msg MsgAddPackage) ValidateBasic() error         { return nil }
func (msg MsgAddPackage) GetSignBytes() []byte         { return std.MustSortJSON(amino.MustMarshalJSON(msg)) }
func (msg MsgAddPackage) GetSigners() []crypto.Address { return []crypto.Address{msg.Creator} }
func (msg MsgAddPackage) GetReceived() std.Coins       { return msg.Send }
