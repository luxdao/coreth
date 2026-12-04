// Copyright (C) 2019-2025, Lux Industries, Inc. All rights reserved.
// See the file LICENSE for licensing terms.

package factory

import (
	atomicvm "lux.network/coreth/plugin/evm/atomic/vm"
	"lux.network/ids"
	log "lux.network/log"
	"lux.network/vm/chain"
	"lux.network/vm/manager"

	"lux.network/coreth/plugin/evm"
)

var (
	// ID this VM should be referenced by
	ID = ids.ID{'e', 'v', 'm'}

	_ manager.Factory = (*Factory)(nil)
)

type Factory struct{}

func (*Factory) New(log.Logger) (interface{}, error) {
	return atomicvm.WrapVM(&evm.VM{}), nil
}

func NewPluginVM() chain.ChainVM {
	return atomicvm.WrapVM(&evm.VM{IsPlugin: true})
}
