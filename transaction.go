package main

type TxCommand struct {
	v       *Value
	handler Handler
}

type Transaction struct {
	cmds []*TxCommand
}

func NewTransaction() *Transaction {
	return &Transaction{}
}
