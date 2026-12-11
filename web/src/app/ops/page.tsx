import { PagePlaceholder } from "@/components/page-placeholder";

export default function OpsOverviewPage() {
  return (
    <PagePlaceholder
      title="Ops Overview"
      description="System health for ops_operator / ops_approver."
      todo={[
        "Canonical finalized checkpoint F and indexer lag",
        "Open discrepancies by severity, frozen merchants",
        "Broadcaster status per hot wallet (paused on nonce_conflict)",
      ]}
    />
  );
}
