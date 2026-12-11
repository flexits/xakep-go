package commands

type Opcode uint8

const (
	CmdTest Opcode = iota
	CmdInfo
	CmdLsal
)
