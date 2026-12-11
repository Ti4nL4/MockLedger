import { PagePlaceholder } from "@/components/page-placeholder";

export default function SandboxPage() {
  return (
    <PagePlaceholder
      title="Sandbox Lab"
      description="Local Anvil only. Get test funds and trigger failure scenarios."
      todo={[
        "Faucet: 1,000 Mock USDC + 0.5 ETH to the connected wallet",
        "Send tokens directly to the Gateway (GATEWAY_TRAPPED + rescueToken flow)",
        "Send tokens directly to the HotWallet (UNALLOCATED_SUSPENSE)",
        "Simulate block reorg",
        "Trigger reconciliation now",
        "Hide entirely when NEXT_PUBLIC_SANDBOX_ENABLED is not true",
      ]}
    />
  );
}
