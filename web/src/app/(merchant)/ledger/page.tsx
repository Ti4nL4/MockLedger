import { PagePlaceholder } from "@/components/page-placeholder";

export default function LedgerExplorerPage() {
  return (
    <PagePlaceholder
      title="Ledger Explorer"
      description="Double-entry view of this merchant's ledger transactions."
      todo={[
        "List ledger transactions (type, reference, effective_block_number, posted_at)",
        "Expand to DEBIT / CREDIT journal lines per account and asset",
      ]}
    />
  );
}
