// Package sandbox implements the Sandbox Lab for learners: a local faucet and one-click
// failure scenarios. It must only be mounted when sandbox mode is enabled against a
// local Anvil chain, never against a public network.
package sandbox

type Scenario string

const (
	ScenarioDirectTransferGateway   Scenario = "direct_transfer_gateway"
	ScenarioDirectTransferHotWallet Scenario = "direct_transfer_hot_wallet"
	ScenarioReorg                   Scenario = "reorg"
	ScenarioTriggerReconciliation   Scenario = "trigger_reconciliation"
)

// TODO(M3): faucet (Mock USDC + ETH gas), scenario runners via Anvil RPC.
