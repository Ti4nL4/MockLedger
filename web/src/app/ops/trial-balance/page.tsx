import { PagePlaceholder } from "@/components/page-placeholder";

export default function OpsTrialBalancePage() {
  return (
    <PagePlaceholder
      title="Trial Balance"
      description="Per asset: sum(Debit) = sum(Credit) and Assets + Expenses = Liabilities + Equity + Revenue."
      todo={["Table per asset_id and account class", "Highlight any imbalance"]}
    />
  );
}
