import { PagePlaceholder } from "@/components/page-placeholder";

export default function OpsLedgerPage() {
  return (
    <PagePlaceholder
      title="Ledger"
      description="System-wide double-entry explorer."
      todo={["Filter by account code, asset, tx type", "Projection watermark status"]}
    />
  );
}
